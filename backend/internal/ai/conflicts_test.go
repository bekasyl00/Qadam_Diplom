package ai

import "testing"

func TestVerifiedWarnings(t *testing.T) {
	pairs := []pair{{[2]string{"constraints", "need"}, [2]string{"без сети", "сразу"}}}
	f := finding{0, "Нет сети.", "Можно позже?"}
	got := verifiedWarnings(pairs, []finding{f, f, {4, "bad", "bad"}})
	if len(got) != 1 || got[0].Fragments != pairs[0].Fragments {
		t.Fatal(got)
	}
}
