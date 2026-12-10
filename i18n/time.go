package i18n

import (
	"fmt"
	"time"
)

// The English names dates are built from; catalogues translate them.
var (
	weekdays = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	months   = [...]string{"January", "February", "March", "April", "May", "June", "July", "August",
		"September", "October", "November", "December"}
)

// DateKeys are the strings the date helpers translate, for catalogue
// completeness tests.
func DateKeys() []string {
	keys := []string{"Today", "Yesterday", "just now", "%d min ago", "%d h ago", "%s %d", "%s, %s %d", "%s %d, %d"}
	for _, w := range weekdays {
		keys = append(keys, w, w[:3])
	}
	for _, m := range months {
		keys = append(keys, m, m[:3])
	}
	return keys
}

// Weekday is t's weekday ("Monday").
func (l *Language) Weekday(t time.Time) string { return l.T(weekdays[t.Weekday()]) }

// ShortWeekday is t's weekday, short ("Mon").
func (l *Language) ShortWeekday(t time.Time) string { return l.T(weekdays[t.Weekday()][:3]) }

// Month is t's month ("January").
func (l *Language) Month(t time.Time) string { return l.T(months[t.Month()-1]) }

// ShortMonth is t's month, short ("Jan").
func (l *Language) ShortMonth(t time.Time) string { return l.T(months[t.Month()-1][:3]) }

// ShortDate is a day of the year ("Jan 2").
func (l *Language) ShortDate(t time.Time) string {
	return l.Digits(l.Tf("%s %d", l.ShortMonth(t), t.Day()))
}

// Date is a day with its year ("Jan 2, 2006").
func (l *Language) Date(t time.Time) string {
	return l.Digits(l.Tf("%s %d, %d", l.ShortMonth(t), t.Day(), t.Year()))
}

// Clock is t's time of day, 24-hour ("15:04").
func (l *Language) Clock(t time.Time) string { return l.Digits(t.Format("15:04")) }

// Duration is d as a timer shows it ("1:05", "1:02:03").
func (l *Language) Duration(d time.Duration) string {
	s := int((d + time.Second/2) / time.Second)
	if s >= 3600 {
		return l.Digits(fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60))
	}
	return l.Digits(fmt.Sprintf("%d:%02d", s/60, s%60))
}

// SameDay reports whether a and b fall on the same local day.
func SameDay(a, b time.Time) bool {
	a, b = a.Local(), b.Local()
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// DayLabel names t's day relative to now: "Today", "Yesterday", or
// "Monday, January 2".
func (l *Language) DayLabel(t, now time.Time) string {
	switch {
	case SameDay(t, now):
		return l.T("Today")
	case SameDay(t, now.AddDate(0, 0, -1)):
		return l.T("Yesterday")
	}
	return l.Digits(l.Tf("%s, %s %d", l.Weekday(t), l.Month(t), t.Day()))
}

// Stamp is a compact time for lists: the clock today, the weekday this
// week, the date this year, the full date before.
func (l *Language) Stamp(t, now time.Time) string {
	t, now = t.Local(), now.Local()
	switch {
	case SameDay(t, now):
		return l.Clock(t)
	case now.Sub(t) < 6*24*time.Hour && t.Before(now):
		return l.ShortWeekday(t)
	case t.Year() == now.Year():
		return l.ShortDate(t)
	}
	return l.Date(t)
}

// Ago is how long before now t was: "just now", "5 min ago", "3 h ago",
// then the Stamp.
func (l *Language) Ago(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return l.T("just now")
	case d < time.Hour:
		return l.Digits(l.Tf("%d min ago", int(d.Minutes())))
	case d < 24*time.Hour:
		return l.Digits(l.Tf("%d h ago", int(d.Hours())))
	}
	return l.Stamp(t, now)
}
