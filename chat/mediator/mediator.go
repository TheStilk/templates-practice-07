package mediator

import (
	"errors"
	"sync"

	"chat/contract"
)

type ConcreteMediator struct {
	chats map[string]map[string]contract.IColleague
	log   map[string][]contract.Message
	mu    sync.RWMutex
}

func NewConcreteMediator() *ConcreteMediator {
	return &ConcreteMediator{
		chats: make(map[string]map[string]contract.IColleague),
		log:   make(map[string][]contract.Message),
	}
}

func (m *ConcreteMediator) Register(p contract.IColleague) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	chatID := p.GetChatID()
	name := p.GetName()

	if _, exists := m.chats[chatID]; !exists {
		m.chats[chatID] = make(map[string]contract.IColleague)
		m.log[chatID] = []contract.Message{}
	}

	if _, exists := m.chats[chatID][name]; exists {
		return errors.New("participant already registered in chat")
	}

	m.chats[chatID][name] = p
	return nil
}

func (m *ConcreteMediator) Unregister(name string, chatID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	chat, exists := m.chats[chatID]
	if !exists {
		return errors.New("chat not found")
	}

	if _, exists := chat[name]; !exists {
		return errors.New("participant not found in chat")
	}

	delete(chat, name)
	return nil
}

func (m *ConcreteMediator) Send(senderName, text, chatID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	chat, exists := m.chats[chatID]
	if !exists {
		return errors.New("chat not found")
	}

	if _, exists := chat[senderName]; !exists {
		return errors.New("sender not registered in chat")
	}

	msg := contract.Message{
		Sender: senderName,
		Text:   text,
		ChatID: chatID,
	}
	m.log[chatID] = append(m.log[chatID], msg)

	for name, colleague := range chat {
		if name != senderName {
			colleague.Receive(text, senderName, "")
		}
	}
	return nil
}

func (m *ConcreteMediator) SendPrivate(senderName, recipientName, text, chatID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	chat, exists := m.chats[chatID]
	if !exists {
		return errors.New("chat not found")
	}

	if _, senderExists := chat[senderName]; !senderExists {
		return errors.New("sender not registered in chat")
	}

	recipient, recipientExists := chat[recipientName]
	if !recipientExists {
		return errors.New("recipient not found in chat")
	}

	msg := contract.Message{
		Sender:    senderName,
		Recipient: recipientName,
		Text:      text,
		ChatID:    chatID,
	}
	m.log[chatID] = append(m.log[chatID], msg)

	recipient.Receive(text, senderName, senderName)
	return nil
}

func (m *ConcreteMediator) GetHistory(chatID string) ([]contract.Message, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	history, exists := m.log[chatID]
	if !exists {
		return nil, errors.New("chat not found")
	}
	return history, nil
}
