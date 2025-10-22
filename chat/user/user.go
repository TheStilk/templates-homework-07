package user

import (
	"chat/mediator"
	"fmt"
)

type User struct {
	Name string
	room mediator.IMediator
}

func New(name string, room mediator.IMediator) *User {
	u := &User{Name: name, room: room}
	room.RegisterUser(name, u)
	return u
}

func (u *User) SendMessage(text, to string) {
	u.room.Send(mediator.Message{
		Sender:   u.Name,
		Receiver: to,
		Text:     text,
	})
}

func (u *User) Leave() {
	u.room.UnregisterUser(u.Name)
}

func (u *User) Receive(msg mediator.Message) {
	if msg.Sender == "[System]" {
		fmt.Printf("[%s] %s\n", msg.Sender, msg.Text)
	} else if msg.Receiver == "" {
		fmt.Printf("%s: %s\n", msg.Sender, msg.Text)
	} else {
		fmt.Printf("[Private from %s] %s\n", msg.Sender, msg.Text)
	}
}
