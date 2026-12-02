package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"device-registry/internal/domain"
	"device-registry/internal/repository"
)

type Devices struct {
	repo repository.DeviceRepository
}

func NewDevices(repo repository.DeviceRepository) *Devices {
	return &Devices{repo: repo}
}

func (h *Devices) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.list)
	r.Post("/", h.create)
	r.Route("/{id}", func(r chi.Router) {
		r.Get("/", h.get)
		r.Put("/", h.update)
		r.Delete("/", h.remove)
	})
	return r
}

type apiError struct {
	Status    int       `json:"status"`
	Error     string    `json:"error"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if body != nil {
		json.NewEncoder(w).Encode(body)
	}
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, apiError{
		Status:    code,
		Error:     http.StatusText(code),
		Message:   msg,
		Timestamp: time.Now().UTC(),
	})
}

func newID() string {
	buf := make([]byte, 6)
	rand.Read(buf)
	return "dev-" + hex.EncodeToString(buf)
}

func (h *Devices) list(w http.ResponseWriter, r *http.Request) {
	wantStatus := r.URL.Query().Get("status")
	wantType := r.URL.Query().Get("type")

	result := []domain.Device{}
	for _, d := range h.repo.GetAll() {
		if wantStatus != "" && d.Status != wantStatus {
			continue
		}
		if wantType != "" && d.Type != wantType {
			continue
		}
		result = append(result, d)
	}
	writeJSON(w, http.StatusOK, result)
}

func decodeDevice(r *http.Request) (domain.Device, error) {
	var d domain.Device
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(&d)
	return d, err
}

func (h *Devices) create(w http.ResponseWriter, r *http.Request) {
	d, err := decodeDevice(r)
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if missing := d.MissingFields(); len(missing) > 0 {
		fail(w, http.StatusBadRequest, "required fields: "+strings.Join(missing, ", "))
		return
	}
	if d.Status == "" {
		d.Status = domain.StatusOffline
	}

	d.ID = newID()
	d.UpdatedAt = time.Now().UTC()
	if err := h.repo.Create(d); err != nil {
		fail(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (h *Devices) get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	d, ok := h.repo.GetByID(id)
	if !ok {
		fail(w, http.StatusNotFound, "device '"+id+"' is not registered")
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (h *Devices) update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	d, err := decodeDevice(r)
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return
	}
	if missing := d.MissingFields(); len(missing) > 0 {
		fail(w, http.StatusBadRequest, "required fields: "+strings.Join(missing, ", "))
		return
	}

	d.ID = id
	d.UpdatedAt = time.Now().UTC()
	if err := h.repo.Update(d); errors.Is(err, domain.ErrNotFound) {
		fail(w, http.StatusNotFound, "device '"+id+"' is not registered")
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (h *Devices) remove(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.repo.Delete(id); err != nil {
		fail(w, http.StatusNotFound, "device '"+id+"' is not registered")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
