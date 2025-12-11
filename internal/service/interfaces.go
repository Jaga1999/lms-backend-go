package service

import "context"

// EmailSender defines the interface for sending emails
type EmailSender interface {
	SendAsync(ctx context.Context, to []string, subject, html string)
	SendSync(ctx context.Context, to []string, subject, html string) error
}
