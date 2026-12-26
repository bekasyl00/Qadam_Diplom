package ai

import "testing"

func TestManualProcessGuide(t *testing.T) {
	f := map[string]interviewFact{"process": {ID: "process", Value: "Всё вручную", Version: 2}}
	g := guide(f)
	if g.Next != "problem" || len(g.Hypotheses) != 1 || g.Hypotheses[0] != f["process"] {
		t.Fatal(g)
	}
	f["problem"] = interviewFact{Unknown: true}
	if guide(f).Next != "people" {
		t.Fatal("unknown repeated")
	}
}
