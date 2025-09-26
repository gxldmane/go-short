package rest

import (
	"encoding/json"
	"fmt"
	"link_shortener/internal/models/token"
	"link_shortener/internal/services"
	"link_shortener/internal/transport/rest/dto"
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

type Handlers struct {
	tokenService *services.TokenService
	logger       *slog.Logger
}

func NewHandlers(service *services.TokenService, logger *slog.Logger) *Handlers {
	return &Handlers{
		tokenService: service,
		logger:       logger,
	}
}

func (h *Handlers) writeResponse(w http.ResponseWriter, status int, bytes []byte) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(bytes); err != nil {
		return fmt.Errorf("write response: %w", err)
	}
	return nil
}

func (h *Handlers) writeError(w http.ResponseWriter, err error, status int, msg string) {
	h.logger.Error(msg, slog.String("time", time.Now().Format(time.RFC3339)), slog.Any("error", err))
	errorDto := dto.ErrorDto{
		Text: err.Error(),
		Time: time.Now(),
	}
	errText, marshalErr := errorDto.ToJson()
	if marshalErr != nil {
		http.Error(w, "failed to encode error message", http.StatusInternalServerError)
		return
	}
	http.Error(w, errText, status)
}

func (h *Handlers) HandleCreateToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var tokenDto token.CreateDto
	if err := json.NewDecoder(r.Body).Decode(&tokenDto); err != nil {
		h.writeError(w, err, http.StatusBadRequest, "failed to decode JSON request")
		return
	}
	if err := tokenDto.Validate(); err != nil {
		h.writeError(w, err, http.StatusBadRequest, "validation error")
		return
	}

	tk, err := h.tokenService.CreateToken(ctx, tokenDto.Url)
	if err != nil {
		h.writeError(w, err, http.StatusBadRequest, "failed to create token")
		return
	}

	b, err := json.Marshal(tk)
	if err != nil {
		h.writeError(w, err, http.StatusInternalServerError, "failed to marshal JSON response")
		return
	}

	if err := h.writeResponse(w, http.StatusOK, b); err != nil {
		h.writeError(w, err, http.StatusInternalServerError, "failed to write JSON response")
	}
}

func (h *Handlers) HandleOpenLink(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	shortId := mux.Vars(r)["shortId"]
	if shortId == "" {
		err := fmt.Errorf("shortUrl is empty")
		h.writeError(w, err, http.StatusBadRequest, "shortUrl is empty")
		return
	}

	ogUrl, err := h.tokenService.GetUrlByShort(ctx, shortId)
	if err != nil {
		h.writeError(w, err, http.StatusBadRequest, "failed to get original URL")
		return
	}

	http.Redirect(w, r, ogUrl, http.StatusFound)
}
