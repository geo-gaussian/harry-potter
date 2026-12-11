package runner

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestFakeRunnerPlaysResponsesInOrder(t *testing.T) {
	fake := NewFake(
		Response{Stdout: []byte("first"), ExitCode: 0},
		Response{Stdout: []byte("second"), Stderr: []byte("warn"), ExitCode: 2},
	)

	first, err := fake.Run(context.Background(), "/sbin/zfs", "list")
	if err != nil {
		t.Fatalf("first Run error: %v", err)
	}
	if got := string(first.Stdout); got != "first" {
		t.Errorf("first Stdout = %q, want %q", got, "first")
	}

	second, err := fake.Run(context.Background(), "/sbin/zfs", "list", "-H")
	if err != nil {
		t.Fatalf("second Run error: %v", err)
	}
	if got := string(second.Stdout); got != "second" {
		t.Errorf("second Stdout = %q, want %q", got, "second")
	}
	if second.ExitCode != 2 {
		t.Errorf("second ExitCode = %d, want 2", second.ExitCode)
	}
	if fake.Remaining() != 0 {
		t.Errorf("Remaining() = %d, want 0", fake.Remaining())
	}
}

func TestFakeRunnerExhaustedQueueReturnsZeroResult(t *testing.T) {
	fake := NewFake()

	result, err := fake.Run(context.Background(), "/bin/true")
	if err != nil {
		t.Fatalf("Run error: %v", err)
	}
	if result.ExitCode != 0 || result.Stdout != nil || result.Stderr != nil {
		t.Errorf("Result = %+v, want a zero result", result)
	}
}

func TestFakeRunnerReturnsScriptedError(t *testing.T) {
	boom := errors.New("boom")
	fake := NewFake(Response{Err: boom})

	if _, err := fake.Run(context.Background(), "/sbin/jail"); !errors.Is(err, boom) {
		t.Fatalf("Run error = %v, want %v", err, boom)
	}
}

func TestFakeRunnerRecordsCallsInOrder(t *testing.T) {
	fake := NewFake()
	ctx := context.Background()

	_, _ = fake.Run(ctx, "/sbin/zfs", "list", "-H")
	_, _ = fake.RunInput(ctx, strings.NewReader("ignored"), "/usr/sbin/jexec", "1", "true")
	_, _ = fake.RunAttached(ctx, "/bin/sh")

	calls := fake.Calls()
	want := []Call{
		{Name: "/sbin/zfs", Args: []string{"list", "-H"}},
		{Name: "/usr/sbin/jexec", Args: []string{"1", "true"}},
		{Name: "/bin/sh"},
	}
	if len(calls) != len(want) {
		t.Fatalf("recorded %d calls, want %d", len(calls), len(want))
	}
	for i, call := range calls {
		if call.Name != want[i].Name {
			t.Errorf("call %d name = %q, want %q", i, call.Name, want[i].Name)
		}
		if strings.Join(call.Args, " ") != strings.Join(want[i].Args, " ") {
			t.Errorf("call %d args = %v, want %v", i, call.Args, want[i].Args)
		}
	}
}

func TestFakeRunnerStreamsScriptedStdout(t *testing.T) {
	fake := NewFake(Response{Stdout: []byte("first"), Stderr: []byte("warn")})
	var stdout strings.Builder

	result, err := fake.Stream(context.Background(), &stdout, "/usr/bin/xz", "-dc", "base.txz")
	if err != nil {
		t.Fatalf("Stream error: %v", err)
	}
	if got := stdout.String(); got != "first" {
		t.Errorf("streamed stdout = %q, want %q", got, "first")
	}
	if result.Stdout != nil {
		t.Errorf("Result.Stdout = %q, want nil", result.Stdout)
	}
	if got := string(result.Stderr); got != "warn" {
		t.Errorf("Stderr = %q, want %q", got, "warn")
	}
	if got := fake.Calls()[0]; got.Name != "/usr/bin/xz" || strings.Join(got.Args, " ") != "-dc base.txz" {
		t.Errorf("recorded call = %+v", got)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestFakeRunnerStreamReportsAWriteFailure(t *testing.T) {
	fake := NewFake(Response{Stdout: []byte("first")})

	if _, err := fake.Stream(context.Background(), failingWriter{}, "/usr/bin/xz"); err == nil {
		t.Fatal("Stream returned no error")
	}
}

func TestFakeRunnerCallsReturnsACopy(t *testing.T) {
	fake := NewFake()
	_, _ = fake.Run(context.Background(), "/bin/true")

	calls := fake.Calls()
	calls[0].Name = "mutated"

	if got := fake.Calls()[0].Name; got != "/bin/true" {
		t.Errorf("recorded name = %q, want %q", got, "/bin/true")
	}
}
