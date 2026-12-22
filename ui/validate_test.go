package ui

import (
	"math"
	"testing"
)

func TestValidators(t *testing.T) {
	if err := Required()("  "); err == nil {
		t.Fatal("required")
	}
	if err := Required()("ok"); err != nil {
		t.Fatal(err)
	}
	if err := Int(1, 3)("2"); err != nil {
		t.Fatal(err)
	}
	if err := Int(1, 3)("4"); err == nil {
		t.Fatal("int max")
	}
	if err := Int(1, 3)("x"); err == nil {
		t.Fatal("int parse")
	}
	if err := Float(0, 1)("0.5"); err != nil {
		t.Fatal(err)
	}
	if err := Float(0, 1)("2"); err == nil {
		t.Fatal("float max")
	}
	if err := Float(math.Inf(-1), math.Inf(1))("9"); err != nil {
		t.Fatal(err)
	}
	if err := Regexp(`^[a-z]+$`)("abc"); err != nil {
		t.Fatal(err)
	}
	if err := Regexp(`^[a-z]+$`)("A"); err == nil {
		t.Fatal("regexp")
	}
	if err := Regexp(`(`)("x"); err == nil {
		t.Fatal("bad pattern")
	}
	if err := OneOf("red", "blue")("red"); err != nil {
		t.Fatal(err)
	}
	if err := OneOf("red", "blue")("green"); err == nil {
		t.Fatal("oneof")
	}
	if err := All(Required(), Int(0, 9))("3"); err != nil {
		t.Fatal(err)
	}
	if err := All(Required(), Int(0, 9))(""); err == nil {
		t.Fatal("all")
	}
	if err := Any(Int(0, 1), OneOf("x"))("x"); err != nil {
		t.Fatal(err)
	}
	if err := Any(Int(0, 1), OneOf("x"))("z"); err == nil {
		t.Fatal("any")
	}
}
