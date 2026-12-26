package offers

import "testing"

func TestDeliveryQuality(t *testing.T) {
	marks, notes := map[string]float64{}, map[string]string{}
	for k := range qualityWeights {
		marks[k], notes[k] = 1, "verified"
	}
	marks["time"] = .5
	if n, err := qualityResult(marks, notes); err != nil || n != 95 {
		t.Fatalf("got %d, %v", n, err)
	}
	marks["docs"], marks["implementation"] = .5, .5
	if n, err := qualityResult(marks, notes); err != nil || n != 85 {
		t.Fatalf("round only once: %d, %v", n, err)
	}
	marks["time"] = .75
	if _, err := qualityResult(marks, notes); err == nil {
		t.Fatal("unexpected fraction")
	}
}
