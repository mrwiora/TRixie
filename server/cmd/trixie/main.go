// Command trixie is the whole application: the standard server, the AWS Lambda
// function and the administration tool.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"trixie/internal/core"
	"trixie/internal/legacy"
	"trixie/internal/store"
	"trixie/internal/web"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"github.com/skip2/go-qrcode"
)

var version = "dev" // set by the build

const usage = `TRixie: stickers that bring lost things back

Usage: trixie [options] <command>

  serve                        run the server
  workspace create <name>      create a workspace and show its access QR code
  workspace list
  workspace delete <id>        delete a workspace with everything in it
  key create <workspace> <name>  create another access QR code, e.g. after losing the first
  export <workspace>           write a workspace as JSON to standard output
  import <file>                create a workspace from an export
  import-v1 <qr-tracker.db> [name]  create a workspace from a TRixie 1 database

Options:
`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// parseOrigin accepts only scheme://host[:port], because stickers depend on it.
func parseOrigin(value string) (string, error) {
	value = strings.TrimRight(value, "/")
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.Scheme+"://"+u.Host != value {
		return "", fmt.Errorf("the public URL must look like https://found.example.com, not %q", value)
	}
	return strings.ToLower(value), nil
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db := flag.String("db", env("TRIXIE_DB", "trixie.db"), "SQLite file, or dynamodb:<table> (TRIXIE_DB)")
	public := flag.String("public-url", env("TRIXIE_PUBLIC_URL", "http://localhost:8080"), "address that stickers point to (TRIXIE_PUBLIC_URL)")
	listen := flag.String("listen", env("TRIXIE_LISTEN", "127.0.0.1:8080"), "address the server listens on (TRIXIE_LISTEN)")
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), usage)
		flag.PrintDefaults()
	}
	flag.Parse()

	publicURL, err := parseOrigin(*public)
	if err != nil {
		return err
	}
	inLambda := os.Getenv("AWS_LAMBDA_FUNCTION_NAME") != ""
	args := flag.Args()
	if len(args) == 0 && !inLambda {
		flag.Usage()
		os.Exit(2)
	}

	s, err := store.Open(ctx, *db)
	if err != nil {
		return err
	}
	defer s.Close()
	service := core.New(s)

	if inLambda {
		lambda.Start(httpadapter.NewV2(web.NewHandler(service, publicURL, version)).ProxyWithContext)
		return nil
	}

	command, args := args[0], args[1:]
	if (command == "workspace" || command == "key") && len(args) > 0 {
		command, args = command+" "+args[0], args[1:]
	}
	is := func(name string, minArgs, maxArgs int) bool {
		return command == name && len(args) >= minArgs && len(args) <= maxArgs
	}
	switch {
	case is("serve", 0, 0):
		return serve(ctx, *listen, web.NewHandler(service, publicURL, version), publicURL)
	case is("workspace create", 1, 1):
		ws, secret, err := service.CreateWorkspace(ctx, args[0])
		return showAccess(publicURL, ws, secret, err)
	case is("workspace list", 0, 0):
		all, err := service.Workspaces(ctx)
		for _, ws := range all {
			fmt.Printf("%s  %s\n", ws.ID, ws.Name)
		}
		return err
	case is("workspace delete", 1, 1):
		return service.DeleteWorkspace(ctx, args[0])
	case is("key create", 2, 2):
		ws, err := service.Workspace(ctx, args[0])
		if err != nil {
			return fmt.Errorf("workspace %s: %w", args[0], err)
		}
		_, secret, err := service.CreateAccessKey(ctx, ws.ID, args[1])
		return showAccess(publicURL, ws, secret, err)
	case is("export", 1, 1):
		export, err := service.Export(ctx, args[0])
		if err != nil {
			return err
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(export)
	case is("import", 1, 1):
		export, err := readExport(args[0])
		if err != nil {
			return err
		}
		ws, secret, err := service.Import(ctx, export)
		return showAccess(publicURL, ws, secret, err)
	case is("import-v1", 1, 2):
		name := "TRixie"
		if len(args) == 2 {
			name = args[1]
		}
		return importV1(ctx, service, args[0], name, publicURL)
	}
	flag.Usage()
	os.Exit(2)
	return nil
}

func serve(ctx context.Context, address string, handler http.Handler, publicURL string) error {
	server := &http.Server{
		Addr: address, Handler: handler,
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 2 * time.Minute,
	}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("TRixie is running", "version", version, "listen", address, "publicUrl", publicURL)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}

func readExport(path string) (core.Export, error) {
	var export core.Export
	file, err := os.Open(path)
	if err != nil {
		return export, err
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&export); err != nil {
		return export, fmt.Errorf("%s: %w", path, err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return export, fmt.Errorf("%s: unexpected data after the export", path)
	}
	return export, nil
}

func importV1(ctx context.Context, service *core.Service, path, name, publicURL string) error {
	result, err := legacy.Read(ctx, path, name)
	if err != nil {
		return err
	}
	ws, secret, err := service.Import(ctx, result.Export)
	if err != nil {
		return err
	}
	fmt.Printf("Imported %d items, %d owners and %d prefixes.\n",
		len(result.Export.Items), len(result.Export.Owners), len(result.Export.Prefixes))
	for _, warning := range result.Warnings {
		fmt.Println("Note:", warning)
	}
	if !strings.EqualFold(result.BaseURL, publicURL) {
		fmt.Printf("\nIMPORTANT: existing stickers point to %s, but this installation uses %s.\n"+
			"They work only if the old address leads to this installation.\n", result.BaseURL, publicURL)
	}
	return showAccess(publicURL, ws, secret, nil)
}

func showAccess(publicURL string, ws core.Workspace, secret string, err error) error {
	if err != nil {
		return err
	}
	link := web.PairingLink(publicURL, secret)
	code, err := qrcode.New(link, qrcode.Medium)
	if err != nil {
		return err
	}
	fmt.Printf("\nWorkspace %q (%s)\n\n%s\nScan this with your phone, or open:\n%s\n\n"+
		"Keep it safe: whoever has it can manage this workspace. It is not shown again.\n",
		ws.Name, ws.ID, code.ToSmallString(false), link)
	return nil
}
