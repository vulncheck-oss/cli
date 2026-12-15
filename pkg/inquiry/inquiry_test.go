package inquiry

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vulncheck-oss/cli/pkg/environment"
)

func TestFilterASCII(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Standard ASCII", "Hello, World!", "Hello, World!"},
		{"With spaces", "John Doe's Computer", "John Doe's Computer"},
		{"Left single quote", "John\u2018s Computer", "John's Computer"},
		{"Right single quote", "John\u2019s Computer", "John's Computer"},
		{"Single high-reversed-9 quote", "John\u201Bs Computer", "John's Computer"},
		{"Grave accent", "John\u0060s Computer", "John's Computer"},
		{"Acute accent", "John\u00B4s Computer", "John's Computer"},
		{"Left double quote", "\u201CJohn's Computer\u201D", "\"John's Computer\""},
		{"Right double quote", "\u201DJohn's Computer\u201C", "\"John's Computer\""},
		{"Double high-reversed-9 quote", "\u201FJohn's Computer\u201F", "\"John's Computer\""},
		{"Mixed quotes", "\u2018John\u2019s \u201CComputer\u201D", "'John's \"Computer\""},
		{"Non-ASCII characters", "John's Café Latté", "John's Caf Latt"},
		{"Emoji", "John's 👨‍💻 Computer", "John's  Computer"},
		{"Mixed ASCII and non-ASCII", "John's Æsthetic Møødŷ Cømputer", "John's sthetic Md Cmputer"},
		{"Empty string", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterASCII(tt.input)
			assert.Equal(t, tt.expected, result, "Input: %q", tt.input)
		})
	}
}

func TestCallbackHandler(t *testing.T) {
	const web = "https://console.vulncheck.com"
	orig := environment.Env.WEB
	environment.Env.WEB = web
	t.Cleanup(func() { environment.Env.WEB = orig })

	tests := []struct {
		name        string
		method      string
		host        string
		origin      string
		contentType string
		body        string
		wantStatus  int
		wantValue   string
	}{
		{"console post over IPv6 loopback", "POST", "[::1]:8678", web, "application/json", `{"hash":"abc"}`, 200, "abc"},
		{"console post over IPv4 loopback", "POST", "127.0.0.1:8678", web, "application/json; charset=utf-8", `{"hash":"abc"}`, 200, "abc"},
		{"denied arrives as token", "POST", "[::1]:8678", web, "application/json", `{"token":"denied"}`, 200, "denied"},
		{"preflight from console", "OPTIONS", "[::1]:8678", web, "", "", 200, ""},
		{"other site's page", "POST", "[::1]:8678", "https://evil.example", "application/json", `{"hash":"abc"}`, 403, ""},
		{"other site's preflight", "OPTIONS", "[::1]:8678", "https://evil.example", "", "", 403, ""},
		{"no origin", "POST", "[::1]:8678", "", "application/json", `{"hash":"abc"}`, 403, ""},
		{"simple request without preflight", "POST", "[::1]:8678", web, "text/plain", `{"hash":"abc"}`, 415, ""},
		{"DNS-rebound host", "POST", "evil.example:8678", web, "application/json", `{"hash":"abc"}`, 403, ""},
		{"wrong port in host", "POST", "[::1]:80", web, "application/json", `{"hash":"abc"}`, 403, ""},
		{"empty value", "POST", "[::1]:8678", web, "application/json", `{}`, 400, ""},
		{"oversized body", "POST", "[::1]:8678", web, "application/json", `{"hash":"` + strings.Repeat("a", maxCallbackBody) + `"}`, 400, ""},
		{"GET", "GET", "[::1]:8678", web, "", "", 405, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			var acted bool
			h := callbackHandler("inquiry",
				func(http.ResponseWriter, *http.Request, string) { acted = true },
				func(v string) { got = v })

			req := httptest.NewRequest(tt.method, "/inquiry", strings.NewReader(tt.body))
			req.Host = tt.host
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantValue, got)
			assert.Equal(t, tt.wantValue != "", acted)
			if tt.wantStatus == 403 {
				assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
			}
		})
	}
}

func TestListenLoopbackBindsOnlyLoopback(t *testing.T) {
	origPort := Port
	Port = "0"
	t.Cleanup(func() { Port = origPort })

	listeners, err := listenLoopback()
	assert.NoError(t, err)
	assert.NotEmpty(t, listeners)
	for _, ln := range listeners {
		addr := ln.Addr().(*net.TCPAddr)
		assert.True(t, addr.IP.IsLoopback(), "listener bound to %s", addr)
		_ = ln.Close()
	}
}
