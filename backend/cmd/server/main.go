package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"lost-found-server/internal/app"
	"lost-found-server/internal/config"
	"lost-found-server/internal/database"
	"lost-found-server/internal/routes"
	"lost-found-server/internal/seed"
)

func main() {
	cfg := config.Load()

	db, err := database.OpenSQLite(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}

	if err := seed.EnsureSeedUsers(db); err != nil {
		log.Fatal(err)
	}

	a := app.New(db, []byte(cfg.JWTSecret))
	r := gin.Default()
	routes.Register(r, a, cfg)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

