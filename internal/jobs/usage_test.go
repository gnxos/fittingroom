package jobs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBoardJobsAreCountedFromTheirLogs(t *testing.T) {
	p := t.TempDir()
	os.MkdirAll(dir(p), 0o755)
	write := func(name, body string) { os.WriteFile(filepath.Join(dir(p), name), []byte(body), 0o644) }
	write("1.json", `{"title":"Capture the app","status":"done","started":1797000000}`)
	write("1.log", "{\"type\":\"assistant\"}\n{\"type\":\"result\",\"total_cost_usd\":0.5,\"num_turns\":4,\"duration_ms\":2000,\"usage\":{\"input_tokens\":1,\"output_tokens\":2,\"cache_read_input_tokens\":3,\"cache_creation_input_tokens\":4}}\n")
	write("2.json", `{"title":"Stopped","status":"cancelled"}`)
	write("2.log", "{\"type\":\"assistant\"}\n")
	u := Usage(p)
	if len(u) != 1 || u[0].Kind != "Capture the app" || u[0].Cost != 0.5 || u[0].Turns != 4 || u[0].CacheRead != 3 || u[0].Out != 2 || !u[0].Ok {
		t.Fatalf("%+v", u)
	}
}
