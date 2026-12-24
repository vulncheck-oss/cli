package i18n

import (
	"os"
	"reflect"
	"strings"
)

// Locale is a language the CLI is translated into. The codes, tags, names and order are the
// same as the language pickers of docs.vulncheck.com and research.vulncheck.com.
type Locale struct {
	// Code is the lowercased BCP 47 tag, as in the docs site's URLs (/ja-jp/...).
	Code string
	// Tag is the BCP 47 tag.
	Tag string
	// Name is the language's own name for itself.
	Name string
}

// Default is the locale used when no supported language is detected. Every other locale falls
// back to it, field by field, for text it does not translate.
const Default = "en-us"

// Locales lists every supported locale, Default first.
var Locales = []Locale{
	{Code: "en-us", Tag: "en-US", Name: "English"},
	{Code: "de-de", Tag: "de-DE", Name: "Deutsch"},
	{Code: "es-es", Tag: "es-ES", Name: "Español"},
	{Code: "fr-fr", Tag: "fr-FR", Name: "Français"},
	{Code: "it-it", Tag: "it-IT", Name: "Italiano"},
	{Code: "ja-jp", Tag: "ja-JP", Name: "日本語"},
	{Code: "ko-kr", Tag: "ko-KR", Name: "한국어"},
	{Code: "pt-br", Tag: "pt-BR", Name: "Português"},
	{Code: "zh-tw", Tag: "zh-TW", Name: "繁體中文"},
}

// translations maps each locale code to its copy. A translation may leave fields empty; Set
// fills them from En.
var translations = map[string]*Copy{
	"en-us": &En,
	"de-de": &De,
	"es-es": &Es,
	"fr-fr": &Fr,
	"it-it": &It,
	"ja-jp": &Ja,
	"ko-kr": &Ko,
	"pt-br": &PtBr,
	"zh-tw": &ZhTw,
}

// Current is the code of the locale C was last set to.
var Current = Default

// EnvVar overrides the detected language, e.g. VULNCHECK_LANG=ja-jp or VULNCHECK_LANG=en.
const EnvVar = "VULNCHECK_LANG"

// Init sets C to the user's language: see Detect.
func Init() {
	Set(Detect(os.Getenv, systemLocale))
}

// Set sets C to the copy of the given locale code, falling back to En for every field the
// locale leaves empty, and to En entirely for an unknown code.
func Set(code string) {
	c := En
	t, ok := translations[code]
	if !ok {
		code = Default
	} else if t != &En {
		fill(&c, t)
	}
	C = c
	Current = code
}

// fill copies every non-empty string field of src into dst.
func fill(dst, src *Copy) {
	d := reflect.ValueOf(dst).Elem()
	s := reflect.ValueOf(src).Elem()
	for i := 0; i < s.NumField(); i++ {
		if f := s.Field(i); f.Kind() == reflect.String && f.String() != "" {
			d.Field(i).SetString(f.String())
		}
	}
}

// Detect returns the code of the locale to use. In order of precedence:
//
//  1. VULNCHECK_LANG, if set (an unsupported value means English);
//  2. the POSIX locale: the first non-empty of LC_ALL, LC_MESSAGES and LANG, refined by the
//     GNU LANGUAGE priority list unless that locale is C or POSIX;
//  3. the operating system's display language (Windows only; see systemLocale);
//  4. Default.
//
// A detected language that is not supported (for example zh_CN: only Traditional Chinese is
// translated) means English, not the next variable.
func Detect(getenv func(string) string, system func() string) string {
	if v := strings.TrimSpace(getenv(EnvVar)); v != "" {
		return orDefault(Match(v))
	}

	posix := ""
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(getenv(k)); v != "" {
			posix = v
			break
		}
	}
	if posix != "" && !isCLocale(posix) {
		for _, v := range strings.Split(getenv("LANGUAGE"), ":") {
			if code := Match(v); code != "" {
				return code
			}
		}
	}
	if posix != "" {
		return orDefault(Match(posix))
	}

	if system != nil {
		if code := Match(system()); code != "" {
			return code
		}
	}
	return Default
}

// Match maps a locale name to a supported locale code, or "" if it is not supported. It
// accepts POSIX names (ja_JP.UTF-8, de_DE@euro), BCP 47 tags (pt-BR, zh-Hant-TW) and bare
// languages (fr).
func Match(name string) string {
	name = strings.TrimSpace(name)
	if i := strings.IndexAny(name, ".@"); i >= 0 {
		name = name[:i]
	}
	name = strings.ToLower(strings.ReplaceAll(name, "_", "-"))
	if name == "" || isCLocale(name) {
		return ""
	}
	if _, ok := translations[name]; ok {
		return name
	}

	parts := strings.Split(name, "-")
	switch lang := parts[0]; lang {
	case "zh":
		// Traditional Chinese only: zh-TW, zh-HK, zh-MO and any zh-Hant. Simplified Chinese
		// (zh-CN, zh-SG, zh-Hans) and a bare zh are not translated.
		for _, p := range parts[1:] {
			switch p {
			case "tw", "hk", "mo", "hant":
				return "zh-tw"
			}
		}
		return ""
	case "pt":
		return "pt-br"
	default:
		for _, l := range Locales {
			if strings.HasPrefix(l.Code, lang+"-") {
				return l.Code
			}
		}
		return ""
	}
}

func isCLocale(name string) bool {
	switch strings.ToLower(name) {
	case "c", "posix":
		return true
	}
	return strings.HasPrefix(strings.ToLower(name), "c.")
}

func orDefault(code string) string {
	if code == "" {
		return Default
	}
	return code
}

// UsageSuffix is the usage block that argument errors end with, under the localized
// "Usage:" heading. The command line itself stays as cobra prints it.
func UsageSuffix(cmd interface{ UseLine() string }) string {
	return "\n\n" + C.HelpUsage + "\n  " + cmd.UseLine()
}
