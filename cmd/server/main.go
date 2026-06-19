package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	apihttp "github.com/YarKhan02/HyderGallery/internal/api/http"
	"github.com/YarKhan02/HyderGallery/internal/config"
	"github.com/YarKhan02/HyderGallery/internal/domain/user"
	"github.com/YarKhan02/HyderGallery/internal/infrastucture/postgre"
	"github.com/YarKhan02/HyderGallery/internal/infrastucture/thirdparty"
	"github.com/YarKhan02/HyderGallery/internal/infrastucture/postgre/database"
)

func main() {
	cfg := config.LoadConfig()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	if err := database.RunMigrations(cfg.MigrationsPath, cfg.DatabaseURL); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}

	cld, err := thirdparty.NewCloudinary(cfg.CloudinaryCloudName, cfg.CloudinaryAPIKey, cfg.CloudinaryAPISecret)
	if err != nil {
		log.Fatalf("failed to initialize Cloudinary: %v", err)
	}

	userRepo := postgre.NewUserRepository(db)

	userSvc := user.NewUserService(userRepo, cld)

	srv := apihttp.NewServer(cfg, userSvc)

	log.Printf("listening on %s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}
