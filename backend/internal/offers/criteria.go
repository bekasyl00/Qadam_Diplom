package offers

import (
	"strings"
)

type DeliveryCriterion struct {
	ID string `json:"id"`
	Condition string `json:"condition"`
	Action string `json:"action"`
	Result string `json:"result"`
	Required bool `json:"required"`
	Weight int `json:"weight"`
}

func validCriteria(list []DeliveryCriterion) bool {
	seen := map[string]bool{}
	total := 0
	for _, c := range list {
		if seen[c.ID] || c.ID == "" || strings.TrimSpace(c.Condition) == "" ||
			strings.TrimSpace(c.Action) == "" || strings.TrimSpace(c.Result) == "" ||
			c.Weight < 1 || c.Weight > 100 {
			return false
		}
		seen[c.ID] = true
		total += c.Weight
	}
	return total == 100
}
