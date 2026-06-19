package http

import (
	"net/http"
	"time"

	"github.com/YarKhan02/HyderGallery/internal/api/http/handler"
	"github.com/YarKhan02/HyderGallery/internal/api/http/middleware"
	"github.com/YarKhan02/HyderGallery/internal/config"
	"github.com/YarKhan02/HyderGallery/internal/domain/user"
	"github.com/go-chi/chi"
	chimid "github.com/go-chi/chi/v5/middleware"
)

func NewServer(cfg *config.Config, userSvc *user.Service) *http.Server {
	r := chi.NewRouter()
	r.Use(middleware.CORS(cfg.AllowedOrigin))
	r.Use(chimid.RequestID)
	r.Use(middleware.AnonymousUser)
	r.Use(middleware.GetClientIP)
	r.Use(middleware.Logger)
	r.Use(chimid.Recoverer)

	userHandler := handler.NewUserHandler(userSvc)

	r.Get("/healtz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", userHandler.Login)
	})

	r.Route("/admin", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(middleware.AdminOnly(userSvc))
			r.Post("/upload", userHandler.UploadPicture)
		})
	})

	r.Route("/gallery", func(chi.Router) {

	})

	return &http.Server{
		Addr:              cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
