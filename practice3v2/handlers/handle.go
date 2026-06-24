package handlers

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
)

const templStr = `
<!DOCTYPE html>
<html>
<head>
    <title>{{.Title}}</title>
</head>
<body>
    <h1>{{.Title}}</h1>
    <p>
	{{if eq .Style "bold"}}
	<strong>{{.Body}}</strong>
	{{else}}{{.Body}}{{end}}
	</p>
</body>
</html>
`

type PageData struct {
	Title string
	Body  string
	Style string
}

var templ = template.Must(template.New("page").Parse(templStr))

/*1*/
func MethodHandler(w http.ResponseWriter, req *http.Request) {
	method := req.Method

	fmt.Fprintf(w, "You made a %s request", method)
}

/*2*/
func EchoHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

/*
3
What does r.Header.Get() return for a header key that was never sent?
returns an empty string.
Is r.Header.Get("x-custom-token") the same as r.Header.Get("X-Custom-Token")?
yes it's the same because the header field is case insensitive.
*/
func HeadHandlers(w http.ResponseWriter, req *http.Request) {
	head := req.Header.Get("X-Custom-Token")
	if head == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("X-Custom-Token header is missing"))
		return
	} else {
		fmt.Fprintln(w, "Token received: abc123")
	}

	contype := req.Header.Get("Content-Type")
	if contype == "" {
		fmt.Fprintln(w, "Content-Type not provided")
	}

	fmt.Fprintln(w, contype)
}

/*4

 */

func FormHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, http.StatusText(405), http.StatusMethodNotAllowed)
		return
	}

	conttype := req.Header.Get("Content-Type")
	if conttype != "application/x-www-form-urlencoded" {
		http.Error(w, http.StatusText(415), http.StatusUnsupportedMediaType)
		return
	}

	err := req.ParseForm()
	if err != nil {
		http.Error(w, http.StatusText(500), http.StatusInternalServerError)
		return
	}

	username := req.Form.Get("username")
	language := req.Form.Get("language")

	if username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}
	if language == "" {
		http.Error(w, "language is required", http.StatusBadRequest)
		return
	}

	fmt.Fprintf(w, "Hello %s, you are coding in %s!", username, language)
}

/*6*/

func PingHandler(w http.ResponseWriter, req *http.Request) {
	fmt.Fprint(w, "pong")
}

func GreetHandler(w http.ResponseWriter, req *http.Request) {
	id := req.URL.Query().Get("name")

	if id != "" {
		fmt.Fprintf(w, "Greetings, %s!", id)
	} else {
		fmt.Fprint(w, "Greetings, Stranger!")
	}
}

/*7*/
func RendHandler(w http.ResponseWriter, req *http.Request) {

	title := req.URL.Query().Get("title")
	body := req.URL.Query().Get("body")
	style := req.URL.Query().Get("style")

	if title == "" || body == "" {
		http.Error(w, "title and body are required", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/html")

	data := PageData{
		Title: title,
		Body:  body,
		Style: style,
	}

	if err := templ.Execute(w, data); err != nil {
		http.Error(w, "template execution failed", http.StatusInternalServerError)
		return
	}
}
