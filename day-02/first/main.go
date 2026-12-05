package main

import (
	"context"
	"fmt"

	"github.com/jfyne/live"
)

type UserModel struct {
	Name string
	Age  int
}

func (u *UserModel) Birthday() {
	u.Age++
}

func main() {
	h := live.NewHandler()

	h.MountHandler = func(ctx context.Context, c *live.Socket) (any, error) {
		user := &UserModel{
			Name: "Farid",
			Age:  32,
		}

		user.Birthday()
		return user, nil
	}

	user, err := h.MountHandler(context.Background(), nil)

	if err != nil {
		panic(err)
	}

	fmt.Println(user)

}
