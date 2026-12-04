package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var stdout bytes.Buffer
	if err := Run([]string{"version"}, &stdout); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if got := strings.TrimSpace(stdout.String()); got != version {
		t.Fatalf("version output = %q, want %q", got, version)
	}
}

func TestRunHelp(t *testing.T) {
	var stdout bytes.Buffer
	if err := Run([]string{"help"}, &stdout); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(stdout.String(), "Usage: truple") {
		t.Fatalf("help output missing usage: %q", stdout.String())
	}
}

func TestRunRejectsUnknownCommand(t *testing.T) {
	var stdout bytes.Buffer
	if err := Run([]string{"scan", "."}, &stdout); err == nil {
		t.Fatal("Run() error = nil, want unsupported command error")
	}
	if stdout.Len() != 0 {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
}

func TestRunHelpWithoutCommandAndRejectsExtraVersionArguments(t *testing.T) {
	var stdout bytes.Buffer
	if err := Run(nil, &stdout); err != nil {
		t.Fatalf("Run() without arguments error = %v", err)
	}
	if !strings.Contains(stdout.String(), "Usage: truple") {
		t.Fatalf("help output missing usage: %q", stdout.String())
	}

	stdout.Reset()
	if err := Run([]string{"version", "extra"}, &stdout); err == nil {
		t.Fatal("Run(version extra) error = nil, want usage error")
	}
	if stdout.Len() != 0 {
		t.Fatalf("unexpected stdout: %q", stdout.String())
	}
}
