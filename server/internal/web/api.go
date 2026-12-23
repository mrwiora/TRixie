package web

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"trixie/internal/core"
)

type session struct {
	Workspace core.Workspace `json:"workspace"`
	KeyID     string         `json:"keyId"`
	PublicURL string         `json:"publicUrl"`
	Version   string         `json:"version"`
}

type itemView struct {
	core.Item
	URL string `json:"url"`
}

// view adds the sticker URL. Upper case lets QR codes use their compact
// alphanumeric mode, which gives bigger dots on the same tape.
func (s *server) view(item core.Item) itemView {
	return itemView{item, strings.ToUpper(s.publicURL + "/i/" + item.Token)}
}

type noBody struct{}

func (s *server) registerAPI(mux *http.ServeMux) {
	mux.HandleFunc("OPTIONS /api/", func(w http.ResponseWriter, r *http.Request) {
		allowAnyOrigin(w)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Max-Age", "86400")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		allowAnyOrigin(w)
		writeError(w, core.ErrNotFound)
	})

	handle(s, mux, "GET /api/session", func(c call, _ noBody) (any, error) {
		ws, err := s.core.Workspace(c.Context(), c.workspace)
		return session{ws, c.key, s.publicURL, s.version}, err
	})
	handle(s, mux, "PUT /api/workspace", func(c call, body struct {
		Name  string             `json:"name"`
		Label core.LabelSettings `json:"label"`
	}) (any, error) {
		return s.core.UpdateWorkspace(c.Context(), c.workspace, body.Name, body.Label)
	})
	handle(s, mux, "GET /api/export", func(c call, _ noBody) (any, error) {
		return s.core.Export(c.Context(), c.workspace)
	})

	handle(s, mux, "GET /api/items", func(c call, _ noBody) (any, error) {
		items, err := s.core.Items(c.Context(), c.workspace)
		views := make([]itemView, len(items))
		for i, item := range items {
			views[i] = s.view(item)
		}
		return views, err
	})
	handle(s, mux, "POST /api/items", func(c call, body core.ItemInput) (any, error) {
		item, err := s.core.CreateItem(c.Context(), c.workspace, body)
		return s.view(item), err
	})
	handle(s, mux, "PUT /api/items/{id}", func(c call, body core.ItemInput) (any, error) {
		item, err := s.core.UpdateItem(c.Context(), c.workspace, c.PathValue("id"), body)
		return s.view(item), err
	})
	handle(s, mux, "DELETE /api/items/{id}", func(c call, _ noBody) (any, error) {
		return nil, s.core.DeleteItem(c.Context(), c.workspace, c.PathValue("id"))
	})
	handle(s, mux, "POST /api/printed", func(c call, body struct {
		IDs     []string `json:"ids"`
		Printed bool     `json:"printed"`
	}) (any, error) {
		return nil, s.core.MarkPrinted(c.Context(), c.workspace, body.IDs, body.Printed)
	})

	handle(s, mux, "GET /api/owners", func(c call, _ noBody) (any, error) {
		return s.core.Owners(c.Context(), c.workspace)
	})
	handle(s, mux, "POST /api/owners", func(c call, body core.Owner) (any, error) {
		body.ID = ""
		return s.core.SaveOwner(c.Context(), c.workspace, body)
	})
	handle(s, mux, "PUT /api/owners/{id}", func(c call, body core.Owner) (any, error) {
		body.ID = c.PathValue("id")
		return s.core.SaveOwner(c.Context(), c.workspace, body)
	})
	handle(s, mux, "DELETE /api/owners/{id}", func(c call, _ noBody) (any, error) {
		return nil, s.core.DeleteOwner(c.Context(), c.workspace, c.PathValue("id"))
	})

	handle(s, mux, "GET /api/prefixes", func(c call, _ noBody) (any, error) {
		return s.core.Prefixes(c.Context(), c.workspace)
	})
	handle(s, mux, "POST /api/prefixes", func(c call, body struct {
		Name string `json:"name"`
	}) (any, error) {
		return s.core.CreatePrefix(c.Context(), c.workspace, body.Name)
	})
	handle(s, mux, "DELETE /api/prefixes/{name}", func(c call, _ noBody) (any, error) {
		return nil, s.core.DeletePrefix(c.Context(), c.workspace, c.PathValue("name"))
	})

	handle(s, mux, "GET /api/keys", func(c call, _ noBody) (any, error) {
		return s.core.AccessKeys(c.Context(), c.workspace)
	})
	handle(s, mux, "POST /api/keys", func(c call, body struct {
		Name string `json:"name"`
	}) (any, error) {
		key, secret, err := s.core.CreateAccessKey(c.Context(), c.workspace, body.Name)
		return struct {
			core.AccessKey
			PairingLink string `json:"pairingLink"`
		}{key, PairingLink(s.publicURL, secret)}, err
	})
	handle(s, mux, "DELETE /api/keys/{id}", func(c call, _ noBody) (any, error) {
		return nil, s.core.DeleteAccessKey(c.Context(), c.workspace, c.PathValue("id"))
	})
}

// call is an authenticated request.
type call struct {
	*http.Request
	workspace string
	key       string
}

func handle[Body any](s *server, mux *http.ServeMux, pattern string, f func(call, Body) (any, error)) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		allowAnyOrigin(w)
		w.Header().Set("Cache-Control", "no-store")
		secret, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			writeError(w, core.ErrUnauthorized)
			return
		}
		workspace, key, err := s.core.Authenticate(r.Context(), secret)
		if err != nil {
			writeError(w, err)
			return
		}
		var body Body
		if _, none := any(body).(noBody); !none {
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&body); err != nil {
				writeError(w, &core.Error{Code: "invalid", Message: "the request is not valid JSON"})
				return
			}
		}
		result, err := f(call{r, workspace, key}, body)
		if err != nil {
			writeError(w, err)
			return
		}
		if result == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
}

// allowAnyOrigin is safe because access depends on the secret in the request,
// never on cookies. It lets one web app work with any TRixie server.
func allowAnyOrigin(w http.ResponseWriter) { w.Header().Set("Access-Control-Allow-Origin", "*") }

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	var e *core.Error
	if !errors.As(err, &e) {
		slog.Error("request failed", "error", err)
		writeJSON(w, http.StatusInternalServerError, core.Error{Code: "internal", Message: "internal error"})
		return
	}
	status := http.StatusConflict
	switch e.Code {
	case "invalid":
		status = http.StatusBadRequest
	case "unauthorized":
		status = http.StatusUnauthorized
	case "not_found":
		status = http.StatusNotFound
	}
	writeJSON(w, status, e)
}
