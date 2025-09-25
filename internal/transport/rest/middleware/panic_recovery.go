package middleware

import (
	"link_shortener/internal/transport/rest/dto"
	"log/slog"
	"net/http"
	"time"
)

func PanicRecovery(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					logger.Error("panic recovered", slog.String("time", time.Now().Format(time.RFC3339)), slog.Any("error", err))
					errorDto := dto.ErrorDto{
						Text: "Internal Server Error",
						Time: time.Now(),
					}
					http.Error(w, errorDto.ToJson(), http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
