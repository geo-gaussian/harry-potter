// Package runner executes host commands with separate arguments.
//
// Every adapter that talks to the host goes through CommandRunner, so that
// business logic never imports os/exec and tests can replay scripted results
// without running anything. The name is always a fixed binary path and the
// arguments are passed separately; no caller builds a shell command line.
package runner

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
)

// Result is the outcome of one host command.
type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// CommandRunner executes a host command.
type CommandRunner interface {
	// Run executes name with args and captures stdout and stderr.
	// A non-zero exit is reported in Result.ExitCode with a nil error;
	// an error means the command could not be executed or was cancelled.
	Run(ctx context.Context, name string, args ...string) (Result, error)

	// RunInput is Run with a supplied standard input.
	RunInput(ctx context.Context, stdin io.Reader, name string, args ...string) (Result, error)

	// RunAttached executes with the process's standard streams.
	RunAttached(ctx context.Context, name string, args ...string) (Result, error)
}

// osExecRunner is the only implementation that executes a host command. It is
// excluded from the per-package coverage gate and exercised with harmless real
// commands instead.
type osExecRunner struct{}

var _ CommandRunner = osExecRunner{}

// New returns the runner for real host commands.
func New() CommandRunner {
	return osExecRunner{}
}

// Run implements CommandRunner.
func (r osExecRunner) Run(ctx context.Context, name string, args ...string) (Result, error) {
	return r.execute(ctx, nil, false, name, args...)
}

// RunInput implements CommandRunner.
func (r osExecRunner) RunInput(ctx context.Context, stdin io.Reader, name string, args ...string) (Result, error) {
	return r.execute(ctx, stdin, false, name, args...)
}

// RunAttached implements CommandRunner.
func (r osExecRunner) RunAttached(ctx context.Context, name string, args ...string) (Result, error) {
	return r.execute(ctx, nil, true, name, args...)
}

func (r osExecRunner) execute(ctx context.Context, stdin io.Reader, attached bool, name string, args ...string) (Result, error) {
	cmd := exec.CommandContext(ctx, name, args...)

	var stdout, stderr bytes.Buffer
	if attached {
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	} else {
		cmd.Stdin = stdin
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
	}

	err := cmd.Run()
	result := Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	if err == nil {
		return result, nil
	}

	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		result.ExitCode = exitError.ExitCode()
		return result, nil
	}
	return result, err
}
