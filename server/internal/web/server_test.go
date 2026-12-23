package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"trixie/internal/core"
	"trixie/internal/store"
)

type client struct {
	t       *testing.T
	handler http.Handler
	secret  string
}

func (c client) do(method, path, body string, wantStatus int, into any) *httptest.ResponseRecorder {
	c.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Accept-Language", "fr, de-DE;q=0.8, en;q=0.5")
	if c.secret != "" {
		r.Header.Set("Authorization", "Bearer "+c.secret)
	}
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, r)
	if w.Code != wantStatus {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, w.Code, wantStatus, w.Body)
	}
	if into != nil {
		if err := json.Unmarshal(w.Body.Bytes(), into); err != nil {
			c.t.Fatal(err, w.Body)
		}
	}
	return w
}

func start(t *testing.T) (client, *core.Service) {
	s, err := store.OpenSQLite(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	service := core.New(s)
	_, secret, err := service.CreateWorkspace(context.Background(), "Home")
	if err != nil {
		t.Fatal(err)
	}
	return client{t, NewHandler(service, "https://found.example.com", "test"), secret}, service
}

func TestFinderFlow(t *testing.T) {
	c, _ := start(t)
	var owner core.Owner
	c.do("POST", "/api/owners", `{"name":"<b>Ada</b>","email":"ada@example.com","phone":"+49 (0)170 12-3","channels":["email","call","whatsapp"]}`, 200, &owner)
	var item itemView
	c.do("POST", "/api/items", `{"code":"KEY-1","description":"Keys & more","ownerIds":["`+owner.ID+`"]}`, 200, &item)
	if item.URL != "HTTPS://FOUND.EXAMPLE.COM/I/"+item.Token {
		t.Fatal(item.URL)
	}

	anonymous := client{t: t, handler: c.handler}
	for _, path := range []string{"/I/" + item.Token, "/i/" + strings.ToLower(item.Token)} {
		page := anonymous.do("GET", path, "", 200, nil).Body.String()
		for _, want := range []string{
			`lang="de"`, "Keys &amp; more", "&lt;b&gt;Ada", `href="tel:&#43;49170123"`,
			`https://wa.me/49170123?text=Hallo%21%20Ich`, `mailto:ada@example.com?subject=Gegenstand%20gefunden%20%28KEY-1%29&amp;body=`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s: missing %q in\n%s", path, want, page)
			}
		}
		if strings.Contains(page, "sms:") || strings.Contains(page, "ZgotmplZ") {
			t.Error("unexpected content", page)
		}
	}
	anonymous.do("GET", "/i/2222222222", "", 404, nil)
	anonymous.do("GET", "/KEY-1", "", 404, nil)
	anonymous.do("GET", "/health", "", 200, nil)
	anonymous.do("GET", "/", "", 200, nil)
}

func TestLegacyStickers(t *testing.T) {
	c, service := start(t)
	export := core.NewExport("Old")
	for _, code := range []string{"KEY-1", "a/b c"} {
		item := core.Item{Code: code, OwnerIDs: []string{}, LegacyLinks: []string{core.LegacyLink(code, "0123abcd")}}
		item.ID, item.Token = core.NewItemIdentity()
		export.Items = append(export.Items, item)
	}
	if _, _, err := service.Import(context.Background(), export); err != nil {
		t.Fatal(err)
	}
	c.secret = ""
	// Any path prefix, even ones that are routes today.
	for _, path := range []string{"/KEY-1", "/item/KEY-1", "/i/KEY-1", "/app/KEY-1", "/a/b%20c", "/item/a/b%20c"} {
		c.do("GET", path+"?sig=0123abcd", "", 200, nil)
	}
	for _, path := range []string{"/KEY-1?sig=0123abce", "/KEY-2?sig=0123abcd", "/KEY-1?sig=", "/KEY-1?sig=%23", "/?sig=0123abcd"} {
		if w := httptest.NewRecorder(); true {
			c.handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			if strings.Contains(w.Body.String(), "KEY-1") {
				t.Errorf("%s must not reveal the item", path)
			}
		}
	}
}

func TestAPIAccess(t *testing.T) {
	c, _ := start(t)
	var current session
	c.do("GET", "/api/session", "", 200, &current)
	if current.Workspace.Name != "Home" || current.PublicURL != "https://found.example.com" {
		t.Fatalf("%+v", current)
	}
	for _, path := range []string{"items", "owners", "prefixes", "keys", "export", "session"} {
		client{t: t, handler: c.handler}.do("GET", "/api/"+path, "", 401, nil)
		client{t, c.handler, "wrong"}.do("GET", "/api/"+path, "", 401, nil)
	}
	var key struct{ ID, PairingLink string }
	c.do("POST", "/api/keys", `{"name":"Phone"}`, 200, &key)
	_, secret, _ := strings.Cut(key.PairingLink, "https://found.example.com/app/#pair=")
	phone := client{t, c.handler, secret}
	if body := phone.do("GET", "/api/keys", "", 200, nil).Body.String(); strings.Contains(body, "hash") || strings.Contains(body, secret) {
		t.Fatal("secrets must not be listed", body)
	}
	c.do("DELETE", "/api/keys/"+key.ID, "", 204, nil)
	phone.do("GET", "/api/session", "", 401, nil)

	c.do("POST", "/api/items", `{`, 400, nil)
	c.do("PUT", "/api/workspace", `{"name":"X","label":{"tape":13,"text":"code"}}`, 400, nil)
	c.do("GET", "/api/nothing", "", 404, nil)
	if body := c.do("GET", "/api/items", "", 200, nil).Body.String(); strings.TrimSpace(body) != "[]" {
		t.Fatal("empty lists must be [], not null:", body)
	}
	w := c.do("OPTIONS", "/api/items", "", 204, nil)
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal(w.Header())
	}
}
