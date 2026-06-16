package main

import (
	"ascii-art-web-practice/artlogic"
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type Pagedata struct {
	Result string
}

var templ = template.Must(template.ParseFiles("templates/index.html", "templates/result.html"))

func HomeHandler(w http.ResponseWriter, req *http.Request) {
	if err := templ.ExecuteTemplate(w, "index.html", nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func ArtHandler(w http.ResponseWriter, req *http.Request) {
	txt := req.FormValue("text")
	baner := req.FormValue("banner")

	banner := fmt.Sprintf("%s.txt", baner)

	loaded, err := artlogic.LoadBanner(banner)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	output := artlogic.BuildArt(txt, loaded)
	data := Pagedata{Result: output}

	templ.ExecuteTemplate(w, "result.html", data)

}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", HomeHandler)
	mux.HandleFunc("POST /ascii-art", ArtHandler)

	println("server running on port 8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("server failed to start: %v", err)
	}
}






/*
1. Server
2. Frontend
3. connecting out logic to the server, and the server to the frontend

SERVER
- handlers
request --> server >> handlers --> page
response
*/