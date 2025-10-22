package main

import (
	"chat/chatroom"
	"chat/user"
)

func main() {
	room := chatroom.New()

	mad := user.New("Mad", room)
	zhenis := user.New("Zhenis", room)
	dilnaz := user.New("Dilnaz", room)

	mad.SendMessage("Hey yo everyone!", "")
	zhenis.SendMessage("Hi Madiyar!", "")
	dilnaz.SendMessage("Hey Zhenis, can I join?", "Zhenis")
	mad.SendMessage("This should fail", "")

	zhenis.Leave()

	mad.SendMessage("Zhenis left, right? Why? It's your fault, Dilnaz :(", "")
}
