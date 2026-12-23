package web

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"trixie/internal/core"
)

type contact struct{ Label, Kind, Target string }

type finderOwner struct {
	Name     string
	Contacts []contact
	Message  string
	Subject  string
}

type page struct {
	Lang        string
	T           texts
	Code        string
	Description string
	Owners      []finderOwner
}

func (s *server) render(w http.ResponseWriter, r *http.Request, status int, name string, p page) {
	p.Lang, p.T = language(r.Header.Get("Accept-Language"))
	header := w.Header()
	header.Set("Content-Type", "text/html; charset=utf-8")
	header.Set("Cache-Control", "no-store")
	header.Set("Vary", "Accept-Language")
	header.Set("X-Robots-Tag", "noindex")
	header.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	w.WriteHeader(status)
	if err := s.pages.ExecuteTemplate(w, name, p); err != nil {
		slog.Error("render page", "page", name, "error", err)
	}
}

func (s *server) home(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusOK, "home.html", page{})
}

func (s *server) notFound(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, http.StatusNotFound, "unknown.html", page{})
}

var (
	tokenPattern     = regexp.MustCompile(`^[2-9A-HJ-NP-Z]{10}$`)
	signaturePattern = regexp.MustCompile(`^[0-9a-f]{8}$`)
)

func (s *server) sticker(w http.ResponseWriter, r *http.Request) {
	token := strings.ToUpper(r.PathValue("token"))
	if !tokenPattern.MatchString(token) {
		s.notFound(w, r)
		return
	}
	s.found(w, r, token)
}

// legacySticker handles <base>/<code>?sig=... with an optional path prefix.
func (s *server) legacySticker(w http.ResponseWriter, r *http.Request, signature string) {
	var links []string
	if signaturePattern.MatchString(signature) {
		rest := strings.TrimPrefix(r.URL.Path, "/")
		for more := true; more && len(links) < 4; _, rest, more = strings.Cut(rest, "/") {
			links = append(links, core.LegacyLink(rest, signature))
		}
	}
	s.found(w, r, links...)
}

func (s *server) found(w http.ResponseWriter, r *http.Request, links ...string) {
	for _, link := range links {
		find, err := s.core.Lookup(r.Context(), link)
		if errors.Is(err, core.ErrNotFound) {
			continue
		} else if err != nil {
			slog.Error("look up sticker", "error", err)
			http.Error(w, "Temporarily unavailable, please try again.", http.StatusServiceUnavailable)
			return
		}
		_, t := language(r.Header.Get("Accept-Language"))
		p := page{Code: find.Item.Code, Description: find.Item.Description}
		for _, owner := range find.Owners {
			p.Owners = append(p.Owners, finderContact(owner, find.Item.Code, t))
		}
		s.render(w, r, http.StatusOK, "found.html", p)
		return
	}
	s.notFound(w, r)
}

func finderContact(owner core.Owner, code string, t texts) finderOwner {
	result := finderOwner{
		Name:    owner.Name,
		Subject: strings.ReplaceAll(t.Subject, "{item}", code),
		Message: strings.ReplaceAll(t.Message, "{item}", code),
	}
	phone := core.CleanPhone(owner.Phone)
	for _, c := range []contact{
		{t.Email, core.ChannelEmail, owner.Email},
		{t.Call, core.ChannelCall, phone},
		{t.SMS, core.ChannelSMS, phone},
		{t.WhatsApp, core.ChannelWhatsApp, strings.TrimPrefix(phone, "+")},
	} {
		if slices.Contains(owner.Channels, c.Kind) {
			result.Contacts = append(result.Contacts, c)
		}
	}
	return result
}
