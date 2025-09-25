package rest

import (
	"encoding/json"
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
		return err
	}
	return nil
}

func (h *Handlers) HandleCreateToken(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var tokenDto token.CreateDto
	if err := json.NewDecoder(r.Body).Decode(&tokenDto); err != nil {
		errorDto := dto.ErrorDto{
			Text: err.Error(),
			Time: time.Now(),
		}
		h.logger.Error("failed to decode JSON request", slog.String("time", time.Now().Format(time.RFC3339)), slog.Any("error", err))
		http.Error(w, errorDto.ToJson(), http.StatusBadRequest)
		return
	}
	if err := tokenDto.Validate(); err != nil {
		errorDto := dto.ErrorDto{
			Text: err.Error(),
			Time: time.Now(),
		}
		h.logger.Error("validation error", slog.String("time", time.Now().Format(time.RFC3339)), slog.Any("error", err))
		http.Error(w, errorDto.ToJson(), http.StatusBadRequest)
		return
	}

	tk, err := h.tokenService.CreateToken(ctx, tokenDto.Url)
	if err != nil {
		h.logger.Error("failed to create token", slog.String("time", time.Now().Format(time.RFC3339)), slog.Any("error", err))
		errorDto := dto.ErrorDto{
			Text: err.Error(),
			Time: time.Now(),
		}
		http.Error(w, errorDto.ToJson(), http.StatusInternalServerError)
		return
	}

	b, err := json.Marshal(tk)
	if err != nil {
		h.logger.Error("failed to marshal JSON response", slog.String("time", time.Now().Format(time.RFC3339)), slog.Any("error", err))
		errorDto := dto.ErrorDto{
			Text: err.Error(),
			Time: time.Now(),
		}
		http.Error(w, errorDto.ToJson(), http.StatusInternalServerError)
		return
	}

	if err := h.writeResponse(w, http.StatusOK, b); err != nil {
		h.logger.Error("failed to encode JSON response", slog.String("time", time.Now().Format(time.RFC3339)), slog.Any("error", err))
		errorDto := dto.ErrorDto{
			Text: err.Error(),
			Time: time.Now(),
		}
		http.Error(w, errorDto.ToJson(), http.StatusInternalServerError)
		return
	}

}

func (h *Handlers) HandleOpenLink(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	shortId := mux.Vars(r)["shortId"]
	if shortId == "" {
		h.logger.Error("shortUrl is empty", slog.String("time", time.Now().Format(time.RFC3339)))
		errorDto := dto.ErrorDto{
			Text: "shortUrl is empty",
			Time: time.Now(),
		}
		http.Error(w, errorDto.ToJson(), http.StatusBadRequest)
		return
	}

	ogUrl, err := h.tokenService.GetUrlByShort(ctx, shortId)
	if err != nil {
		h.logger.Error("failed to get original URL", slog.String("time", time.Now().Format(time.RFC3339)), slog.Any("error", err))
		errorDto := dto.ErrorDto{
			Text: err.Error(),
			Time: time.Now(),
		}
		http.Error(w, errorDto.ToJson(), http.StatusNotFound)
		return
	}

	http.Redirect(w, r, ogUrl, http.StatusFound)
}
