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

type UserModel struct {
	Name string
	Age  int
}

func main() {
	h := live.NewHandler()

	h.MountHandler = func(ctx context.Context, c *live.Socket) (any, error) {
		return &UserModel{
			Name: "Farid",
			Age:  32,
		}, nil
	}

	h.RenderHandler = func(ctx context.Context, rc *live.RenderContext) (io.Reader, error) {
		tmpl, err := template.New("home").Parse(`
			<!DOCTYPE html>
			<html>
			<head>
				<meta charset="UTF-8">
				<title>{{.Assigns.Name}}</title>
			</head>
			<body>
				<h1>User Information</h1>
				<p>Name: {{.Assigns.Name}}</p>
				<p>Age: {{.Assigns.Age}}</p>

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

	log.Println("Server running on http://localhost:8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}

}
