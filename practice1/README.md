# ASCII Art Web

A web-based ASCII art generator built with Go. Type any text into the browser, pick a banner style, and get back fully rendered ASCII art — all served from a Go HTTP server with no external dependencies.

---

## Description

ASCII Art Web is the web extension of the ascii-art CLI tool. It takes the core rendering engine — banner loading, character mapping, and art building — and wraps it in an HTTP server that serves a browser-based GUI. Users interact through a simple HTML form, the server processes the input and returns the rendered ASCII art displayed directly on the page.

The server is built entirely with Go's standard library. No frameworks, no external packages.

---

## Usage

### Prerequisites

- Go 1.18 or higher
- A Unix/Linux terminal
- Banner files in a `banners/` directory at the project root

### Project Structure

```
ascii-art-web/
├── main.go
├── banner.go
├── build.go
├── render.go
├── splitvalidate.go
├── templates/
│   └── index.html
└── banners/
    ├── standard.txt
    ├── shadow.txt
    └── thinkertoy.txt
```

### Running the Server

```bash
git clone https://github.com/AdahJerrie/ascii-art-web.git
cd ascii-art-web
go run .
```

The server starts on port `8080`. Open your browser and visit:

```
http://localhost:8080
```

### Using the App

1. Type your text into the input field
2. Select a banner style — Standard, Shadow, or Thinkertoy
3. Click **Generate**
4. The ASCII art renders below the form on the same page

---

## Implementation Details

### Algorithm

**Banner Loading — `banner.go`**

The banner files contain ASCII art representations of every printable character (ASCII 32–126). Each character occupies exactly 9 lines — one blank separator line followed by 8 rows of art. `LoadBanner` reads the file, splits on newlines, and maps each character's rune value to its 8-row slice:

```
character index = (ASCII value - 32) × 9
art rows        = lines[index+1 : index+9]
```

The result is a `map[rune][]string` where each rune maps to its 8 art rows.

**Rendering — `render.go`**

`Render` takes an input string and the banner map and produces 8 output strings — one per row. For each row it loops over every character in the input, looks up that character's banner row, and concatenates them left to right. This means each of the 8 output strings is a full horizontal slice of the complete ASCII art output.

```
input: "Hi"

row 0: [H row 0][i row 0]
row 1: [H row 1][i row 1]
...
row 7: [H row 7][i row 7]
```

**Building — `build.go`**

`BuildArt` handles multi-line input by splitting on the literal string `\n`. Each segment is passed through `Render` independently. Empty segments (representing blank lines between words) write a newline to preserve the intended spacing. All rendered rows are joined with newlines into a single output string.

**HTTP Server — `main.go`**

The server registers two handlers and listens on `:8080`:

`GET /` — `homeHandler` validates the path is exactly `/`, then executes the HTML template with no data. Any other path returns `404 Not Found`.

`POST /ascii-art` — `asciiHandler` validates the request method, reads `text` and `banner` from the form, constructs the banner file path, loads the banner, runs `BuildArt`, then executes the template with the result injected into the `Result` key. The template renders it inside a `<pre>` tag to preserve whitespace and newlines.

**Template — `templates/index.html`**

A single Go template serves both the empty form (on `GET /`) and the result page (on `POST /ascii-art`). The `{{.Result}}` placeholder is populated by the server after rendering. When empty — on initial page load — nothing is displayed in its place.

```html
<pre>{{.Result}}</pre>
```

The template is parsed once at package level using `template.Must`, which panics on failure at startup rather than serving a broken page:

```go
var templ = template.Must(template.ParseFiles("templates/index.html"))
```

### HTTP Status Codes

| Code | Condition |
|---|---|
| `200 OK` | Successful page load or art generation |
| `400 Bad Request` | Empty text or banner field submitted |
| `404 Not Found` | Unknown path or banner file missing |
| `500 Internal Server Error` | Template execution failure |

---

## Authors

- [Jerrie Adah](https://github.com/AdahJerrie)

Built as part of the learn2earn Go curriculum.
