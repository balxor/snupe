package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type createProject struct {
	TenantID string `json:"tenant_id"`
	Name     string `json:"name"`
}

func badQuery(w http.ResponseWriter, r *http.Request) {
	// ruleid: internal.tenant-from-request
	t := r.URL.Query().Get("tenant_id")
	_ = t
}

func badForm(w http.ResponseWriter, r *http.Request) {
	// ruleid: internal.tenant-from-request
	t := r.FormValue("tenantId")
	_ = t
}

func badPath(w http.ResponseWriter, r *http.Request) {
	// ruleid: internal.tenant-from-request
	t := chi.URLParam(r, "tenant_id")
	_ = t
}

func badHeader(w http.ResponseWriter, r *http.Request) {
	// ruleid: internal.tenant-from-request
	t := r.Header.Get("X-Tenant-ID")
	_ = t
}

func badBody(w http.ResponseWriter, r *http.Request) {
	var body createProject
	// ruleid: internal.tenant-from-request
	_ = json.NewDecoder(r.Body).Decode(&body)
	use(body.TenantID)
}

func okFromContext(w http.ResponseWriter, r *http.Request) {
	// ok: internal.tenant-from-request
	id, err := tenant.FromContext(r.Context())
	_, _ = id, err
}

func okOtherParam(w http.ResponseWriter, r *http.Request) {
	// ok: internal.tenant-from-request
	p := r.URL.Query().Get("project_id")
	var body createProject
	// ok: internal.tenant-from-request
	_ = json.NewDecoder(r.Body).Decode(&body)
	use(body.Name)
	_ = p
}

func use(string) {}
