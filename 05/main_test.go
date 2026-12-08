package main

import "testing"

func TestExample(t *testing.T) {
	tokens := []string{"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]"}
	buttons := make([]button, 0, len(tokens))
	for _, token := range tokens {
		b, err := parseButton(token)
		if err != nil {
			t.Fatalf("parseButton(%q): %v", token, err)
		}
		buttons = append(buttons, b)
	}

	if got := reachableSum(buttons); got != 4268 {
		t.Errorf("reachableSum() = %d, want 4268", got)
	}
	if got := reachableAllSum(buttons); got != 35332647 {
		t.Errorf("reachableAllSum() = %d, want 35332647", got)
	}
}
