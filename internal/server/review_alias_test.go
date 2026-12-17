package server

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/gnxos/fittingroom/internal/datadir"
)

func TestReviewListsAPageOnce(t *testing.T) {
	s := reviewServer(t)
	dir := datadir.Path(s.Project)
	flow := `{"screens":[{"name":"Design report","path":"/report"}]}`
	if err := os.WriteFile(filepath.Join(dir, "flow.json"), []byte(flow), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"report-desktop-light.png", "flow-01-design-report-desktop-light.png"} {
		if err := os.WriteFile(filepath.Join(dir, "screens", f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var r reviewReply
	if err := json.Unmarshal(get(t, s, "/api/review").Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	for _, u := range r.Units {
		if u.Key == "report" {
			t.Fatalf("listed twice: %+v", r.Units)
		}
	}
}
