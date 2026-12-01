package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRootCommandDisplaysHelp(t *testing.T) {
	cmd := NewRootCommand()

	var output bytes.Buffer

	cmd.SetOut(&output)
	cmd.SetErr(&output)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := output.String()

	expected := []string{
		"Usage:",
		"aop [flags]",
		"A local-first, agent-neutral platform",
	}

	for _, value := range expected {
		if !strings.Contains(result, value) {
			t.Errorf("expected output to contain %q", value)
		}
	}
}

func TestRootCommandHelpFlag(t *testing.T) {
	cmd := NewRootCommand()

	var output bytes.Buffer

	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(output.String(), "Usage:") {
		t.Error("expected help usage in output")
	}
}
