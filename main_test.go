package main

import "testing"

func TestRunRequiresInput(t *testing.T) {
	if code := run([]string{}); code != 2 {
		t.Fatalf("want usage exit 2 got %d", code)
	}
}
func TestRunSample(t *testing.T) {
	if code := run([]string{"--sample"}); code != 0 {
		t.Fatalf("sample exit %d", code)
	}
}
