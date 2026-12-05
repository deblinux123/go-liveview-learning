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

const pageTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">

    <title>User Profile</title>

    <link rel="stylesheet" href="/static/style.css">
</head>

<body>

    <div class="container">

        <div class="card">

            <h1>User Profile</h1>

            <form live-submit="save-profile">

                <label>Name</label>

                <input
                    type="text"
                    name="name"
                    value="{{.Assigns.Name}}"
                    required
                >

                <label>Age</label>

                <input
                    type="number"
                    name="age"
                    value="{{.Assigns.Age}}"
                    min="0"
                    required
                >

                <button type="submit" class="save-btn">
                    Save Profile
                </button>

            </form>

            <hr>

            <h2>Hello, {{.Assigns.Name}}!</h2>

            <div class="age">
                Age: {{.Assigns.Age}}
            </div>

            <div class="actions">

                <button live-click="age-down">
                    - Decrease
                </button>

                <button live-click="age-up">
                    + Birthday
                </button>

            </div>

        </div>

    </div>

    <script src="/live.js"></script>

</body>
</html>
`

type UserModel struct {
	Name string
	Age  int
}

func (u *UserModel) Birthday() {
	u.Age++
}

func (u *UserModel) DecreaseAge() {
	if u.Age > 0 {
		u.Age--
	}
}

func NewUserModel(s *live.Socket) *UserModel {
	model, ok := s.Assigns().(*UserModel)

	if !ok {
		return &UserModel{
			Name: "Guest",
			Age:  18,
		}
	}

	return model
}

func ageUp(
	ctx context.Context,
	s *live.Socket,
	p live.Params,
) (any, error) {
	user := NewUserModel(s)

	user.Birthday()

	return user, nil
}

func ageDown(
	ctx context.Context,
	s *live.Socket,
	p live.Params,
) (any, error) {
	user := NewUserModel(s)

	user.DecreaseAge()

	return user, nil
}

func saveProfile(
	ctx context.Context,
	s *live.Socket,
	p live.Params,
) (any, error) {
	user := NewUserModel(s)

	user.Name = p.String("name")
	user.Age = p.Int("age")

	return user, nil
}

func main() {
	h := live.NewHandler()

	h.MountHandler = func(ctx context.Context, c *live.Socket) (any, error) {
		return &UserModel{
			Name: "farid",
			Age:  32,
		}, nil
	}

	h.RenderHandler = func(ctx context.Context, rc *live.RenderContext) (io.Reader, error) {
		tmpl, err := template.New("profile").Parse(pageTemplate)

		if err != nil {
			return nil, err
		}

		var buf bytes.Buffer

		if err := tmpl.Execute(&buf, rc); err != nil {
			return nil, err
		}

		return &buf, nil
	}

	h.HandleEvent("age-up", ageUp)
	h.HandleEvent("age-down", ageDown)
	h.HandleEvent("save-profile", saveProfile)

	http.Handle("/", live.NewHttpHandler(
		context.Background(),
		h,
	))

	http.Handle("/live.js", live.Javascript{})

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

	log.Println("Server running on http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
