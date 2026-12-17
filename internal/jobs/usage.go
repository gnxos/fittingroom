package jobs

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gnxos/aside/queue"
)

// Usage is what the board's own jobs used, read from the last "result" line of each job's log. A job that was
// stopped before Claude reported has no figures and is left out.
func Usage(project string) []queue.UsageRun {
	var out []queue.UsageRun
	files, _ := filepath.Glob(filepath.Join(dir(project), "*.json"))
	for _, f := range files {
		var j Job
		b, err := os.ReadFile(f)
		if err != nil || json.Unmarshal(b, &j) != nil {
			continue
		}
		// shortcut: every log is read each time; keep the figures in the job file if this gets slow
		log, _ := os.ReadFile(strings.TrimSuffix(f, ".json") + ".log")
		i := bytes.LastIndex(log, []byte(`"type":"result"`))
		if i < 0 {
			continue
		}
		line := log[bytes.LastIndexByte(log[:i], '\n')+1:]
		line, _, _ = bytes.Cut(line, []byte("\n"))
		var r struct {
			Cost  float64 `json:"total_cost_usd"`
			Ms    int64   `json:"duration_ms"`
			Turns int     `json:"num_turns"`
			Usage struct {
				In         int `json:"input_tokens"`
				Out        int `json:"output_tokens"`
				CacheRead  int `json:"cache_read_input_tokens"`
				CacheWrite int `json:"cache_creation_input_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(line, &r) != nil {
			continue
		}
		u := queue.UsageRun{At: time.Unix(j.Started, 0).UTC().Format(time.RFC3339), Kind: j.Title, Ok: j.Status == "done"}
		u.Cost, u.Ms, u.Turns = r.Cost, r.Ms, r.Turns
		u.In, u.Out, u.CacheRead, u.CacheWrite = r.Usage.In, r.Usage.Out, r.Usage.CacheRead, r.Usage.CacheWrite
		out = append(out, u)
	}
	return out
}
