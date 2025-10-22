package mediator

type Message struct {
	Sender   string
	Receiver string
	Text     string
}

type IMediator interface {
	Send(msg Message)
	RegisterUser(name string, user interface{ Receive(Message) })
	UnregisterUser(name string)
}
