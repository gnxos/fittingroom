// Package recheck turns what the capture measured into fixes, and tests every fix again.
// A fix is a claim of kind "fix"; its Check says how to tell that it is repaired:
//
//	screen:<name>:<device>   the screen was captured (it is no longer skipped)
//	audit:<metric>:<device>  the measured count for that device is 0
package recheck

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gnxos/fittingroom/internal/claims"
	"github.com/gnxos/fittingroom/internal/datadir"
)

type page struct {
	NoFocus   int `json:"noFocus"`
	OverflowX int `json:"overflowX"`
	Imgs      []struct {
		Broken bool `json:"broken"`
	} `json:"imgs"`
	Buttons []struct{ W, H int } `json:"buttons"`
	Icons   []any                `json:"icons"`
}

// metrics are the measured faults. Small tap targets only count on a phone, where fingers are used.
var metrics = []struct{ name, device, text string }{
	{"noFocus", "", "Some controls show no focus outline when you move with the keyboard."},
	{"overflowX", "mobile", "The page scrolls sideways on a phone."},
	{"brokenImages", "", "Some images do not load."},
	{"smallTargets", "mobile", "Some buttons are smaller than 44px, hard to tap on a phone."},
	{"noFavicon", "desktop", "The page has no favicon (the small icon on the browser tab)."},
	{"errors", "", "The page logs errors in the browser console."},
}

type data struct {
	pages  map[string]page // "<page>-<device>"
	errors map[string]int  // "<device>" -> count
	flows  map[string]bool // "<name>|<device>" -> captured
	skips  []struct{ name, device, reason string }
}

func load(project string) (data, error) {
	d := data{pages: map[string]page{}, errors: map[string]int{}, flows: map[string]bool{}}
	dir := datadir.Path(project)
	raw, err := os.ReadFile(filepath.Join(dir, "audit.json"))
	if err != nil {
		return d, fmt.Errorf("no capture yet: run the capture first (%w)", err)
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		return d, err
	}
	for k, v := range all {
		if strings.HasPrefix(k, "errors-") {
			var list []any
			_ = json.Unmarshal(v, &list)
			parts := strings.Split(k, "-") // errors-<device>-<theme>
			if len(parts) >= 2 {
				d.errors[parts[1]] += len(list)
			}
			continue
		}
		var p page
		if json.Unmarshal(v, &p) == nil {
			d.pages[k] = p
		}
	}
	if fr, err := os.ReadFile(filepath.Join(dir, "flows.json")); err == nil {
		var f struct {
			Screens []struct {
				Name, Device, Reason string
				OK                   bool
			} `json:"screens"`
		}
		_ = json.Unmarshal(fr, &f)
		for _, s := range f.Screens {
			d.flows[s.Name+"|"+s.Device] = s.OK
			if !s.OK {
				d.skips = append(d.skips, struct{ name, device, reason string }{s.Name, s.Device, s.Reason})
			}
		}
	}
	return d, nil
}

// count measures one metric over the pages of a device ("" means every device).
func (d data) count(metric, device string) int {
	if metric == "errors" {
		n := 0
		for dev, c := range d.errors {
			if device == "" || dev == device {
				n += c
			}
		}
		return n
	}
	n := 0
	for k, p := range d.pages {
		if device != "" && !strings.HasSuffix(k, "-"+device) {
			continue
		}
		switch metric {
		case "noFocus":
			n += p.NoFocus
		case "overflowX":
			if p.OverflowX > 0 {
				n++
			}
		case "brokenImages":
			for _, i := range p.Imgs {
				if i.Broken {
					n++
				}
			}
		case "smallTargets":
			for _, b := range p.Buttons {
				if b.W > 0 && b.H > 0 && (b.W < 44 || b.H < 44) {
					n++
				}
			}
		case "noFavicon":
			if len(p.Icons) == 0 {
				n++
			}
		}
	}
	return n
}

// Evaluate says whether a check passes now, and what it saw.
func (d data) Evaluate(check string) (pass bool, detail string, known bool) {
	parts := strings.Split(check, ":")
	switch {
	case len(parts) == 3 && parts[0] == "screen":
		ok, seen := d.flows[parts[1]+"|"+parts[2]]
		if !seen {
			return false, "that screen is not in the last capture", true
		}
		return ok, "captured: " + fmt.Sprint(ok), true
	case len(parts) == 3 && parts[0] == "audit":
		n := d.count(parts[1], parts[2])
		return n == 0, fmt.Sprintf("%d found", n), true
	}
	return false, "", false
}

// Run adds a fix for every measured fault that has none, tests every fix that has a check,
// and returns one line per fix. Fixes without a check are left for the user to mark.
func Run(project string) ([]string, error) {
	d, err := load(project)
	if err != nil {
		return nil, err
	}
	cs, err := claims.Open(project)
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, c := range cs.List() {
		have[c.Check] = true
	}
	var lines []string
	add := func(text, evidence, check string) {
		if have[check] {
			return
		}
		have[check] = true
		if _, err := cs.Add(claims.Claim{Kind: "fix", Text: text, Evidence: evidence, Check: check, Confidence: "high"}); err == nil {
			lines = append(lines, "NEW: "+text)
		}
	}
	for _, s := range d.skips {
		add(fmt.Sprintf("The screen %q could not be reached on %s.", s.name, s.device), "capture skipped it: "+s.reason, "screen:"+s.name+":"+s.device)
	}
	for _, m := range metrics {
		devs := []string{m.device}
		if m.device == "" {
			devs = []string{"desktop", "mobile"}
		}
		for _, dev := range devs {
			if n := d.count(m.name, dev); n > 0 {
				add(m.text+" ("+dev+")", fmt.Sprintf("capture measured %d on %s", n, dev), "audit:"+m.name+":"+dev)
			}
		}
	}
	list := cs.List()
	for _, c := range list {
		if c.Kind != "fix" || c.Check == "" {
			continue
		}
		pass, detail, known := d.Evaluate(c.Check)
		if !known {
			continue
		}
		st := "open"
		if pass {
			st = "fixed"
		}
		if c.Status != st {
			if _, err := cs.Update(c.ID, claims.Patch{Status: &st}); err != nil {
				return lines, err
			}
		}
		if pass {
			lines = append(lines, "FIXED: "+c.Text)
		} else {
			lines = append(lines, "STILL OPEN: "+c.Text+" ("+detail+")")
		}
	}
	return lines, nil
}
