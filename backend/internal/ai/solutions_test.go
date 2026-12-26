package ai

import "testing"

func TestSolutionShape(t *testing.T) {
	const card = `{"name":"A","result":"R","format":"F","data":"D","limit":"L","risk":"X","test":"T"}`
	const other = `{"name":"B","result":"R","format":"F","data":"D","limit":"L","risk":"X","test":"T"}`
	if _, err := decodeOptions(`{"options":[` + card + "," + other + "]}"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"{}", `{"options":[{},{}]}`, `{"options":[` + card + "," + card + "]}"} {
		if _, err := decodeOptions(bad); err == nil {
			t.Fatal(bad)
		}
	}
}
