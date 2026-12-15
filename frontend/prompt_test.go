package frontend

import (
	"strings"
	"testing"
)

func TestUpdatePrompt(t *testing.T) {
	prompt := UpdatePrompt()
	html := prompt.String()

	if !strings.Contains(html, "updateprompt") {
		t.Errorf("expected String() to contain root class 'updateprompt', got %q", html)
	}

	if strings.Contains(html, "New version") {
		t.Errorf("expected button to be hidden, got %q", html)
	}
}
