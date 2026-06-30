package main

import (
	"ascii-art-web-practice/handlers"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	apimux := http.NewServeMux()
	mux.Handle("/api/", http.StripPrefix("/api", apimux))

	mux.HandleFunc("/method-inspector", handlers.MethodHandler)
	mux.HandleFunc("/echo", handlers.EchoHandler)
	mux.HandleFunc("/headers", handlers.HeadHandlers)
	mux.HandleFunc("/form", handlers.FormHandler)
	mux.HandleFunc("/render", handlers.RendHandler)
	apimux.HandleFunc("/v1/ping", handlers.PingHandler)
	apimux.HandleFunc("/v1/greet", handlers.GreetHandler)

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
