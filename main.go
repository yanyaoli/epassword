package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/yanyaoli/epassword/internal/server"
)

//go:embed web/*
var embeddedAssets embed.FS

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           server.NewHandler(embeddedAssets),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("E-PASSWORD Go server listening on http://localhost:%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
