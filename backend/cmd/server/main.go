package main

import (
	"dnscert/internal/api"
	"dnscert/internal/config"
	"dnscert/internal/db"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := db.Init(); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	api.SetupRoutes(r)

	log.Printf("Server starting on :%s", config.Cfg.Port)
	r.Run(":" + config.Cfg.Port)
}
