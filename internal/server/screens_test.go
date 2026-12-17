package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gnxos/fittingroom/internal/datadir"
)

func projectWithCapture(t *testing.T) *Server {
	t.Helper()
	proj := t.TempDir()
	shots := filepath.Join(proj, ".fitting-room", "screens")
	if err := os.MkdirAll(shots, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"home-desktop-light.png", "home-mobile-dark-2.png", "admin-html-desktop-dark.png", "notes.txt", "stray.png"} {
		if err := os.WriteFile(filepath.Join(shots, n), []byte("png"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	audit := `{"home-desktop":{"title":"Home","fam":{"Inter":9,"Georgia":2},"emoji":3,"overflowX":0,"h1":2,
	  "icons":[],"meta":{"description":"x"},"imgs":[{"broken":true},{"broken":false}],"noFocus":4},
	  "errors-desktop-light":["boom","bang"],"errors-mobile-dark":[]}`
	if err := os.WriteFile(filepath.Join(proj, ".fitting-room", "audit.json"), []byte(audit), 0o644); err != nil {
		t.Fatal(err)
	}
	return &Server{Project: proj, Version: "test", port: 8787}
}

func TestScreensListsOnlyCaptureFiles(t *testing.T) {
	rec := get(t, projectWithCapture(t), "/api/screens")
	var got struct {
		Screens []Screen       `json:"screens"`
		Facts   []Facts        `json:"facts"`
		Errors  map[string]int `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Screens) != 3 {
		t.Fatalf("got %d screens, want 3 (notes.txt and stray.png are not captures): %+v", len(got.Screens), got.Screens)
	}
	for _, s := range got.Screens {
		if s.File == "home-mobile-dark-2.png" && (s.Page != "home" || s.Device != "mobile" || s.Theme != "dark" || s.Part != 2) {
			t.Errorf("bad parse: %+v", s)
		}
		if s.File == "admin-html-desktop-dark.png" && s.Page != "admin-html" {
			t.Errorf("page with a dash parsed wrong: %+v", s)
		}
	}
	if len(got.Facts) != 1 {
		t.Fatalf("got %d facts, want 1", len(got.Facts))
	}
	f := got.Facts[0]
	if f.Page != "home" || f.Device != "desktop" || f.Title != "Home" || f.Emoji != 3 || f.H1 != 2 || f.BrokenImages != 1 || f.NoFocus != 4 || f.Favicon || !f.Description || f.ShareImage {
		t.Errorf("unexpected facts: %+v", f)
	}
	if len(f.Fonts) != 2 || f.Fonts[0] != "Georgia" {
		t.Errorf("fonts = %v, want sorted [Georgia Inter]", f.Fonts)
	}
	if got.Errors["desktop-light"] != 2 || got.Errors["mobile-dark"] != 0 {
		t.Errorf("errors = %v", got.Errors)
	}
}

func TestScreensEmptyBeforeAnyCapture(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787}
	rec := get(t, s, "/api/screens")
	if rec.Code != http.StatusOK || rec.Body.String() == "" {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
	var got struct{ Screens []Screen }
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got.Screens == nil || len(got.Screens) != 0 {
		t.Errorf("screens = %v, want an empty list", got.Screens)
	}
}

func TestScreenFileServesOnlyCaptureNames(t *testing.T) {
	s := projectWithCapture(t)
	if rec := get(t, s, "/screens/home-desktop-light.png"); rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
		t.Errorf("capture file: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	for _, bad := range []string{"/screens/stray.png", "/screens/notes.txt", "/screens/..%2Faudit.json", "/screens/%2e%2e%2f%2e%2e%2fetc%2fpasswd"} {
		if rec := get(t, s, bad); rec.Code == http.StatusOK {
			t.Errorf("%s must not be served", bad)
		}
	}
}

func TestScreensReportsWhichClickThroughScreensWereSkipped(t *testing.T) {
	s := projectWithCapture(t)
	flows := `{"screens":[{"name":"Week view","device":"desktop","ok":true},{"name":"Tasks panel","device":"mobile","ok":false,"reason":"exists but is not visible at this screen size"}]}`
	if err := os.WriteFile(filepath.Join(s.Project, ".fitting-room", "flows.json"), []byte(flows), 0o644); err != nil {
		t.Fatal(err)
	}
	var got struct{ Flow []FlowResult }
	if err := json.Unmarshal(get(t, s, "/api/screens").Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Flow) != 2 || got.Flow[1].OK || got.Flow[1].Name != "Tasks panel" || !strings.Contains(got.Flow[1].Reason, "not visible") {
		t.Errorf("flow = %+v", got.Flow)
	}
	none := get(t, &Server{Project: t.TempDir(), Version: "t", port: 8787}, "/api/screens")
	var empty struct{ Flow []FlowResult }
	_ = json.Unmarshal(none.Body.Bytes(), &empty)
	if empty.Flow == nil || len(empty.Flow) != 0 {
		t.Errorf("with no capture, flow must be an empty list, got %v", empty.Flow)
	}
}

func TestNextEndpointReportsTheStage(t *testing.T) {
	s := projectWithCapture(t)
	var r struct {
		Stage      string `json:"stage"`
		ClaudeNext bool   `json:"claudeNext"`
		Screens    int    `json:"screens"`
	}
	if err := json.Unmarshal(get(t, s, "/api/next").Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Stage != "read" || !r.ClaudeNext || r.Screens == 0 {
		t.Errorf("a captured project with no reading should be at read: %+v", r)
	}
}

func TestScreenMapSaysHowToReachEachScreen(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787}
	dir, _ := datadir.Ensure(s.Project)
	os.WriteFile(filepath.Join(dir, "flow.json"), []byte(`{"screens":[{"name":"Week","path":"/#week"},{"name":"Create menu","path":"/","actions":["click:#createBtn","wait:300"],"devices":["desktop"]},{"name":"Settings","path":"/","actions":["click:text=Settings"]},{"name":"Redesign","path":"/#review","trail":"Design > Screens > Redesign"}]}`), 0o644)
	os.WriteFile(filepath.Join(dir, "flows.json"), []byte(`{"screens":[{"name":"Settings","device":"mobile","ok":false,"reason":"not visible"}]}`), 0o644)
	b, _ := json.Marshal(s.screenMap())
	body := strings.ReplaceAll(string(b), `\u003e`, ">")
	for _, want := range []string{"Open the week page", "Open the home page", "then click \u201cSettings\u201d", "Open: Design \u203a Screens \u203a Redesign", `"skipped":"not visible"`} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "click a control") {
		t.Error("an unnamed click should be left out")
	}
	if strings.Contains(body, "wait") {
		t.Error("a pause is not a step the person takes")
	}
}
