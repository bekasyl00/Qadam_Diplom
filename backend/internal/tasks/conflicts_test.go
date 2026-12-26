package tasks

import (
	"testing"
	"vibe-moggers/backend/internal/rating"
)

func TestExactRevision(t *testing.T) {
	v := "до пятницы"
	f := rating.Field{Value: &v, Source: &rating.Source{ID: "date", Quote: v, Version: 2}}
	if !validSource(f, map[string]Answer{"date": {Version: 2, Text: v}}) ||
		validSource(f, map[string]Answer{"date": {Version: 3, Text: v}}) ||
		validSource(f, map[string]Answer{"date": {Version: 2, Text: "до  пятницы"}}) {
		t.Fatal("invalid provenance")
	}
}

func TestCannotDropPriorSourceVersion(t *testing.T) {
	task := Task{Revision: 4, WorkingFields: rating.EmptyFields(),
		Answers: []Answer{{ID: "date", Text: "до пятницы", Version: 3}}}
	task.WorkingFields["deadline"] = rating.Field{Value: str("до пятницы"),
		Source: &rating.Source{ID: "date", Quote: "до пятницы", Version: 3}}
	changed := []Answer{{ID: "date", Text: "не до пятницы"}}
	err := task.edit(EditInput{Answers: &changed, Fields: map[string]rating.Field{
		"deadline": {Value: str("до пятницы"), Source: &rating.Source{ID: "date", Quote: "до пятницы"}},
	}})
	if err == nil {
		t.Fatal("accepted a stale quote without its existing version")
	}
}
