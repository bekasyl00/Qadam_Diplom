package offers

import (
	"errors"
	"math"
	"strings"
)

var qualityWeights = map[string]int{
	"requirements": 35, "works": 25, "implementation": 15,
	"time": 10, "docs": 5, "feedback": 10,
}

func qualityResult(marks map[string]float64, notes map[string]string) (int, error) {
	var total float64
	for key, weight := range qualityWeights {
		value, ok := marks[key]
		if !ok || (value != 0 && value != .5 && value != 1) || strings.TrimSpace(notes[key]) == "" {
			return 0, errors.New("missing justification or invalid fraction")
		}
		total += float64(weight) * value
	}
	return int(math.Round(total)), nil
}
