package offers

import (
	"context"
	"testing"
)

func TestFeedbackRejectsInvalidInput(t *testing.T) {
	s:=new(Store)
	for _,raw:=range []string{
		`{"Action":"review","Rating":0,"Comment":"test"}`,
		`{"Action":"review","Rating":6,"Comment":"test"}`,
		`{"Action":"review","Rating":4,"Comment":" "}`,
		`{"Action":"reply","Reply":" "}`,
	} {
		if err:=s.feedbackCommand(context.Background(),nil,"","","team",[]byte(raw)); err==nil {
			t.Fatal("accepted invalid feedback")
		}
	}
}
