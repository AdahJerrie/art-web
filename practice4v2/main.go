package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/method-inspector", MethodHandler)
	mux.HandleFunc("/echo", EchoHandler)
	// mux.HandleFunc("")
	// mux.HandleFunc("")
	// mux.HandleFunc("")
	// mux.HandleFunc("")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func MethodHandler(w http.ResponseWriter, req *http.Request) {
	method := req.Method

	fmt.Fprintf(w, "You made a %s request", method)
}

func EchoHandler(w http.ResponseWriter, req *http.Request) {
	// if req.Method != http.MethodPost {
	// 	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	// 	return
	// }

	content, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, "error na water", http.StatusNotFound)
		return
	}
	defer req.Body.Close()

	if len(content) == 0 {
		http.Error(w, "400 error na water", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(content))

}
