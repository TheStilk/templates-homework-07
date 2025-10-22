package chatroom

import (
	"chat/mediator"
	"fmt"
)

type ChatRoom struct {
	users map[string]interface{ Receive(mediator.Message) }
}

func New() *ChatRoom {
	return &ChatRoom{
		users: make(map[string]interface{ Receive(mediator.Message) }),
	}
}

func (c *ChatRoom) RegisterUser(name string, user interface{ Receive(mediator.Message) }) {
	if _, exists := c.users[name]; exists {
		return
	}
	c.users[name] = user
	c.broadcastSystemMessage(fmt.Sprintf("%s joined the chat", name))
}

func (c *ChatRoom) UnregisterUser(name string) {
	if _, exists := c.users[name]; exists {
		delete(c.users, name)
		c.broadcastSystemMessage(fmt.Sprintf("%s left the chat", name))
	}
}

func (c *ChatRoom) Send(msg mediator.Message) {
	if _, exists := c.users[msg.Sender]; !exists {
		c.sendSystemMessage(msg.Sender, "You are not in the chat")
		return
	}

	if msg.Receiver == "" {
		c.broadcast(msg)
	} else {
		if receiver, ok := c.users[msg.Receiver]; ok {
			receiver.Receive(msg)
		} else {
			c.sendSystemMessage(msg.Sender, fmt.Sprintf("User %s not found", msg.Receiver))
		}
	}
}

func (c *ChatRoom) broadcast(msg mediator.Message) {
	for name, user := range c.users {
		if name != msg.Sender {
			user.Receive(msg)
		}
	}
}

func (c *ChatRoom) broadcastSystemMessage(text string) {
	sysMsg := mediator.Message{
		Sender: "[System]",
		Text:   text,
	}
	for _, user := range c.users {
		user.Receive(sysMsg)
	}
}

func (c *ChatRoom) sendSystemMessage(to, text string) {
	if u, ok := c.users[to]; ok {
		u.Receive(mediator.Message{
			Sender: "[System]",
			Text:   text,
		})
	}
}
