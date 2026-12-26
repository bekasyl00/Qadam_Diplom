package ai

import (
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"vibe-moggers/backend/internal/httpapi"
)

type interviewFact struct {
	ID string `json:"id"`
	Value string `json:"value"`
	Version int `json:"version"`
	Unknown bool `json:"unknown"`
}

type guidance struct {
	Next string `json:"next"`
	Hypotheses []interviewFact `json:"hypotheses"`
}

func guide(facts map[string]interviewFact) guidance {
	out := guidance{Hypotheses: []interviewFact{}}
	order := []string{"process", "people", "problem", "frequency", "impact", "date"}
	if strings.Contains(strings.ToLower(facts["process"].Value), "вручную") {
		order[1], order[2] = order[2], order[1]
	}
	for _, id := range order {
		f := facts[id]
		if !f.Unknown && strings.TrimSpace(f.Value) == "" {
			out.Next = id
			break
		}
	}
	for _, id := range []string{"problem", "impact", "process", "people", "frequency"} {
		f := facts[id]
		if !f.Unknown && strings.TrimSpace(f.Value) != "" {
			out.Hypotheses = append(out.Hypotheses, f)
			if len(out.Hypotheses) == 3 {
				break
			}
		}
	}
	return out
}

func interviewGuide(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := httpapi.Actor(r, "business"); err != nil {
			httpapi.Fail(w, logger, err)
			return
		}
		var facts map[string]interviewFact
		if err := httpapi.Decode(w, r, &facts); err != nil {
			httpapi.Fail(w, logger, err)
			return
		}
		for key, f := range facts {
			if key != f.ID || f.Version < 0 || utf8.RuneCountInString(f.Value) > 1500 ||
				!strings.Contains("|process|people|problem|frequency|impact|date|", "|"+key+"|") || strings.Contains(key, "|") {
				httpapi.Fail(w, logger, httpapi.Invalid(map[string]string{"answers": "Invalid fact"}))
				return
			}
		}
		httpapi.Data(w, 200, guide(facts))
	}
}
