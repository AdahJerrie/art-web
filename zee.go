package main

import "net/http"

func HomePage()

func main() {
	http.HandleFunc("/home", HomePage)
}