package access

import (
	"net/http/httptest"
	"net/http"
	"strings"
	"testing"
)

func TestMissingSessionOrCSRF(t *testing.T) {
	r:=httptest.NewRequest("POST","/api/auth/logout-all",nil)
	r.Header.Set("X-Demo-Actor","business:10000000-0000-4000-8000-000000000001")
	if _,_,err:=Current(r,nil); err!=ErrDenied {
		t.Fatal("accepted client header")
	}
	r.AddCookie(&http.Cookie{Name:cookie,Value:strings.Repeat("x",43)})
	if _,_,err:=Current(r,nil); err!=ErrDenied {
		t.Fatal("accepted missing csrf")
	}
}
