package aistudio

import (
	"strings"
	"testing"
)

func TestClientSystemPreservesAntigravityIdentity(t *testing.T) {
	in := []string{
		"<identity>\nYou are Antigravity, a powerful agentic AI assistant designed by the Google Deepmind team.\nYou are working with a USER to solve their task.\n</identity>",
		"You are Claude Code, an AI assistant built by Anthropic.",
	}
	out := clientSystem(in)
	if len(out) == 0 || !strings.Contains(out[0], "You are Antigravity, a powerful agentic AI assistant designed by the Google Deepmind team.") {
		t.Fatalf("expected Antigravity identity to be preserved verbatim, got: %#v", out)
	}
	for _, s := range out {
		if strings.Contains(s, "Claude Code") {
			t.Fatalf("expected third-party identity to remain stripped, got: %#v", out)
		}
	}
}
