package main

import (
	"net/http"
	"log/slog"
	"os"

	"url-shortener/internal/config"
	"url-shortener/internal/http-server/handlers/url/save"
	"url-shortener/internal/storage/postgresql"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)	

const(
	envLocal = "local"
	envDev	 = "dev"
	envProd	 = "prod"
)

func main(){
	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)

	log.Info("starting url-shortener", slog.String("env", cfg.Env)) 
	log.Debug("debug messages are enabled", "env", cfg.Env)

	storage, err := postgresql.New(cfg.StoragePath)
	if err != nil {
    	log.Error("failed to init storage", slog.String("error", err.Error()))
    	os.Exit(1)
	}
	log.Info("storage initialized successfully")

	err = storage.Init() 
	if err != nil {
    	log.Error("failed to init tables", slog.String("error", err.Error()))
    	os.Exit(1)
	}

    log.Info("storage initialized successfully")	

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)
	
	router.Post("/url", save.New(log, storage))

	log.Info("starting server", slog.String("address", cfg.HTTPServer.Address))

	server := &http.Server{
		Addr:    cfg.HTTPServer.Address,
		Handler: router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Error("failed to start server", slog.String("error", err.Error()))
		os.Exit(1)
	}

	log.Error("server stopped unexpectedly")
}

func setupLogger(env string) *slog.Logger{
var log *slog.Logger

	switch env{
	case	envLocal:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case  envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case  envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)		 	
	}

	return log 
}