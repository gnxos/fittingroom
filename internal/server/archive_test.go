package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/datadir"
)

func TestADesignCanBePutAwayAndBroughtBack(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	if _, err := datadir.Ensure(s.Project); err != nil {
		t.Fatal(err)
	}
	if rec := post(t, s, "/api/mockups/archive", `{"name":"home--hallmark","archived":true}`, "nope"); rec.Code != http.StatusForbidden {
		t.Fatalf("needs the token, got %d", rec.Code)
	}
	if rec := post(t, s, "/api/mockups/archive", `{"name":"../x","archived":true}`, testToken); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad name, got %d", rec.Code)
	}
	post(t, s, "/api/mockups/archive", `{"name":"home--hallmark","archived":true}`, testToken)
	if b := get(t, s, "/api/mockups").Body.String(); !strings.Contains(b, `"archived":["home--hallmark"]`) {
		t.Fatal(b)
	}
	post(t, s, "/api/mockups/archive", `{"name":"home--hallmark","archived":false}`, testToken)
	if b := get(t, s, "/api/mockups").Body.String(); !strings.Contains(b, `"archived":[]`) {
		t.Fatal(b)
	}
}
