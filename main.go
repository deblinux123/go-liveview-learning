package main

import (
	"bytes"
	"context"
	"html/template"
	"io"
	"log"
	"net/http"

	"github.com/jfyne/live"
)

type PageModel struct {
	Title   string
	Message string
}

func main() {
	h := live.NewHandler()

	h.MountHandler = func(ctx context.Context, c *live.Socket) (any, error) {
		return &PageModel{
			Title:   "Learning Go Live",
			Message: "Hello, this is the first",
		}, nil
	}

	h.RenderHandler = func(ctx context.Context, rc *live.RenderContext) (io.Reader, error) {
		tmpl, err := template.New("home").Parse(`
			<!DOCTYPE html>
			<html>
			<head>
				<meta charset="UTF-8">
				<title>{{.Assigns.Title}}</title>
			</head>
			<body>
				<h1>{{.Assigns.Title}}</h1>
				<p>{{.Assigns.Message}}</p>

				<script src="/live.js"></script>
			</body>
			</html>
		`)

		if err != nil {
			return nil, err
		}

		var buf bytes.Buffer

		if err := tmpl.Execute(&buf, rc); err != nil {
			return nil, err
		}

		return &buf, nil
	}

	http.Handle("/", live.NewHttpHandler(
		context.Background(),
		h,
	))

	http.Handle("/live.js", live.Javascript{})

	log.Println("server running on http://localhost:8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
