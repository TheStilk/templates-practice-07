package contract

type Message struct {
	Sender    string
	Recipient string
	Text      string
	ChatID    string
}

type IMediator interface {
	Register(p IColleague) error
	Unregister(name string, chatID string) error
	Send(senderName, text, chatID string) error
	SendPrivate(senderName, recipientName, text, chatID string) error
	GetHistory(chatID string) ([]Message, error)
}

type IColleague interface {
	GetName() string
	GetChatID() string
	SendMessage(text string) error
	SendPrivateMessage(recipientName, text string) error
	Receive(text, sender, privateFrom string)
}
