package server

import (
	"hellow-world-api/internal/handler"
	"hellow-world-api/internal/service"
	"log"
	"net/http"
)

func Server() {
	svc := service.NewService()
	h := handler.NewHandler(svc)

	http.HandleFunc("/hello-world", h)

	addr := ":8080"
	log.Printf("starting server on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
