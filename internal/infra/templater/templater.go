package templater

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"text/template"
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

func (t *Templater) ReminderNotFound() (string, error) {
	var buf bytes.Buffer
	err := t.driver.ExecuteTemplate(&buf, "reminder_notfound.gotmpl", nil)
	if err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}
