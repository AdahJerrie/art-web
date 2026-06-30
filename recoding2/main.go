package main

import (
	"fmt"
	"html/template"
	"net/http"
)

type PageData struct {
	Result string
	Text   string
	Banner string
}

var tmpl = template.Must(template.ParseFiles("templates/index.html"))

func handleHome(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "405 inavalid method", http.StatusMethodNotAllowed)
		return
	}

	if req.URL.Path != "/" {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	if err := tmpl.Execute(w, nil); err != nil {
		http.Error(w, "500 server error", http.StatusInternalServerError)
		return
	}
}

func handleAscii(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "405 wrong method", http.StatusMethodNotAllowed)
		return
	}

	if req.URL.Path != "/ascii-art" {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	text := req.FormValue("text")
	banner := req.FormValue("banner")

	if banner != "standard" && banner != "shadow" && banner != "thinkertoy" {
		http.Error(w, "404 banner not found", http.StatusNotFound)
		return
	}

	if text == "" || banner == "" {
		http.Error(w, "400 empty file", http.StatusBadRequest)
		return
	}

	bans := fmt.Sprintf("%s.txt", banner)

	output, err := BuildArt(text, bans)
	if err != nil {
		http.Error(w, "error building art", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Result: output,
		Text:   text,
		Banner: bans,
	}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "500 server error", http.StatusInternalServerError)
		return
	}
}

func handleSwitch(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "405 wrong method", http.StatusMethodNotAllowed)
		return
	}

	if req.URL.Path != "/ascii-art-switch" {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	text := req.URL.Query().Get("text")
	banner := req.URL.Query().Get("banner")

	if banner != "standard" && banner != "shadow" && banner != "thinkertoy" {
		http.Error(w, "404 banner not found", http.StatusNotFound)
		return
	}

	if text == "" || banner == "" {
		http.Error(w, "400 empty file", http.StatusBadRequest)
		return
	}

	bans := fmt.Sprintf("%s.txt", banner)

	output, err := BuildArt(text, bans)
	if err != nil {
		http.Error(w, "error building art", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Result: output,
		Text:   text,
		Banner: bans,
	}
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "500 server error", http.StatusInternalServerError)
		return
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleHome)
	mux.HandleFunc("/ascii-art", handleAscii)
	mux.HandleFunc("/ascii-art-switch", handleSwitch)

	fmt.Println("server running")
	http.ListenAndServe(":8080", mux)
}
