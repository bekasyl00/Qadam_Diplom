package offers

import (
	"context"
	"testing"
)

func TestChangeRejectsMalformedCommandBeforeQuery(t *testing.T) {
	s:=new(Store)
	if err:=s.changeCommand(context.Background(),nil,"","","team",[]byte("{")); err==nil {
		t.Fatal("invalid payload accepted")
	}
}
