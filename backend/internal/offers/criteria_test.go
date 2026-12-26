package offers

import "testing"

func TestDistinctCriteria(t *testing.T) {
	list:=[]DeliveryCriterion{{"import","CSV","import","rows",true,50},{"export","rows","export","file",true,50}}
	if !validCriteria(list) {
		t.Fatal("expected valid list")
	}
	list[1].ID=list[0].ID
	if validCriteria(list) {
		t.Fatal("duplicate criterion")
	}
}
