package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"slogger/pkg/foundation/httpserver/resource"
)

// Responder writes a complete HTTP response (JSON envelope, empty status, stream, or download).
type Responder interface {
	WriteHTTP(w http.ResponseWriter, r *http.Request)
}

// HandlerFunc is a low-level HTTP endpoint that receives *http.Request and returns either a
// Responder or an error, delegating response writing and error mapping to Handle.
type HandlerFunc func(r *http.Request) (Responder, error)

type dataResponse struct {
	status int
	data   resource.Resource
}

func (resp *dataResponse) WriteHTTP(w http.ResponseWriter, _ *http.Request) {
	WriteData(w, resp.status, resp.data)
}

type emptyResponse struct {
	status int
}

func (resp *emptyResponse) WriteHTTP(w http.ResponseWriter, _ *http.Request) {
	WriteEmpty(w, resp.status)
}

func Data(status int, data resource.Resource) Responder {
	return &dataResponse{status: status, data: data}
}

func OK(data resource.Resource) Responder {
	return Data(http.StatusOK, data)
}

func Created(data resource.Resource) Responder {
	return Data(http.StatusCreated, data)
}

func Empty(status int) Responder {
	return &emptyResponse{status: status}
}

func NoContent() Responder {
	return Empty(http.StatusNoContent)
}

// Handle adapts a HandlerFunc into a standard http.HandlerFunc, writing returned Responders
// and mapping returned errors through module and global ErrorMappers.
func Handle(fn HandlerFunc, mappers ...ErrorMapper) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		responder, err := fn(r)
		if err != nil {
			WriteMappedError(w, err, mappers...)

			return
		}

		Write(w, r, responder)
	}
}

type dataEnvelope struct {
	Data resource.Resource `json:"data"`
}

type errorEnvelope struct {
	Message string              `json:"message"`
	Errors  map[string][]string `json:"errors,omitempty"`
}

func Write(w http.ResponseWriter, r *http.Request, responder Responder) {
	if responder == nil {
		WriteEmpty(w, http.StatusNoContent)

		return
	}

	responder.WriteHTTP(w, r)
}

func WriteData(w http.ResponseWriter, status int, data resource.Resource) {
	writeJSON(w, status, dataEnvelope{Data: data})
}

func WriteEmpty(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
}

func WriteError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorEnvelope{Message: message})
}

func WriteValidationError(w http.ResponseWriter, message string, fieldErrors map[string][]string) {
	if message == "" {
		message = "The given data was invalid."
	}

	writeJSON(w, http.StatusUnprocessableEntity, errorEnvelope{
		Message: message,
		Errors:  fieldErrors,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	encoded, err := json.Marshal(payload)

	if err != nil {
		slog.Error("failed to marshal HTTP response", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message":"Server Error"}`))

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(encoded)
}
