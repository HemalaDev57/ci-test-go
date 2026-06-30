package main

import "testing"

func TestAdd(t *testing.T) {
	result := 2 + 3
	if result != 5 {
		t.Errorf("expected 5, got %d", result)
	}
}

func TestSubtract(t *testing.T) {
	result := 10 - 4
	if result != 6 {
		t.Errorf("expected 6, got %d", result)
	}
}

func TestMultiply(t *testing.T) {
	result := 3 * 4
	if result != 12 {
		t.Errorf("expected 12, got %d", result)
	}
}

func TestDivide(t *testing.T) {
	result := 10 / 2
	if result != 5 {
		t.Errorf("expected 5, got %d", result)
	}
}

func TestFailingTest(t *testing.T) {
	t.Skip("skipping this test intentionally")
}
