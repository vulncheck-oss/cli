package sdk

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPathSegment(t *testing.T) {
	for _, bad := range []string{"", ".", ".."} {
		if _, err := PathSegment("index", bad); err == nil {
			t.Errorf("PathSegment(%q) was accepted", bad)
		}
	}
	tests := map[string]string{
		"vulncheck-kev": "vulncheck-kev",
		"../logout":     "..%2Flogout",
		"a/b":           "a%2Fb",
		"x?y=1#z":       "x%3Fy=1%23z",
		"with space":    "with%20space",
	}
	for in, want := range tests {
		got, err := PathSegment("index", in)
		if err != nil || got != want {
			t.Errorf("PathSegment(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestDotSegmentsNeverReachTheAPI(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c := Connect(srv.URL, "token")

	if _, err := c.GetIndexBackup(".."); err == nil {
		t.Error("GetIndexBackup accepted ..")
	}
	if _, err := c.DeleteToken(".."); err == nil {
		t.Error("DeleteToken accepted ..")
	}
	if _, err := c.GetIndex(".."); err == nil {
		t.Error("GetIndex accepted ..")
	}
	if _, err := c.GetCursorIndex("..", ""); err == nil {
		t.Error("GetCursorIndex accepted ..")
	}
	if _, err := c.GetPdns(".."); err == nil {
		t.Error("GetPdns accepted ..")
	}
	if _, err := c.GetTag("."); err == nil {
		t.Error("GetTag accepted .")
	}
	if _, err := c.GetRule(".."); err == nil {
		t.Error("GetRule accepted ..")
	}
	if hits != 0 {
		t.Errorf("%d requests were sent for rejected values", hits)
	}
}

func TestTraversalStaysInOneSegment(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.EscapedPath()
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()
	c := Connect(srv.URL, "token")

	if _, err := c.DeleteToken("../logout"); err != nil {
		t.Fatal(err)
	}
	if path != "/token/..%2Flogout" {
		t.Errorf("DeleteToken requested %q", path)
	}
	if _, err := c.GetIndexBackup("x/../../token"); err != nil {
		t.Fatal(err)
	}
	if path != "/v3/backup/x%2F..%2F..%2Ftoken" {
		t.Errorf("GetIndexBackup requested %q", path)
	}
}

func TestUnreadableBodyIsAnErrorNotNil(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html>captive portal</html>`))
	}))
	defer srv.Close()
	c := Connect(srv.URL, "token")

	if resp, err := c.GetIndexBackup("vulncheck-kev"); err == nil || resp != nil {
		t.Errorf("GetIndexBackup = %v, %v", resp, err)
	}
	if resp, err := c.GetMe(); err == nil || resp != nil {
		t.Errorf("GetMe = %v, %v", resp, err)
	}
	if resp, err := c.CreateToken("label"); err == nil || resp != nil {
		t.Errorf("CreateToken = %v, %v", resp, err)
	}
	if resp, err := c.GetIndex("vulncheck-kev"); err == nil || resp != nil {
		t.Errorf("GetIndex = %v, %v", resp, err)
	}
}

func TestRedactURL(t *testing.T) {
	got := RedactURL("https://user:pw@bucket.example/path/file.zip?X-Amz-Signature=abc&X-Amz-Credential=def#frag")
	if got != "https://bucket.example/path/file.zip" {
		t.Errorf("RedactURL = %q", got)
	}
}

func TestDownloadClientRefusesDowngradeRedirect(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("served over http"))
	}))
	defer plain.Close()
	secure := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL, http.StatusFound)
	}))
	defer secure.Close()

	// The production client with the test server's certificate trusted.
	client := newDownloadClient()
	client.Transport = secure.Client().Transport

	resp, err := client.Get(secure.URL)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("a redirect from https to http was followed")
	}
	if !strings.Contains(err.Error(), "non-https") {
		t.Errorf("unexpected error: %v", err)
	}
}
