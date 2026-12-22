package widgets

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func helperEnv(mode string) []string {
	return append(os.Environ(), "DAIFUKU_WIDGET_HELPER="+mode)
}

func runHelper(t *testing.T) bool {
	t.Helper()
	switch os.Getenv("DAIFUKU_WIDGET_HELPER") {
	case "exit7":
		fmt.Fprintln(os.Stdout, "bye")
		os.Exit(7)
	case "sleep":
		fmt.Fprintln(os.Stdout, "sleeping")
		time.Sleep(30 * time.Second)
		os.Exit(0)
	case "stdin":
		b, _ := io.ReadAll(os.Stdin)
		fmt.Fprintf(os.Stdout, "got:%s\n", strings.TrimSpace(string(b)))
		os.Exit(0)
	case "stderr":
		fmt.Fprintln(os.Stdout, "out-line")
		fmt.Fprintln(os.Stderr, "err-line")
		os.Exit(0)
	case "term":
		fmt.Fprintln(os.Stdout, "ready")
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
	return false
}

func TestSubprocessHelper(t *testing.T) {
	if runHelper(t) {
		return
	}
}

func TestSubprocessLifecycleExit(t *testing.T) {
	if os.Getenv("DAIFUKU_WIDGET_HELPER") != "" {
		runHelper(t)
		return
	}
	_, p, _ := openWidgets(t, 20, 4, false)
	sub, err := NewSubprocess(p, os.Args[0], []string{"-test.run=^TestSubprocessLifecycleExit$"}, SubprocessOptions{
		Env: helperEnv("exit7"),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sub.Close() })
	if sub.Pid() <= 0 {
		t.Fatal("pid")
	}
	if err := sub.Wait(); err == nil && sub.ExitCode() != 7 {
		// Wait returns the exec error for a non-zero status.
	}
	select {
	case <-sub.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("done")
	}
	if sub.ExitCode() != 7 {
		t.Fatalf("exit %d state %v", sub.ExitCode(), sub.ExitState())
	}
	if sub.ExitState() == nil || sub.ExitState().ExitCode() != 7 {
		t.Fatalf("state %+v", sub.ExitState())
	}
	waitText(t, sub.Text, "bye")
	if err := sub.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSubprocessStdinAndStderr(t *testing.T) {
	if os.Getenv("DAIFUKU_WIDGET_HELPER") != "" {
		runHelper(t)
		return
	}
	_, p, _ := openWidgets(t, 20, 4, false)
	in, err := NewSubprocess(p, os.Args[0], []string{"-test.run=^TestSubprocessStdinAndStderr$"}, SubprocessOptions{
		Env:   helperEnv("stdin"),
		Stdin: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close() })
	if in.Stdin() == nil {
		t.Fatal("stdin")
	}
	if _, err := io.WriteString(in.Stdin(), "ping\n"); err != nil {
		t.Fatal(err)
	}
	_ = in.Stdin().Close()
	if err := in.Wait(); err != nil {
		t.Fatal(err)
	}
	waitText(t, in.Text, "got:ping")

	_, p2, _ := openWidgets(t, 20, 4, false)
	sep, err := NewSubprocess(p2, os.Args[0], []string{"-test.run=^TestSubprocessStdinAndStderr$"}, SubprocessOptions{
		Env:            helperEnv("stderr"),
		SeparateStderr: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sep.Close() })
	if err := sep.Wait(); err != nil {
		t.Fatal(err)
	}
	waitText(t, sep.Text, "out-line")
	if strings.Contains(sep.Text(), "err-line") {
		t.Fatalf("stderr mixed into plane: %q", sep.Text())
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(string(sep.Stderr()), "err-line") {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("stderr %q", sep.Stderr())
}

func TestSubprocessSignalsAndGraceful(t *testing.T) {
	if os.Getenv("DAIFUKU_WIDGET_HELPER") != "" {
		runHelper(t)
		return
	}
	_, p, _ := openWidgets(t, 20, 4, false)
	sub, err := NewSubprocess(p, os.Args[0], []string{"-test.run=^TestSubprocessSignalsAndGraceful$"}, SubprocessOptions{
		Env: helperEnv("sleep"),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sub.Close() })
	waitText(t, sub.Text, "sleeping")
	if sub.ExitCode() != -1 {
		t.Fatalf("running exit %d", sub.ExitCode())
	}
	if runtime.GOOS == "windows" {
		if err := sub.Terminate(); err != nil {
			t.Fatal(err)
		}
	} else {
		if err := sub.Signal(os.Interrupt); err != nil {
			t.Fatal(err)
		}
	}
	if err := sub.Wait(); err == nil && runtime.GOOS != "windows" {
		// signaled processes usually return a wait error
	}
	select {
	case <-sub.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("signal did not stop child")
	}

	_, p2, _ := openWidgets(t, 20, 4, false)
	slow, err := NewSubprocess(p2, os.Args[0], []string{"-test.run=^TestSubprocessSignalsAndGraceful$"}, SubprocessOptions{
		Env: helperEnv("term"),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { slow.Close() })
	waitText(t, slow.Text, "ready")
	if err := slow.CloseGraceful(200 * time.Millisecond); err != nil {
		t.Fatal(err)
	}
	select {
	case <-slow.Done():
	default:
		t.Fatal("graceful close left child running")
	}

	_, p3, _ := openWidgets(t, 20, 4, false)
	killed, err := NewSubprocess(p3, os.Args[0], []string{"-test.run=^TestSubprocessSignalsAndGraceful$"}, SubprocessOptions{
		Env: helperEnv("sleep"),
	})
	if err != nil {
		t.Fatal(err)
	}
	waitText(t, killed.Text, "sleeping")
	if err := killed.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := killed.Wait(); err == nil && killed.ExitCode() == 0 && runtime.GOOS != "windows" {
		t.Fatal("kill should not look like a clean exit")
	}
	if err := killed.Close(); err != nil {
		t.Fatal(err)
	}
}
