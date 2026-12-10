// Package i18n translates an interface and lays it out in the reading
// direction of its language.
//
// Text is written in English in the code; each other language is a JSON
// catalogue whose keys are the English text:
//
//	{
//	  "name": "فارسی",          // the language, in itself
//	  "dir": "rtl",             // "rtl" for right-to-left scripts
//	  "digits": "۰۱۲۳۴۵۶۷۸۹",   // optional: native digits for Language.Digits
//	  "strings": {
//	    "Chats": "گفتگوها",
//	    "Only %s posts here": "فقط %s اینجا پست می‌گذارد",
//	    "%s %d": "%[2]d %[1]s"
//	  }
//	}
//
// Keys may hold fmt verbs (%s, %d); translations keep them and may reorder
// them with explicit indexes (%[2]d). Text without a translation shows in
// English, so a new language is just a new file.
//
// A Language also gives the layout direction: set gtx.Locale from
// Language.Locale at the start of each frame, and the layoutx package and
// uiext's components mirror for right-to-left languages.
package i18n

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"gioui.org/io/system"
)

// Language is one language of an interface. Languages are immutable once
// made: share them freely between goroutines.
type Language struct {
	Code string // "en", "fa", …
	Name string // the language's name, in itself
	RTL  bool   // written right to left
	// NativeDigits, when set, are the language's ten digits, 0 to 9, used
	// by Digits.
	NativeDigits []rune

	strings map[string]string
}

// English is the source language: it translates nothing.
var English = &Language{Code: "en", Name: "English"}

// New makes a language from a table of translations (English text to
// translated text).
func New(code, name string, rtl bool, strings map[string]string) *Language {
	return &Language{Code: code, Name: name, RTL: rtl, strings: strings}
}

// file is a catalogue file's layout.
type file struct {
	Name    string            `json:"name"`
	Dir     string            `json:"dir"`
	Digits  string            `json:"digits"`
	Strings map[string]string `json:"strings"`
}

// Parse reads a catalogue (see the package documentation) for the
// language code.
func Parse(code string, data []byte) (*Language, error) {
	var f file
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("i18n: %s: %w", code, err)
	}
	l := &Language{Code: code, Name: f.Name, RTL: strings.EqualFold(f.Dir, "rtl"), strings: f.Strings}
	if l.Name == "" {
		l.Name = code
	}
	if d := []rune(f.Digits); len(d) == 10 {
		l.NativeDigits = d
	} else if f.Digits != "" {
		return nil, fmt.Errorf("i18n: %s: digits must be ten characters, got %d", code, len(d))
	}
	return l, nil
}

// Strings is the number of translated strings.
func (l *Language) Strings() int { return len(l.strings) }

// Has reports whether s has a translation.
func (l *Language) Has(s string) bool {
	t, ok := l.strings[s]
	return ok && t != ""
}

// T translates s; s itself when there is no translation. A nil Language
// is English.
func (l *Language) T(s string) string {
	if l == nil || l.strings == nil {
		return s
	}
	if t, ok := l.strings[s]; ok && t != "" {
		return t
	}
	return s
}

// Tf translates format, then fills it in as fmt.Sprintf does.
func (l *Language) Tf(format string, args ...any) string {
	return fmt.Sprintf(l.T(format), args...)
}

// Plural is "1 one" or "n many", with the noun translated (one and many
// are the English singular and plural).
func (l *Language) Plural(n int, one, many string) string {
	if n == 1 {
		return l.Digits("1") + " " + l.T(one)
	}
	return l.Digits(fmt.Sprint(n)) + " " + l.T(many)
}

// Digits writes the ASCII digits in s with the language's native digits,
// when it has them.
func (l *Language) Digits(s string) string {
	if l == nil || len(l.NativeDigits) != 10 {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return l.NativeDigits[r-'0']
		}
		return r
	}, s)
}

// Direction is the language's layout direction.
func (l *Language) Direction() system.TextDirection {
	if l != nil && l.RTL {
		return system.RTL
	}
	return system.LTR
}

// Locale is what Gio's layout and text shaping are told: assign it to
// gtx.Locale at the start of a frame.
func (l *Language) Locale() system.Locale {
	if l == nil {
		l = English
	}
	return system.Locale{Language: l.Code, Direction: l.Direction()}
}

// Catalog is the languages an interface offers, English first.
type Catalog struct {
	langs []*Language
}

// NewCatalog makes a catalogue of English and langs.
func NewCatalog(langs ...*Language) *Catalog {
	c := &Catalog{langs: []*Language{English}}
	for _, l := range langs {
		c.Add(l)
	}
	return c
}

// Load reads every file matching pattern (for example "locales/*.json")
// in fsys; each file's base name is its language code ("fa.json" is
// "fa"). A file named for English replaces nothing: English is the source.
func Load(fsys fs.FS, pattern string) (*Catalog, error) {
	files, err := fs.Glob(fsys, pattern)
	if err != nil {
		return nil, err
	}
	c := NewCatalog()
	for _, f := range files {
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, err
		}
		code := strings.TrimSuffix(path.Base(f), path.Ext(f))
		if code == English.Code {
			continue
		}
		l, err := Parse(code, b)
		if err != nil {
			return nil, err
		}
		c.Add(l)
	}
	return c, nil
}

// MustLoad is Load for embedded catalogues, which cannot fail at run time
// unless the build is broken: it panics on error.
func MustLoad(fsys fs.FS, pattern string) *Catalog {
	c, err := Load(fsys, pattern)
	if err != nil {
		panic(err)
	}
	return c
}

// Add adds l, replacing a language of the same code. Languages after
// English are kept sorted by code.
func (c *Catalog) Add(l *Language) {
	for i, x := range c.langs {
		if x.Code == l.Code {
			c.langs[i] = l
			return
		}
	}
	c.langs = append(c.langs, l)
	slices.SortFunc(c.langs[1:], func(a, b *Language) int { return strings.Compare(a.Code, b.Code) })
}

// Languages lists the catalogue's languages, English first.
func (c *Catalog) Languages() []*Language { return slices.Clone(c.langs) }

// Lookup finds a language by code ("fa", or a system tag such as "fa-IR"
// or "fa_IR"); English when there is none.
func (c *Catalog) Lookup(code string) *Language {
	code = strings.ToLower(strings.TrimSpace(code))
	if i := strings.IndexAny(code, "-_"); i > 0 {
		code = code[:i]
	}
	for _, l := range c.langs {
		if l.Code == code {
			return l
		}
	}
	return c.langs[0]
}

// Missing lists the keys of keys that l does not translate: for tests
// that keep catalogues complete.
func Missing(l *Language, keys []string) []string {
	var out []string
	for _, k := range keys {
		if !l.Has(k) {
			out = append(out, k)
		}
	}
	return out
}
