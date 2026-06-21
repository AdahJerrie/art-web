package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", HomeHandler)
	mux.HandleFunc("/hello", HelloHandler)
	mux.HandleFunc("/count", CountHandler)
	mux.HandleFunc("/calculate", CalcHandler)
	mux.HandleFunc("/agent", AgentHandler)
	mux.HandleFunc("/dashboard", DashHandler)
	mux.HandleFunc("/legacy", LegacyHandler)
	mux.HandleFunc("/v2", v2Handler)

	log.Println("server is about running")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

func HomeHandler(w http.ResponseWriter, req *http.Request) {
	fmt.Fprint(w, "pong")
}

func HelloHandler(w http.ResponseWriter, req *http.Request) {

	if req.Method != http.MethodGet {
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := req.URL.Query().Get("name")
	id_age := req.URL.Query().Get("age")
	if id != "" {
		fmt.Fprintf(w, "Hello, %s! is %s years old", id, id_age)
	} else {
		fmt.Fprint(w, "Hello, Guest!")
	}

}

func CountHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method == http.MethodGet {
		http.Error(w, "Send a POST request with text to count words", http.StatusMethodNotAllowed)
		return
	} else if req.Method == http.MethodPost {
		content, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, "error reading content", http.StatusBadRequest)
			return
		}
		defer req.Body.Close()

		count := 0
		for range content {
			count++
		}
		fmt.Fprintf(w, "%v", count)
	}
}

func CalcHandler(w http.ResponseWriter, req *http.Request) {
	OP := req.URL.Query().Get("op")
	A := req.URL.Query().Get("a")
	B := req.URL.Query().Get("b")

	convA, err := strconv.Atoi(A)
	if err != nil {
		http.Error(w, "error converting", http.StatusBadRequest)
		return
	}
	convB, err := strconv.Atoi(B)
	if err != nil {
		http.Error(w, "error converting", http.StatusBadRequest)
		return
	}

	switch OP {
	case "add":
		result := convA + convB
		fmt.Fprintf(w, "%v", result)

	case "subtract":
		result := convA - convB
		fmt.Fprintf(w, "%v", result)

	case "multiply":
		result := convA * convB
		fmt.Fprintf(w, "%v", result)

	default:
		http.Error(w, "400 Bad request", http.StatusBadRequest)
		return
	}
}

func AgentHandler(w http.ResponseWriter, req *http.Request) {
	details := req.Header.Get("User-Agent")

	if details == "" {
		http.Error(w, "empty header", http.StatusNotFound)
		return
	}
	fmt.Fprintf(w, "You are visiting us using: %s", details)
}

func DashHandler(w http.ResponseWriter, req *http.Request) {
	keys := req.Header.Get("X-API-Key")

	secretKey := "secret123"

	if keys != secretKey {
		http.Error(w, "401 unauthorized", http.StatusUnauthorized)
		return
	}

	if keys == secretKey {
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("Welcome"))
		return
	}
}

func LegacyHandler(w http.ResponseWriter, req *http.Request) {
	http.Redirect(w, req, "/v2", http.StatusMovedPermanently)
}

func v2Handler(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintln(w, "Welcome to version 2")
}
