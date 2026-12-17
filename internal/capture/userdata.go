package capture

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Hit is one kind of personal data found on a page. Sample is masked and never the full value.
type Hit struct {
	Kind   string
	Count  int
	Sample string
}

var (
	emailRe   = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(?:\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,}`)
	isoDateRe = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)
	// stampRe is a date and time written as digits ("20261216-162410"), as in the names of saved captures.
	stampRe = regexp.MustCompile(`\b20\d\d(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])-([01]\d|2[0-3])[0-5]\d[0-5]\d\b`)
	phoneRe = regexp.MustCompile(`\+?\d[\d\s().\-]{7,}\d`)
	cardRe  = regexp.MustCompile(`\b(?:\d[ \-]?){12,18}\d\b`)
	ssnRe   = regexp.MustCompile(`\b(\d{3})-(\d{2})-(\d{4})\b`)
	ibanRe  = regexp.MustCompile(`\b[A-Z]{2}\d{2}(?:[ ]?[A-Z0-9]){11,30}\b`)
	dateRe  = regexp.MustCompile(`^\d{4}[-/.]\d{1,2}[-/.]\d{1,2}$`)
	ipRe    = regexp.MustCompile(`^\d{1,3}(?:\.\d{1,3}){3}$`)
)

// Addresses that are reserved for examples and tests are treated as sample data.
var sampleDomains = []string{"example.com", "example.org", "example.net", ".test", ".example", ".invalid", ".localhost", "localhost"}

// Well-known payment test card numbers (digits only).
var testCards = map[string]bool{
	"4242424242424242": true, "4111111111111111": true, "5555555555554444": true,
	"378282246310005": true, "6011111111111117": true, "4000056655665556": true,
}

func isSampleEmail(addr string) bool {
	domain := strings.ToLower(addr[strings.LastIndex(addr, "@")+1:])
	for _, d := range sampleDomains {
		if strings.HasPrefix(d, ".") {
			if strings.HasSuffix(domain, d) {
				return true
			}
		} else if domain == d || strings.HasSuffix(domain, "."+d) {
			return true
		}
	}
	return false
}

func digitsOf(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func luhn(d string) bool {
	sum, alt := 0, false
	for i := len(d) - 1; i >= 0; i-- {
		n := int(d[i] - '0')
		if alt {
			if n *= 2; n > 9 {
				n -= 9
			}
		}
		sum += n
		alt = !alt
	}
	return len(d) > 0 && sum%10 == 0
}

func ibanValid(s string) bool {
	s = strings.ReplaceAll(strings.ToUpper(s), " ", "")
	if len(s) < 15 || len(s) > 34 {
		return false
	}
	r := s[4:] + s[:4]
	rem := 0
	for _, c := range r {
		var v int
		switch {
		case c >= '0' && c <= '9':
			v = int(c - '0')
			rem = (rem*10 + v) % 97
		case c >= 'A' && c <= 'Z':
			v = int(c-'A') + 10
			rem = (rem*100 + v) % 97
		default:
			return false
		}
	}
	return rem == 1
}

func maskEmail(s string) string {
	i := strings.Index(s, "@")
	return s[:1] + "***" + s[i:]
}

func maskTail(s string, keep int) string {
	d := digitsOf(s)
	if len(d) <= keep {
		return "***"
	}
	return "***" + d[len(d)-keep:]
}

// ScanText looks for things that look like personal data: real-looking email addresses,
// phone numbers, payment card numbers, US social security numbers and IBANs. It cannot
// recognise names or street addresses.
func ScanText(text string) []Hit {
	found := map[string]*Hit{}
	add := func(kind, sample string) {
		if h := found[kind]; h != nil {
			h.Count++
			return
		}
		found[kind] = &Hit{Kind: kind, Count: 1, Sample: sample}
	}
	// Whatever a stronger rule recognises is cut out, so it is not reported again as a phone number.
	rest := text
	cut := func(match string) { rest = strings.Replace(rest, match, " ", 1) }
	for _, e := range emailRe.FindAllString(text, -1) {
		cut(e)
		if !isSampleEmail(e) {
			add("email address", maskEmail(e))
		}
	}
	// A saved capture's date stamp can pass the card check digit, so it is removed first.
	for _, c := range cardRe.FindAllString(stampRe.ReplaceAllString(text, " "), -1) {
		d := digitsOf(c)
		if len(d) >= 13 && len(d) <= 19 && luhn(d) {
			cut(c)
			if !testCards[d] {
				add("payment card number", "****"+d[len(d)-4:])
			}
		}
	}
	for _, m := range ssnRe.FindAllStringSubmatch(text, -1) {
		if m[1] != "000" && m[1] != "666" && m[1][0] != '9' && m[2] != "00" && m[3] != "0000" {
			cut(m[0])
			add("social security number", "***-**-"+m[3])
		}
	}
	for _, c := range ibanRe.FindAllString(text, -1) {
		if ibanValid(c) {
			cut(c)
			add("bank account (IBAN)", strings.ToUpper(strings.ReplaceAll(c, " ", ""))[:4]+"***")
		}
	}
	// A date next to a time or another date ("2026-12-15 12:10") would read as one long phone number.
	for _, p := range phoneRe.FindAllString(stampRe.ReplaceAllString(isoDateRe.ReplaceAllString(rest, " "), " "), -1) {
		d := digitsOf(p)
		if len(d) < 9 || len(d) > 15 || dateRe.MatchString(strings.TrimSpace(p)) || ipRe.MatchString(strings.TrimSpace(p)) || strings.Contains(p, "  ") {
			continue
		}
		if !strings.ContainsAny(p, " -.()+") || cardRe.MatchString(p) && luhn(d) {
			continue // bare digit runs are ids and counts, not phone numbers
		}
		if strings.Contains(d, "55501") { // 555-01xx is reserved for fiction
			continue
		}
		add("phone number", maskTail(p, 2))
	}
	out := make([]Hit, 0, len(found))
	for _, h := range found {
		out = append(out, *h)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kind < out[j].Kind })
	return out
}

// PageHits are the personal-data findings for one page.
type PageHits struct {
	Page string
	Hits []Hit
}

// UserDataError is returned when capture stops because pages show personal data and the
// user has not said that is fine. Nothing was captured or changed.
type UserDataError struct{ Pages []PageHits }

func (e *UserDataError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "found what looks like personal data on %d page(s); no screenshots were taken and your earlier captures are untouched.\n", len(e.Pages))
	for _, p := range e.Pages {
		var parts []string
		for _, h := range p.Hits {
			kind := h.Kind
			if h.Count > 1 {
				kind = plural(kind)
			}
			parts = append(parts, fmt.Sprintf("%d %s (for example %s)", h.Count, kind, h.Sample))
		}
		fmt.Fprintf(&b, "  %s: %s\n", p.Page, strings.Join(parts, "; "))
	}
	b.WriteString("Either remove it (switch to sample data) and capture again, or, if it is fine to capture with this data, run again with --allow-user-data.\n")
	b.WriteString("Names and street addresses cannot be detected automatically, so look at the pages yourself too.")
	return b.String()
}

func plural(kind string) string {
	switch {
	case strings.HasSuffix(kind, "address"):
		return kind + "es"
	case strings.Contains(kind, " ("):
		i := strings.Index(kind, " (")
		return kind[:i] + "s" + kind[i:]
	}
	return kind + "s"
}
