package save

import (
	"errors"
	"log/slog"
	"net/http"

	"url-shortener/internal/lib/random"
	"url-shortener/internal/storage"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

type Request struct {
	URL   string `json:"url" validate:"required,url"`
	Alias string `json:"alias,omitempty"`
}

type Response struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
	Alias  string `json:"alias,omitempty"`
}

type URLServer interface {
	SaveURL(urlToSave string, alias string) (int64, error)
}

const (
	StatusSuccess = "OK"
	StatusError   = "Error"
	aliasLength   = 8
)

func New(log *slog.Logger, urlServer URLServer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "internal/http-server/handlers/url/save.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request
		
		if err := render.Decode(r, &req); err != nil {
			log.Error("failed to decode request body", slog.String("error", err.Error()))

			render.JSON(w, r, Response{
				Status: StatusError,
				Error:  "failed to decode request",
			})
			return
		}

		log.Info("request body decoded successfully", slog.Any("request", req))

		validate := validator.New()
		if err := validate.Struct(req); err != nil {
			log.Error("request validation failed", slog.String("error", err.Error()))

			render.JSON(w, r, Response{
				Status: StatusError,
				Error:  "invalid request body", 
			})
			return
		}

		alias := req.Alias
		if alias == "" {
			alias = random.NewRandomString(aliasLength)
		}

		id, err := urlServer.SaveURL(req.URL, alias)
		if err != nil {
			if errors.Is(err, storage.ErrURLExists) {
				log.Info("url already exists", slog.String("url", req.URL))

				render.JSON(w, r, Response{
					Status: StatusError,
					Error:  "url already exists",
				})
				return
			}

			log.Error("failed to add url", slog.String("error", err.Error()))

			render.JSON(w, r, Response{
				Status: StatusError,
				Error:  "failed to add url",
			})
			return
		}

		log.Info("url added successfully", slog.Int64("id", id))

		render.JSON(w, r, Response{
			Status: StatusSuccess,
			Alias:  alias,
		})
	}
}