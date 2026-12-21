package handler

import (
	"context"
	"data-import-quality/internal/auth"
	"data-import-quality/internal/domain"
	"data-import-quality/internal/dto"
	"data-import-quality/internal/repository"
	"data-import-quality/internal/service"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type AppService interface {
	CreateJob(context.Context, string) (*domain.ImportJob, error)
	GetJob(context.Context, int64) (*domain.ImportJob, error)
	ListJobs(context.Context) ([]domain.ImportJob, error)
	UpdateJob(context.Context, int64, string, string) error
	DeleteJob(context.Context, int64) error
	Import(context.Context, dto.BulkImport) (*dto.ImportResult, error)
	CreateRecord(context.Context, int64, dto.RecordInput) (*domain.DataRecord, error)
	ListRecords(context.Context, int64) ([]domain.DataRecord, error)
	GetRecord(context.Context, int64) (*domain.DataRecord, error)
	UpdateRecord(context.Context, int64, dto.RecordInput) error
	DeleteRecord(context.Context, int64) error
	Summary(context.Context, int64) (dto.QualitySummary, error)
}
type Handler struct {
	s    AppService
	auth *auth.Service
}

func New(s AppService, authSvc ...*auth.Service) *Handler {
	var a *auth.Service
	if len(authSvc) > 0 {
		a = authSvc[0]
	}
	return &Handler{s: s, auth: a}
}

type apiError struct {
	Error string `json:"error"`
}

func jsonOut(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func errorOut(w http.ResponseWriter, e error) {
	switch {
	case errors.Is(e, service.ErrValidation):
		jsonOut(w, 400, apiError{e.Error()})
	case errors.Is(e, repository.ErrNotFound):
		jsonOut(w, 404, apiError{"resource not found"})
	default:
		log.Printf("internal error: %v", e)
		jsonOut(w, 500, apiError{"internal server error"})
	}
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
func pathID(r *http.Request) (int64, error) { return strconv.ParseInt(r.PathValue("id"), 10, 64) }
func (h *Handler) Routes() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { jsonOut(w, 200, map[string]string{"status": "ok"}) })
	m.HandleFunc("POST /auth/register", h.register)
	m.HandleFunc("POST /auth/login", h.login)
	m.HandleFunc("POST /api/import-jobs", h.createJob)
	m.HandleFunc("GET /api/import-jobs", h.listJobs)
	m.HandleFunc("GET /api/import-jobs/{id}", h.getJob)
	m.HandleFunc("PUT /api/import-jobs/{id}", h.updateJob)
	m.HandleFunc("DELETE /api/import-jobs/{id}", h.deleteJob)
	m.HandleFunc("POST /api/import", h.importData)
	m.HandleFunc("GET /api/import-jobs/{id}/records", h.listRecords)
	m.HandleFunc("POST /api/import-jobs/{id}/records", h.createRecord)
	m.HandleFunc("GET /api/records/{id}", h.getRecord)
	m.HandleFunc("PUT /api/records/{id}", h.updateRecord)
	m.HandleFunc("DELETE /api/records/{id}", h.deleteRecord)
	m.HandleFunc("GET /api/import-jobs/{id}/quality", h.summary)
	m.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, "docs/openapi.yaml") })
	m.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"></head><body><div id="swagger-ui"></div><script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script><script>SwaggerUIBundle({url:'/openapi.yaml',dom_id:'#swagger-ui'});</script></body></html>`))
	})
	return m
}
func (h *Handler) createJob(w http.ResponseWriter, r *http.Request) {
	var x dto.CreateJob
	if decode(w, r, &x) != nil {
		jsonOut(w, 400, apiError{"invalid JSON body"})
		return
	}
	v, e := h.s.CreateJob(r.Context(), x.FileName)
	if e != nil {
		errorOut(w, e)
		return
	}
	w.Header().Set("Location", "/api/import-jobs/"+strconv.FormatInt(v.ID, 10))
	jsonOut(w, 201, v)
}
func (h *Handler) listJobs(w http.ResponseWriter, r *http.Request) {
	v, e := h.s.ListJobs(r.Context())
	if e != nil {
		errorOut(w, e)
		return
	}
	jsonOut(w, 200, v)
}
func (h *Handler) getJob(w http.ResponseWriter, r *http.Request) {
	id, e := pathID(r)
	if e != nil {
		jsonOut(w, 400, apiError{"invalid id"})
		return
	}
	v, e := h.s.GetJob(r.Context(), id)
	if e != nil {
		errorOut(w, e)
		return
	}
	jsonOut(w, 200, v)
}
func (h *Handler) updateJob(w http.ResponseWriter, r *http.Request) {
	id, e := pathID(r)
	var x dto.UpdateJob
	if e != nil || decode(w, r, &x) != nil {
		jsonOut(w, 400, apiError{"invalid id or JSON"})
		return
	}
	if e = h.s.UpdateJob(r.Context(), id, x.FileName, x.Status); e != nil {
		errorOut(w, e)
		return
	}
	w.WriteHeader(204)
}
func (h *Handler) deleteJob(w http.ResponseWriter, r *http.Request) {
	id, e := pathID(r)
	if e != nil {
		jsonOut(w, 400, apiError{"invalid id"})
		return
	}
	if e = h.s.DeleteJob(r.Context(), id); e != nil {
		errorOut(w, e)
		return
	}
	w.WriteHeader(204)
}
func (h *Handler) importData(w http.ResponseWriter, r *http.Request) {
	var x dto.BulkImport
	if decode(w, r, &x) != nil {
		jsonOut(w, 400, apiError{"invalid JSON body"})
		return
	}
	v, e := h.s.Import(r.Context(), x)
	if e != nil {
		errorOut(w, e)
		return
	}
	jsonOut(w, 201, v)
}
func (h *Handler) listRecords(w http.ResponseWriter, r *http.Request) {
	id, e := pathID(r)
	if e != nil {
		jsonOut(w, 400, apiError{"invalid id"})
		return
	}
	v, e := h.s.ListRecords(r.Context(), id)
	if e != nil {
		errorOut(w, e)
		return
	}
	jsonOut(w, 200, v)
}
func (h *Handler) createRecord(w http.ResponseWriter, r *http.Request) {
	id, e := pathID(r)
	var x dto.RecordInput
	if e != nil || decode(w, r, &x) != nil {
		jsonOut(w, 400, apiError{"invalid id or JSON"})
		return
	}
	v, e := h.s.CreateRecord(r.Context(), id, x)
	if e != nil {
		errorOut(w, e)
		return
	}
	w.Header().Set("Location", "/api/records/"+strconv.FormatInt(v.ID, 10))
	jsonOut(w, 201, v)
}
func (h *Handler) getRecord(w http.ResponseWriter, r *http.Request) {
	id, e := pathID(r)
	if e != nil {
		jsonOut(w, 400, apiError{"invalid id"})
		return
	}
	v, e := h.s.GetRecord(r.Context(), id)
	if e != nil {
		errorOut(w, e)
		return
	}
	jsonOut(w, 200, v)
}
func (h *Handler) updateRecord(w http.ResponseWriter, r *http.Request) {
	id, e := pathID(r)
	var x dto.RecordInput
	if e != nil || decode(w, r, &x) != nil {
		jsonOut(w, 400, apiError{"invalid id or JSON"})
		return
	}
	if e = h.s.UpdateRecord(r.Context(), id, x); e != nil {
		errorOut(w, e)
		return
	}
	w.WriteHeader(204)
}
func (h *Handler) deleteRecord(w http.ResponseWriter, r *http.Request) {
	id, e := pathID(r)
	if e != nil {
		jsonOut(w, 400, apiError{"invalid id"})
		return
	}
	if e = h.s.DeleteRecord(r.Context(), id); e != nil {
		errorOut(w, e)
		return
	}
	w.WriteHeader(204)
}
func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	id, e := pathID(r)
	if e != nil {
		jsonOut(w, 400, apiError{"invalid id"})
		return
	}
	v, e := h.s.Summary(r.Context(), id)
	if e != nil {
		errorOut(w, e)
		return
	}
	jsonOut(w, 200, v)
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	if h.auth == nil {
		jsonOut(w, 501, apiError{"auth service not configured"})
		return
	}
	var req dto.AuthRequest
	if decode(w, r, &req) != nil {
		jsonOut(w, 400, apiError{"invalid JSON body"})
		return
	}
	res, err := h.auth.Register(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrAuthValidation):
			jsonOut(w, 400, apiError{err.Error()})
		case errors.Is(err, repository.ErrConflict):
			jsonOut(w, 409, apiError{"user with this email already exists"})
		default:
			errorOut(w, err)
		}
		return
	}
	jsonOut(w, 201, res)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	if h.auth == nil {
		jsonOut(w, 501, apiError{"auth service not configured"})
		return
	}
	var req dto.AuthRequest
	if decode(w, r, &req) != nil {
		jsonOut(w, 400, apiError{"invalid JSON body"})
		return
	}
	res, err := h.auth.Login(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrAuthValidation):
			jsonOut(w, 400, apiError{err.Error()})
		case errors.Is(err, auth.ErrInvalidCredentials):
			jsonOut(w, 401, apiError{"invalid credentials"})
		default:
			errorOut(w, err)
		}
		return
	}
	jsonOut(w, 200, res)
}
