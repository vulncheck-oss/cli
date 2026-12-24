package i18n

import (
	"fmt"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestMatch(t *testing.T) {
	cases := map[string]string{
		"ja_JP.UTF-8":   "ja-jp",
		"de_DE@euro":    "de-de",
		"de_AT.UTF-8":   "de-de",
		"fr_CA":         "fr-fr",
		"es_MX.UTF-8":   "es-es",
		"it":            "it-it",
		"ko-KR":         "ko-kr",
		"pt_BR.UTF-8":   "pt-br",
		"pt_PT":         "pt-br",
		"zh_TW.UTF-8":   "zh-tw",
		"zh-Hant-HK":    "zh-tw",
		"zh_HK":         "zh-tw",
		"zh_CN.UTF-8":   "",
		"zh-Hans":       "",
		"zh":            "",
		"en_GB.UTF-8":   "en-us",
		"EN-us":         "en-us",
		"C":             "",
		"C.UTF-8":       "",
		"POSIX":         "",
		"nl_NL.UTF-8":   "",
		"":              "",
		"  ja-jp  ":     "ja-jp",
		"zh_TW.Big5@xx": "zh-tw",
	}
	for in, want := range cases {
		if got := Match(in); got != want {
			t.Errorf("Match(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDetect(t *testing.T) {
	none := func() string { return "" }
	cases := []struct {
		name   string
		env    map[string]string
		system func() string
		want   string
	}{
		{"nothing set", nil, none, "en-us"},
		{"LANG", map[string]string{"LANG": "ja_JP.UTF-8"}, none, "ja-jp"},
		{"LC_ALL beats LANG", map[string]string{"LC_ALL": "fr_FR.UTF-8", "LANG": "ja_JP.UTF-8"}, none, "fr-fr"},
		{"LC_MESSAGES beats LANG", map[string]string{"LC_MESSAGES": "ko_KR.UTF-8", "LANG": "ja_JP.UTF-8"}, none, "ko-kr"},
		{"override beats everything", map[string]string{"VULNCHECK_LANG": "de", "LC_ALL": "fr_FR.UTF-8"}, none, "de-de"},
		{"unsupported override means English", map[string]string{"VULNCHECK_LANG": "nl", "LANG": "ja_JP.UTF-8"}, none, "en-us"},
		{"LANGUAGE list refines the locale", map[string]string{"LANGUAGE": "nl:pt_BR:de", "LANG": "en_US.UTF-8"}, none, "pt-br"},
		{"LANGUAGE ignored for the C locale", map[string]string{"LANGUAGE": "ja", "LANG": "C.UTF-8"}, none, "en-us"},
		{"LANGUAGE ignored without a locale", map[string]string{"LANGUAGE": "ja"}, none, "en-us"},
		{"C locale means English", map[string]string{"LANG": "C"}, func() string { return "ja-JP" }, "en-us"},
		{"unsupported locale means English", map[string]string{"LANG": "zh_CN.UTF-8"}, func() string { return "ja-JP" }, "en-us"},
		{"system language when no env", nil, func() string { return "it-IT" }, "it-it"},
		{"unsupported system language", nil, func() string { return "sv-SE" }, "en-us"},
		{"nil system", nil, nil, "en-us"},
	}
	for _, c := range cases {
		if got := Detect(env(c.env), c.system); got != c.want {
			t.Errorf("%s: Detect = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSetFallsBackToEnglish(t *testing.T) {
	t.Cleanup(func() { Set(Default) })

	saved := De
	t.Cleanup(func() { De = saved })
	De = Copy{RootShort: "Übersetzt"}

	Set("de-de")
	if Current != "de-de" {
		t.Fatalf("Current = %q", Current)
	}
	if C.RootShort != "Übersetzt" {
		t.Errorf("translated field not used: %q", C.RootShort)
	}
	if C.RootLong != En.RootLong {
		t.Errorf("empty field did not fall back to English: %q", C.RootLong)
	}

	Set("xx-yy")
	if Current != Default || C.RootShort != En.RootShort {
		t.Errorf("unknown locale did not fall back to English: %q %q", Current, C.RootShort)
	}
}

func TestEveryLocaleRegistered(t *testing.T) {
	if Locales[0].Code != Default {
		t.Errorf("first locale is %q, want %q", Locales[0].Code, Default)
	}
	for _, l := range Locales {
		if translations[l.Code] == nil {
			t.Errorf("locale %s has no translation", l.Code)
		}
		if l.Code != strings.ToLower(l.Tag) {
			t.Errorf("locale %s: code is not the lowercased tag %s", l.Code, l.Tag)
		}
	}
	if len(translations) != len(Locales) {
		t.Errorf("%d translations for %d locales", len(translations), len(Locales))
	}
}

// verbRe matches fmt verbs, with an optional explicit argument index.
var verbRe = regexp.MustCompile(`%(?:\[(\d+)\])?[-+# 0]*\d*(?:\.\d+)?([a-zA-Z%])`)

// verbs returns the fmt verbs of s by argument number ("1:s", "2:d", ...), so a translation
// may reorder its arguments only with explicit indexes (%[2]s) and must use every argument
// the English text uses, with the same verb.
func verbs(s string) []string {
	var out []string
	arg := 0
	for _, m := range verbRe.FindAllStringSubmatch(s, -1) {
		if m[2] == "%" {
			continue
		}
		if m[1] != "" {
			arg, _ = strconv.Atoi(m[1])
		} else {
			arg++
		}
		out = append(out, fmt.Sprintf("%d:%s", arg, m[2]))
	}
	sort.Strings(out)
	// Repeating an argument (the backticks of AuthLoginLong) is fine; what matters is the set.
	uniq := out[:0]
	for i, v := range out {
		if i == 0 || v != out[i-1] {
			uniq = append(uniq, v)
		}
	}
	return uniq
}

func eachLocale(t *testing.T, f func(code, field, en, tr string)) {
	en := reflect.ValueOf(En)
	typ := en.Type()
	for _, l := range Locales[1:] {
		tr := reflect.ValueOf(*translations[l.Code])
		for i := 0; i < typ.NumField(); i++ {
			f(l.Code, typ.Field(i).Name, en.Field(i).String(), tr.Field(i).String())
		}
	}
}

func TestFormatVerbs(t *testing.T) {
	eachLocale(t, func(code, field, en, tr string) {
		if tr == "" {
			return
		}
		if got, want := verbs(tr), verbs(en); !reflect.DeepEqual(got, want) {
			t.Errorf("%s.%s: format verbs %v, English has %v\n  %q", code, field, got, want, tr)
		}
	})
}

// TestTranslationsComplete keeps every locale complete: a new English field needs a
// translation in each locale (or, until it has one, users of that locale see English).
func TestTranslationsComplete(t *testing.T) {
	eachLocale(t, func(code, field, en, tr string) {
		if en != "" && tr == "" {
			t.Errorf("%s: %s is not translated", code, field)
		}
	})
}

// TestTrailingNewlines keeps multi-line (heredoc) text shaped like the English, so help output
// is laid out the same in every language.
func TestTrailingNewlines(t *testing.T) {
	eachLocale(t, func(code, field, en, tr string) {
		if tr != "" && strings.HasSuffix(en, "\n") != strings.HasSuffix(tr, "\n") {
			t.Errorf("%s.%s: trailing newline differs from English", code, field)
		}
	})
}

// typedRe matches what users type or read as syntax: flags (--status), command lines
// (vulncheck auth login token), environment variables, and placeholders ([command], <scheme>).
var typedRe = regexp.MustCompile(`--[a-z][a-z-]+` +
	`|\bvulncheck(?: (?:auth|login|logout|status|token|offline|sync|scan|purl|cpe|index|indices|backup|advisory|nvd|packages|upgrade|rule|tag|pdns|version|commands|about|completion|help|list|browse|url|download|ipintel|latest|create|remove|affected-by|feeds|cves|bash|zsh|fish|powershell))+` +
	`|VULNCHECK_[A-Z_]+|NO_COLOR` +
	`|\[[a-z][a-z ]*\]|<[a-z][a-z-]*>`)

// TestTypedTokensUnchanged keeps command names, flags, environment variables and placeholders
// in English in every locale: users type the same `vulncheck --help` whatever their language.
func TestTypedTokensUnchanged(t *testing.T) {
	eachLocale(t, func(code, field, en, tr string) {
		if tr == "" {
			return
		}
		for _, tok := range typedRe.FindAllString(en, -1) {
			if !strings.Contains(tr, tok) {
				t.Errorf("%s.%s: %q is missing or translated", code, field, tok)
			}
		}
	})
}
