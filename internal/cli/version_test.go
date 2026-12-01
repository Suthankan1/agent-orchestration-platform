
package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionCommandDisplaysBuildInformation(t *testing.T) {
	cmd := NewRootCommand()

	var output bytes.Buffer

	cmd.SetOut(&output)
	cmd.SetErr(&output)
	cmd.SetArgs([]string{"version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{
		"aop version dev",
		"commit: unknown",
		"built: unknown",
	}

	for _, value := range expected {
		if !strings.Contains(output.String(), value) {
			t.Errorf("expected output to contain %q", value)
		}
	}
}
