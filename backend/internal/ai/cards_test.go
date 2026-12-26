package ai

import "testing"

func TestCardIDs(t *testing.T) {
	a := cardAnswer{Choices: []string{"whatsapp", "instagram"}, Text: "По телефону"}
	if !validCard("process", a) || validCard("people", a) {
		t.Fatal("channel validation")
	}
	a.Choices[1] = "whatsapp"
	if validCard("process", a) {
		t.Fatal("duplicate choice")
	}
}
