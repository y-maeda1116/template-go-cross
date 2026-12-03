package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestHelloCommand_Success(t *testing.T) {
	cmd := NewHelloCommand()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"--name", "Gopher"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got := out.String(); got != "Hello, Gopher!\n" {
		t.Errorf("unexpected output: %q", got)
	}
}

func TestHelloCommand_DefaultName(t *testing.T) {
	cmd := NewHelloCommand()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got := out.String(); got != "Hello, World!\n" {
		t.Errorf("unexpected output: %q", got)
	}
}

func TestHelloCommand_ReturnsErrorOnFailure(t *testing.T) {
	wantErr := errors.New("boom")
	cmd := newHelloCommand(func(string) (string, error) { return "", wantErr })
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs([]string{})

	err := cmd.Execute()
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected %v, got %v", wantErr, err)
	}
	if out.Len() != 0 {
		t.Errorf("stdout should be empty on error, got %q", out.String())
	}
	if !strings.Contains(errOut.String(), "boom") {
		t.Errorf("stderr should contain the error message, got %q", errOut.String())
	}
	if strings.Contains(errOut.String(), "Usage:") {
		t.Errorf("usage should not be printed on runtime error, got %q", errOut.String())
	}
}
