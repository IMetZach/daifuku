package daifuku

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func TestTickOptIn(t *testing.T) {
	s, _, _ := openTest(t, 8, 2)
	select {
	case ev := <-s.Events():
		t.Fatalf("idle screen woke with %T", ev)
	case <-time.After(80 * time.Millisecond):
	}
}

func TestWithTickDelivers(t *testing.T) {
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	scr, err := Open(
		WithInput(pr),
		WithOutput(&out),
		WithSize(8, 2),
		WithoutTTY(),
		WithTick(30*time.Millisecond),
	)
	if err != nil {
		pr.Close()
		pw.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		scr.Close()
		pw.Close()
		pr.Close()
	})
	deadline := time.After(2 * time.Second)
	var ticks int
	for ticks < 2 {
		select {
		case ev, ok := <-scr.Events():
			if !ok {
				t.Fatal("events closed")
			}
			te, ok := ev.(TickEvent)
			if !ok {
				t.Fatalf("got %T", ev)
			}
			if te.Time.IsZero() {
				t.Fatal("zero tick time")
			}
			ticks++
		case <-deadline:
			t.Fatal("timed out waiting for ticks")
		}
	}
	if err := scr.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case _, ok := <-scr.Events():
		if ok {
			t.Fatal("event after Close")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Events was not closed")
	}
}
