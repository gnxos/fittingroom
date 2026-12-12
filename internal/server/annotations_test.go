package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func tinyPNG(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.RGBA{255, 0, 0, 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b.Bytes())
}

func TestDrawingIsStoredAsAPictureAndAPointForClaude(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	body := `{"file":"flow-01-day-view-desktop-light.png","note":"Make this button the main thing","png":"` + tinyPNG(t) + `"}`
	if rec := post(t, s, "/api/annotations", body, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("a drawing needs the token, got %d", rec.Code)
	}
	rec := post(t, s, "/api/annotations", body, testToken)
	if rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	var out struct{ ID string }
	json.Unmarshal(rec.Body.Bytes(), &out)
	b, err := os.ReadFile(filepath.Join(s.Project, ".fitting-room", "annotations", out.ID+".png"))
	if err != nil || !bytes.HasPrefix(b, pngSignature) {
		t.Fatalf("the picture must be saved where Claude reads it: %v", err)
	}
	if got := get(t, s, "/annotations/"+out.ID+".png"); got.Code != 200 || got.Header().Get("Content-Type") != "image/png" {
		t.Errorf("the picture must be served back: %d", got.Code)
	}
	claimsBody := get(t, s, "/api/claims").Body.String()
	for _, want := range []string{"Drawing: Make this button the main thing", "drawing: " + out.ID + " on flow-01-day-view-desktop-light.png"} {
		if !strings.Contains(claimsBody, want) {
			t.Errorf("missing %q in %s", want, claimsBody)
		}
	}
}

func TestBadDrawingsAreRefused(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	good := tinyPNG(t)
	for name, body := range map[string]string{
		"not a screenshot": `{"file":"../../etc/passwd","note":"x","png":"` + good + `"}`,
		"not a picture":    `{"file":"home-desktop-light.png","note":"x","png":"` + base64.StdEncoding.EncodeToString([]byte("<script>alert(1)</script>")) + `"}`,
		"not base64":       `{"file":"home-desktop-light.png","note":"x","png":"!!!"}`,
	} {
		if rec := post(t, s, "/api/annotations", body, testToken); rec.Code != http.StatusBadRequest {
			t.Errorf("%s must be refused, got %d", name, rec.Code)
		}
	}
	if rec := post(t, s, "/api/annotations", `{"file":"home-desktop-light.png","note":"`+strings.Repeat("a", 3000)+`","png":"`+good+`"}`, testToken); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("a long note must be refused, got %d", rec.Code)
	}
	for _, bad := range []string{"/annotations/..%2Fclaims.json", "/annotations/abc.png", "/annotations/0123456789abcdef.png"} {
		if rec := get(t, s, bad); rec.Code == 200 {
			t.Errorf("%s must not be served", bad)
		}
	}
}

func TestAttachedDrawingIsKeptForAsideWithoutAddingAPoint(t *testing.T) {
	s := &Server{Project: t.TempDir(), Version: "test", port: 8787, token: testToken}
	rec := post(t, s, "/api/annotations", `{"file":"home-desktop-light.png","attach":true,"png":"`+tinyPNG(t)+`"}`, testToken)
	var out struct{ ID, Path string }
	json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != 200 || out.Path != filepath.Join(".fitting-room", "annotations", out.ID+".png") {
		t.Fatalf("attach: %d %s", rec.Code, rec.Body)
	}
	if b, err := os.ReadFile(filepath.Join(s.Project, out.Path)); err != nil || !bytes.HasPrefix(b, pngSignature) {
		t.Fatalf("picture not at the path Aside is told: %v", err)
	}
	if cs, _ := s.claimStore(); len(cs.List()) != 0 {
		t.Errorf("attaching must not add a point to the reading: %+v", cs.List())
	}
}
