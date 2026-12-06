package main

import (
	"bytes"
	"context"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/jfyne/live"
)

type CounterModel struct {
	Count int
}

func NewCounterModel(s *live.Socket) *CounterModel {
	model, ok := s.Assigns().(*CounterModel)

	if !ok {
		model = &CounterModel{
			Count: 0,
		}
	}

	return model
}

func increment(
	ctx context.Context,
	s *live.Socket,
	p live.Params,
) (any, error) {
	model := NewCounterModel(s)

	model.Count++

	return model, nil
}

func decrement(
	ctx context.Context,
	s *live.Socket,
	p live.Params,
) (any, error) {
	model := NewCounterModel(s)

	if model.Count > 0 {
		model.Count--
	}

	return model, nil
}

func main() {
	h := live.NewHandler()

	h.MountHandler = func(ctx context.Context, c *live.Socket) (any, error) {
		return &CounterModel{
			Count: 0,
		}, nil
	}

	h.HandleEvent("increment", increment)
	h.HandleEvent("decrement", decrement)

	tmpl, err := template.ParseFiles("templates/index.html")

	if err != nil {
		log.Fatal(err)
	}

	h.RenderHandler = func(ctx context.Context, rc *live.RenderContext) (io.Reader, error) {
		var buf bytes.Buffer

		if err := tmpl.Execute(&buf, rc); err != nil {
			return nil, err
		}

		return &buf, nil
	}

	staticDir, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	http.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir(staticDir+"/static")),
		),
	)

	http.Handle(
		"/",
		live.NewHttpHandler(context.Background(), h),
	)

	http.Handle("/live.js", live.Javascript{})

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
