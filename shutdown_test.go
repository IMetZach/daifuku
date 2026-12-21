package daifuku

import (
	"testing"
	"time"
)

func TestCloseClosesEvents(t *testing.T) {
	s, _, _ := openTest(t, 20, 5)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case _, ok := <-s.Events():
		if ok {
			t.Fatal("event after Close")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Events was not closed")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestEOFClosesEvents(t *testing.T) {
	s, _, pw := openTest(t, 20, 5)
	if err := pw.Close(); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-s.Events():
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("Events was not closed after EOF")
		}
	}
}
