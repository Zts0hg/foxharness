package main

import "testing"

func TestRejectUnexpectedArguments(t *testing.T) {
	if err := run([]string{"--tui-preview"}); err == nil {
		t.Fatal("S4.1: unexpected arguments accepted")
	}
}
