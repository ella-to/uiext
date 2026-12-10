package i18n

import (
	"testing"
	"testing/fstest"
	"time"

	"gioui.org/io/system"
	"gioui.org/layout"
)

var testFS = fstest.MapFS{
	"locales/fa.json": {Data: []byte(`{"name":"فارسی","dir":"rtl","digits":"۰۱۲۳۴۵۶۷۸۹","strings":{"Chats":"گفتگوها","%s %d":"%[2]d %[1]s","Jan":"ژانویه","message":"پیام","messages":"پیام"}}`)},
	"locales/es.json": {Data: []byte(`{"name":"Español","strings":{"Chats":"Chats","Today":"Hoy"}}`)},
	"locales/en.json": {Data: []byte(`{"name":"ignored","strings":{"Chats":"nope"}}`)},
}

func TestLoadAndLookup(t *testing.T) {
	c, err := Load(testFS, "locales/*.json")
	if err != nil {
		t.Fatal(err)
	}
	ls := c.Languages()
	if len(ls) != 3 || ls[0] != English || ls[1].Code != "es" || ls[2].Code != "fa" {
		t.Fatalf("languages: %v", ls)
	}
	fa := c.Lookup("fa-IR")
	if fa.Code != "fa" || !fa.RTL || fa.Name != "فارسی" {
		t.Fatalf("Lookup(fa-IR) = %+v", fa)
	}
	if c.Lookup("de").Code != "en" {
		t.Error("an unknown language falls back to English")
	}
	if got := fa.T("Chats"); got != "گفتگوها" {
		t.Errorf("T = %q", got)
	}
	if got := fa.T("Untranslated"); got != "Untranslated" {
		t.Errorf("untranslated text must stay English: %q", got)
	}
	if got := English.T("Chats"); got != "Chats" {
		t.Errorf("English translates nothing: %q", got)
	}
}

func TestReorderAndDigits(t *testing.T) {
	c := MustLoad(testFS, "locales/*.json")
	fa := c.Lookup("fa")
	d := time.Date(2026, 1, 12, 9, 0, 0, 0, time.Local)
	if got := fa.ShortDate(d); got != "۱۲ ژانویه" {
		t.Errorf("ShortDate = %q", got)
	}
	if got := fa.Plural(3, "message", "messages"); got != "۳ پیام" {
		t.Errorf("Plural = %q", got)
	}
	if got := English.Plural(1, "message", "messages"); got != "1 message" {
		t.Errorf("Plural = %q", got)
	}
}

func TestBadDigits(t *testing.T) {
	if _, err := Parse("xx", []byte(`{"digits":"123"}`)); err == nil {
		t.Error("short digits accepted")
	}
}

func TestDirection(t *testing.T) {
	if d, _ := DirectionOf("  سلام hello"); d != system.RTL {
		t.Error("Persian first: right to left")
	}
	if d, _ := DirectionOf("123 hello سلام"); d != system.LTR {
		t.Error("Latin first: left to right")
	}
	if _, ok := DirectionOf("123 !"); ok {
		t.Error("no letters: no direction")
	}
	gtx := layout.Context{Locale: system.Locale{Direction: system.RTL}}
	if !IsRTL(gtx) || IsRTL(OwnDirection(gtx, "hello")) {
		t.Error("OwnDirection did not switch to LTR")
	}
}

func TestRelative(t *testing.T) {
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.Local)
	l := English
	for _, c := range []struct {
		t    time.Time
		want string
	}{
		{now.Add(-20 * time.Second), "just now"},
		{now.Add(-5 * time.Minute), "5 min ago"},
		{now.Add(-3 * time.Hour), "3 h ago"},
		{now.Add(-50 * time.Hour), "Sun"},
		{now.AddDate(0, -1, 0), "Feb 10"},
		{now.AddDate(-1, 0, 0), "Mar 10, 2025"},
	} {
		if got := l.Ago(c.t, now); got != c.want {
			t.Errorf("Ago(%v) = %q, want %q", c.t, got, c.want)
		}
	}
	if got := l.DayLabel(now.AddDate(0, 0, -1), now); got != "Yesterday" {
		t.Errorf("DayLabel = %q", got)
	}
	if got := l.Duration(65 * time.Second); got != "1:05" {
		t.Errorf("Duration = %q", got)
	}
}
