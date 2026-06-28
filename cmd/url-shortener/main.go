package main

import (
	"log/slog"
	"os"

	"url-shortener/internal/config"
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

	err = storage.Init() 
	if err != nil {
    	log.Error("failed to init tables", slog.String("error", err.Error()))
    	os.Exit(1)
	}

    log.Info("storage initialized successfully")	

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)

	// TODO: run server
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