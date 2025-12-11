package testutil

import (
	"context"
	"sync"
)

// MockEmailService is a mock implementation of EmailSender
type MockEmailService struct {
	SentEmails []SentEmail
	mu         sync.Mutex
}

type SentEmail struct {
	To      []string
	Subject string
	HTML    string
}

func NewMockEmailService() *MockEmailService {
	return &MockEmailService{
		SentEmails: make([]SentEmail, 0),
	}
}

func (m *MockEmailService) SendAsync(ctx context.Context, to []string, subject, html string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SentEmails = append(m.SentEmails, SentEmail{
		To:      to,
		Subject: subject,
		HTML:    html,
	})
}

func (m *MockEmailService) SendSync(ctx context.Context, to []string, subject, html string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.SentEmails = append(m.SentEmails, SentEmail{
		To:      to,
		Subject: subject,
		HTML:    html,
	})
	return nil
}
