package portfolio

import "testing"

func TestConsent(t *testing.T) {
	s := Stage{Role: "student"}
	if s.change(command{Action: "publish"}) || s.change(command{Action: "save", Work: "CSV", URL: "https://private.example"}) {
		t.Fatal("unauthorized")
	}
	if !s.change(command{Action: "save", Work: "CSV"}) {
		t.Fatal("save")
	}
	s.Role = "lead"
	if !s.change(command{Action: "approve"}) {
		t.Fatal("approval")
	}
	s.Role = "customer"
	if !s.change(command{Action: "publish"}) || !s.change(command{Action: "revoke"}) || s.Published || s.Material.Work != "CSV" {
		t.Fatal("consent")
	}
}
