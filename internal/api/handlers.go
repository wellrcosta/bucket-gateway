package api

import (
	"encoding/json"
	"net/http"

	"github.com/wellrcosta/bucket-gateway/internal/config"
	"github.com/wellrcosta/bucket-gateway/internal/store"
)

type Handler struct {
	svc *store.Service
	cfg config.Config
}

func NewHandler(svc *store.Service, cfg config.Config) *Handler {
	return &Handler{svc: svc, cfg: cfg}
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) collections(w http.ResponseWriter, r *http.Request) {
	sc, err := h.scope(r)
	if err != nil {
		writeError(w, err)
		return
	}
	names, err := h.svc.Collections(r.Context(), sc)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, names)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	sc, err := h.scope(r)
	if err != nil {
		writeError(w, err)
		return
	}
	rec, err := decodeBody(r)
	if err != nil {
		writeBadRequest(w, err)
		return
	}
	created, err := h.svc.Create(r.Context(), sc, r.PathValue("name"), rec)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	sc, err := h.scope(r)
	if err != nil {
		writeError(w, err)
		return
	}
	rec, err := h.svc.Get(r.Context(), sc, r.PathValue("name"), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handler) replace(w http.ResponseWriter, r *http.Request) {
	sc, err := h.scope(r)
	if err != nil {
		writeError(w, err)
		return
	}
	rec, err := decodeBody(r)
	if err != nil {
		writeBadRequest(w, err)
		return
	}
	saved, err := h.svc.Replace(r.Context(), sc, r.PathValue("name"), r.PathValue("id"), rec)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (h *Handler) patch(w http.ResponseWriter, r *http.Request) {
	sc, err := h.scope(r)
	if err != nil {
		writeError(w, err)
		return
	}
	rec, err := decodeBody(r)
	if err != nil {
		writeBadRequest(w, err)
		return
	}
	saved, err := h.svc.Patch(r.Context(), sc, r.PathValue("name"), r.PathValue("id"), rec)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	sc, err := h.scope(r)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := h.svc.Delete(r.Context(), sc, r.PathValue("name"), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	sc, err := h.scope(r)
	if err != nil {
		writeError(w, err)
		return
	}
	records, err := h.svc.List(r.Context(), sc, r.PathValue("name"), queryFilter(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func decodeBody(r *http.Request) (store.Record, error) {
	defer r.Body.Close()
	var rec store.Record
	if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func writeBadRequest(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}

func queryFilter(r *http.Request) map[string]string {
	filter := make(map[string]string)
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			filter[k] = v[0]
		}
	}
	return filter
}
