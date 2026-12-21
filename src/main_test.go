package main

import "testing"

func TestCommands(t *testing.T) {
	for _, arg := range []string{"doctor", "--version", "--help"} {
		if err := run([]string{arg}); err != nil {
			t.Fatal(err)
		}
	}
	if run([]string{"nonsense"}) == nil {
		t.Fatal("accepted unknown command")
	}
}
