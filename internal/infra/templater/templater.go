package templater

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"text/template"

	"github.com/Shteyd/botmanager/internal/domain"
)

//go:embed templates/*.gotmpl
var templateFS embed.FS

type Templater struct {
	driver *template.Template
}

func NewTemplater() (*Templater, error) {
	driver, err := template.ParseFS(templateFS, "templates/*.gotmpl")
	if err != nil {
		return nil, fmt.Errorf("failed to parse templates: %w", err)
	}

	return &Templater{
		driver: driver,
	}, nil
}

type reminderMessage struct {
	Reminder string
}

func (t *Templater) ReminderMessage(_ context.Context, message string) (string, error) {
	obj := reminderMessage{
		Reminder: message,
	}

	var buf bytes.Buffer
	err := t.driver.ExecuteTemplate(&buf, "reminder.gotmpl", obj)
	if err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

type showReminder struct {
	Name        string
	Description string
	Interval    string
	Message     string
}

func (t *Templater) ShowReminder(_ context.Context, reminder *domain.Reminder) (string, error) {
	obj := showReminder{
		Name:        reminder.Name(),
		Description: reminder.Description(),
		Interval:    reminder.TimeInterval(),
		Message:     reminder.Message(),
	}

	if len(obj.Description) == 0 {
		obj.Description = "Отсутствует"
	}

	var buf bytes.Buffer
	err := t.driver.ExecuteTemplate(&buf, "reminder_show.gotmpl", obj)
	if err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

func (t *Templater) ReminderNotFound() (string, error) {
	var buf bytes.Buffer
	err := t.driver.ExecuteTemplate(&buf, "reminder_notfound.gotmpl", nil)
	if err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

func (t *Templater) ReminderHelp() (string, error) {
	var buf bytes.Buffer
	err := t.driver.ExecuteTemplate(&buf, "reminder_help.gotmpl", nil)
	if err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}
