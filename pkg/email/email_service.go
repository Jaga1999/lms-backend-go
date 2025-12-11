package email

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"sync"

	"net/smtp"

	"github.com/Jaga1999/lms-backend/pkg/logger"
	"go.uber.org/zap"
)

// EmailService handles email sending via SMTP
type EmailService struct {
	fromEmail string
	fromName  string
	smtpHost  string
	smtpPort  int
	smtpUser  string
	smtpPass  string
	queue     chan *EmailJob
	wg        sync.WaitGroup
}

// EmailJob represents an email to be sent
type EmailJob struct {
	To      []string
	Subject string
	HTML    string
	Context context.Context
}

// NewEmailService creates a new email service
func NewEmailService(fromEmail, fromName, smtpHost string, smtpPort int, smtpUser, smtpPass string, workers int) *EmailService {
	service := &EmailService{
		fromEmail: fromEmail,
		fromName:  fromName,
		smtpHost:  smtpHost,
		smtpPort:  smtpPort,
		smtpUser:  smtpUser,
		smtpPass:  smtpPass,
		queue:     make(chan *EmailJob, 100),
	}

	// Start worker goroutines
	for i := 0; i < workers; i++ {
		service.wg.Add(1)
		go service.worker()
	}

	return service
}

// worker processes emails from the queue
func (s *EmailService) worker() {
	defer s.wg.Done()

	for job := range s.queue {
		if err := s.sendEmail(job); err != nil {
			logger.Error("Failed to send email",
				zap.Error(err),
				zap.Strings("to", job.To),
				zap.String("subject", job.Subject),
			)
		} else {
			logger.Info("Email sent successfully",
				zap.Strings("to", job.To),
				zap.String("subject", job.Subject),
			)
		}
	}
}

// sendEmail sends an email using SMTP (Mailhog)
func (s *EmailService) sendEmail(job *EmailJob) error {
	addr := fmt.Sprintf("%s:%d", s.smtpHost, s.smtpPort)
	auth := smtp.PlainAuth("", s.smtpUser, s.smtpPass, s.smtpHost)

	// Mailhog often needs no auth, handling empty user/pass
	if s.smtpUser == "" && s.smtpPass == "" {
		auth = nil
	}

	headers := make(map[string]string)
	headers["From"] = fmt.Sprintf("%s <%s>", s.fromName, s.fromEmail)
	headers["To"] = job.To[0] // Simplify for single recipient or join
	headers["Subject"] = job.Subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=\"UTF-8\""

	message := ""
	for k, v := range headers {
		message += fmt.Sprintf("%s: %s\r\n", k, v)
	}
	message += "\r\n" + job.HTML

	return smtp.SendMail(addr, auth, s.fromEmail, job.To, []byte(message))
}

// SendAsync queues an email for async sending
func (s *EmailService) SendAsync(ctx context.Context, to []string, subject, html string) {
	job := &EmailJob{
		To:      to,
		Subject: subject,
		HTML:    html,
		Context: ctx,
	}

	select {
	case s.queue <- job:
		// Email queued successfully
	default:
		logger.Warn("Email queue is full, dropping email",
			zap.Strings("to", to),
			zap.String("subject", subject),
		)
	}
}

// SendSync sends an email synchronously
func (s *EmailService) SendSync(ctx context.Context, to []string, subject, html string) error {
	job := &EmailJob{
		To:      to,
		Subject: subject,
		HTML:    html,
		Context: ctx,
	}

	return s.sendEmail(job)
}

// RenderTemplate renders an HTML template with data
func (s *EmailService) RenderTemplate(templatePath string, data interface{}) (string, error) {
	tmpl, err := template.ParseFiles(templatePath)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

// Close gracefully shuts down the email service
func (s *EmailService) Close() {
	close(s.queue)
	s.wg.Wait()
}
