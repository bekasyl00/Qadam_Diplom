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
