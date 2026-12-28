package ai

import (
	"strings"
	"testing"
)

func TestSolutionShape(t *testing.T) {
	const card = `{"name":"A","result":"R","format":"F","data":"D","limit":"L","risk":"X","test":"T"}`
	const other = `{"name":"B","result":"R","format":"F","data":"D","limit":"L","risk":"X","test":"T"}`
	if _, err := decodeOptions(`{"options":[` + card + "," + other + "]}"); err != nil {
		t.Fatal(err)
	}
	padded := strings.Replace(card, `"A"`, `" A "`, 1)
	if _, err := decodeOptions(`{"options":[` + card + "," + padded + "]}"); err == nil {
		t.Fatal("duplicate name with whitespace")
	}
	for _, bad := range []string{"{}", `{"options":[{},{}]}`, `{"options":[` + card + "," + card + "]}"} {
		if _, err := decodeOptions(bad); err == nil {
			t.Fatal(bad)
		}
	}
}
