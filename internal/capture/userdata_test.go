package capture

import (
	"strings"
	"testing"
)

func kinds(hs []Hit) string {
	var k []string
	for _, h := range hs {
		k = append(k, h.Kind)
	}
	return strings.Join(k, ",")
}

func TestScanTextFindsPersonalData(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"real email", "Contact jane.doe@gmail.com for help", "email address"},
		{"company email", "billing@acme-corp.io", "email address"},
		{"international phone", "Call +44 20 7946 0958 today", "phone number"},
		{"us phone", "Phone: (415) 867-5309", "phone number"},
		{"dotted phone", "415.867.5309", "phone number"},
		{"dates and times are not phones", "Exported 2026-12-15 12:10, confirmed 2026-12-14 and 2026-12-13", ""},
		{"card that fails the check digit", "Card 4929 1234 5678 9014 expires", ""},
		{"valid card", "Card 4532 0151 1283 0366", "payment card number"},
		{"ssn", "SSN 123-45-6789", "social security number"},
		{"iban", "Pay to GB82 WEST 1234 5698 7654 32", "bank account (IBAN)"},
	}
	for _, c := range cases {
		if got := kinds(ScanText(c.text)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestScanTextIgnoresSampleAndHarmlessData(t *testing.T) {
	for _, text := range []string{
		"test@example.com", "admin@example.org", "me@mail.example.net", "dev@app.test", "a@b.invalid", "x@localhost.localhost",
		"Total $1,234.56 on 2026-12-12", "Order #1234567890", "Version 1.2.3.4", "Posted 2026/12/12 at 10:30",
		"Call 555-0142 or 415-555-0199", "4242 4242 4242 4242", "4111111111111111", "Page 12 of 340",
		"1797053190", "192.168.100.200", "Dec 11 - Dec 17, 2026", "",
	} {
		if hs := ScanText(text); len(hs) != 0 {
			t.Errorf("%q flagged as %s", text, kinds(hs))
		}
	}
}

func TestScanTextMasksAndCounts(t *testing.T) {
	hs := ScanText("jane.doe@gmail.com and john.smith@yahoo.com, phone +44 20 7946 0958")
	if len(hs) != 2 {
		t.Fatalf("got %+v", hs)
	}
	for _, h := range hs {
		switch h.Kind {
		case "email address":
			if h.Count != 2 || h.Sample != "j***@gmail.com" {
				t.Errorf("email hit = %+v", h)
			}
		case "phone number":
			if h.Sample != "***58" {
				t.Errorf("phone hit = %+v", h)
			}
		}
		if strings.Contains(h.Sample, "jane") || strings.Contains(h.Sample, "7946") {
			t.Errorf("sample leaks the value: %q", h.Sample)
		}
	}
}

func TestLuhnAndIban(t *testing.T) {
	if !luhn("4532015112830366") || luhn("4532015112830367") {
		t.Error("luhn is wrong")
	}
	if !ibanValid("GB82 WEST 1234 5698 7654 32") || ibanValid("GB82 WEST 1234 5698 7654 33") {
		t.Error("iban check is wrong")
	}
}

func TestUserDataErrorTellsTheUserWhatToDo(t *testing.T) {
	msg := (&UserDataError{Pages: []PageHits{{Page: "/admin", Hits: []Hit{{Kind: "email address", Count: 2, Sample: "j***@gmail.com"}}}}}).Error()
	for _, want := range []string{"1 page(s)", "/admin", "2 email addresses", "j***@gmail.com", "remove it", "--allow-user-data", "no screenshots were taken"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q:\n%s", want, msg)
		}
	}
}

func TestASavedCaptureNameIsNotAPhoneNumber(t *testing.T) {
	if h := ScanText("(2026-12-15, commit 20261216-162410-eb20783)"); len(h) != 0 {
		t.Errorf("a date and time is not personal data: %+v", h)
	}
	// this stamp's digits pass the card check digit
	if h := ScanText("commit 20261216-200521-5ed30e4"); len(h) != 0 {
		t.Errorf("a date stamp is not a card number: %+v", h)
	}
	if h := ScanText("call 98765432-109876"); len(h) == 0 {
		t.Error("other long numbers are still caught")
	}
}
