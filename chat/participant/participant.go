package participant

import (
	"fmt"

	"chat/contract"
)

type ConcreteColleague struct {
	name     string
	chatID   string
	mediator contract.IMediator
}

func NewConcreteColleague(name, chatID string, mediator contract.IMediator) *ConcreteColleague {
	return &ConcreteColleague{
		name:     name,
		chatID:   chatID,
		mediator: mediator,
	}
}

func (c *ConcreteColleague) GetName() string {
	return c.name
}

func (c *ConcreteColleague) GetChatID() string {
	return c.chatID
}

func (c *ConcreteColleague) SendMessage(text string) error {
	return c.mediator.Send(c.name, text, c.chatID)
}

func (c *ConcreteColleague) SendPrivateMessage(recipientName, text string) error {
	return c.mediator.SendPrivate(c.name, recipientName, text, c.chatID)
}

func (c *ConcreteColleague) Receive(text, sender, privateFrom string) {
	if privateFrom != "" {
		fmt.Printf("[Private][%s → %s]: %s\n", sender, c.name, text)
	} else {
		fmt.Printf("[%s]: %s\n", sender, text)
	}
}
