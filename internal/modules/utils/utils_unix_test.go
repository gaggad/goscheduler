// +build !windows

package utils

import (
	"strings"
	"testing"
	"time"

	"golang.org/x/net/context"
)

func TestExecShellFailsOnIntermediateCommandError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Multi-line script where an earlier command fails but the last command succeeds.
	script := "echo step1\nfalse\necho step2"
	output, err := ExecShell(ctx, script)
	if err == nil {
		t.Fatalf("expected ExecShell to return error when an intermediate command fails, got nil (output=%q)", output)
	}
	if !strings.Contains(output, "step1") {
		t.Fatalf("expected output to contain step1, got %q", output)
	}
}

func TestExecShellSucceedsWhenAllCommandsSucceed(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	script := "echo step1\necho step2"
	output, err := ExecShell(ctx, script)
	if err != nil {
		t.Fatalf("expected ExecShell to succeed, got error: %v (output=%q)", err, output)
	}
	if !strings.Contains(output, "step1") || !strings.Contains(output, "step2") {
		t.Fatalf("unexpected output: %q", output)
	}
}
