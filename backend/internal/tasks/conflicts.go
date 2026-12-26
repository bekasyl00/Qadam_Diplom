package tasks

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"vibe-moggers/backend/internal/rating"
)

type Conflict struct {
	Keys []string `json:"keys"`
	Fragments []string `json:"fragments"`
	Question string `json:"question"`
}

var calendarDay = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}`)
var bound = regexp.MustCompile(`(не менее|не более)\s+([0-9]+)\s*(%|минут|час|шт)`)

func conflicts(fields map[string]rating.Field) []Conflict {
	var result []Conflict
	value := func(k string) string {
		if p := fields[k].Value; p != nil {
			return *p
		}
		return ""
	}
	add := func(a, b, question string) {
		result = append(result, Conflict{[]string{a, b}, []string{value(a), value(b)}, question})
	}
	c := strings.ToLower(value("constraints"))
	due, e1 := time.Parse(time.DateOnly, calendarDay.FindString(value("deadline")))
	start, e2 := time.Parse(time.DateOnly, calendarDay.FindString(c))
	if e1 == nil && e2 == nil && start.After(due) && (strings.Contains(c, "старт") || strings.Contains(c, "начало") || strings.Contains(c, "не ранее")) {
		add("deadline", "constraints", "Старт позже срока сдачи. Какую дату изменить?")
	}
	if strings.Contains(strings.ToLower(value("successMetric")), "минут") && strings.Contains(value("successTarget"), "%") {
		add("successMetric", "successTarget", "Время или процент? Согласуйте единицы измерения.")
	}
	if value("successTarget") != "" && strings.TrimSpace(value("successMetric")) == "" {
		add("successMetric", "successTarget", "Цель без показателя. Что измеряем?")
	}
	a, b := bound.FindStringSubmatch(c), bound.FindStringSubmatch(strings.ToLower(value("successTarget")))
	if a != nil && b != nil && a[3] == b[3] && a[1] != b[1] {
		if a[1] == "не более" {
			a, b = b, a
		}
		minimum, x := strconv.Atoi(a[2])
		maximum, y := strconv.Atoi(b[2])
		if x == nil && y == nil && minimum > maximum {
			add("constraints", "successTarget", "Минимум выше максимума. Какую границу изменить?")
		}
	}
	return result
}
