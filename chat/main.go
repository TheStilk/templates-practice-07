package main

import (
	"fmt"
	"log"

	"chat/contract"
	"chat/mediator"
	"chat/participant"
)

func main() {
	chat := mediator.NewConcreteMediator()

	mad := participant.NewConcreteColleague("Mad", "general", chat)
	zhenis := participant.NewConcreteColleague("Zhenis", "general", chat)
	dilnaz := participant.NewConcreteColleague("Dilnaz", "general", chat)

	for _, p := range []contract.IColleague{mad, zhenis, dilnaz} {
		if err := chat.Register(p); err != nil {
			log.Fatal(err)
		}
	}

	mad.SendMessage("Hey everyone!")
	zhenis.SendPrivateMessage("Dilnaz", "Hey Dilnaz you are see new task on Templates?")
	dilnaz.SendMessage("Yeah, I see")

	fmt.Println("\n--- Chat history 'general' ---")
	history, err := chat.GetHistory("general")
	if err != nil {
		log.Fatal(err)
	}
	for _, msg := range history {
		if msg.Recipient != "" {
			fmt.Printf("[Private][%s → %s]: %s\n", msg.Sender, msg.Recipient, msg.Text)
		} else {
			fmt.Printf("[%s]: %s\n", msg.Sender, msg.Text)
		}
	}

	if err := chat.Unregister("Bob", "general"); err != nil {
		log.Println("Error of connection:", err)
	} else {
		fmt.Println("\nZhenis.")
	}

	err = mad.SendMessage("Zhenis, are you here?")
	if err != nil {
		fmt.Println("Message not send:", err)
	}
}
