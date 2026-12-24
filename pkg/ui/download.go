package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/vulncheck-oss/cli/pkg/i18n"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/vulncheck-oss/cli/pkg/sdk"
)

var p *tea.Program

type progressWriter struct {
	total      int
	downloaded int
	file       *os.File
	reader     io.Reader
	onProgress func(float64)
	// err is the copy's outcome, readable once done is closed.
	err  error
	done chan struct{}
}

func (pw *progressWriter) Start() {
	if pw.done != nil {
		defer close(pw.done)
	}
	// TeeReader calls pw.Write() each time a new response is received
	_, err := io.Copy(pw.file, io.TeeReader(pw.reader, pw))
	if err != nil {
		pw.err = err
		p.Send(progressErrMsg{err})
	}
}

func (pw *progressWriter) Write(p []byte) (int, error) {
	pw.downloaded += len(p)
	if pw.total > 0 && pw.onProgress != nil {
		pw.onProgress(float64(pw.downloaded) / float64(pw.total))
	}
	return len(p), nil
}

func getResponse(url string) (*http.Response, error) {
	if err := sdk.EnforceHTTPS(url); err != nil {
		return nil, err
	}
	resp, err := sdk.DownloadClient().Get(url) // nolint:gosec
	if err != nil {
		return nil, redactErr(err, url)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("receiving status of %d for url: %s", resp.StatusCode, sdk.RedactURL(url))
	}
	return resp, nil
}

// redactErr strips the pre-signed query string from a transport error.
// net/http wraps failures in *url.Error, whose message embeds the whole URL.
func redactErr(err error, url string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", strings.ReplaceAll(err.Error(), url, sdk.RedactURL(url)))
}

// VerifySHA256 checks the file at filename against expected, a hex SHA-256
// from the API. A file that does not match is deleted: leaving it behind under
// the name the user asked for would let a truncated or tampered download pass
// for the real one. An empty expected value is not checked, because not every
// API response carries a checksum.
func VerifySHA256(filename, expected string) error {
	expected = strings.TrimSpace(expected)
	if expected == "" {
		return nil
	}
	f, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("verify %s: %w", filename, err)
	}
	hasher := sha256.New()
	_, copyErr := io.Copy(hasher, f)
	_ = f.Close()
	if copyErr != nil {
		return fmt.Errorf("verify %s: %w", filename, copyErr)
	}
	if got := hex.EncodeToString(hasher.Sum(nil)); !strings.EqualFold(got, expected) {
		_ = os.Remove(filename)
		return fmt.Errorf("checksum mismatch for %s: expected sha256 %s, got %s; the file was removed", filename, expected, got)
	}
	return nil
}

// DownloadHeadless streams url to filename using ctx for cancellation and
// emits coarse progress lines to progressOut (typically the renderer's
// stderr). It is the non-TUI counterpart to Download: no bubbletea, no TTY
// requirement, no panic on missing content length. Use when --json,
// --no-interactive, or a non-TTY stdout makes the bubbletea path unsafe.
func DownloadHeadless(ctx context.Context, url, filename string, progressOut io.Writer) error {
	if err := sdk.EnforceHTTPS(url); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	resp, err := sdk.DownloadClient().Do(req) // nolint:gosec
	if err != nil {
		return redactErr(err, url)
	}
	defer resp.Body.Close() // nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d while downloading %s", resp.StatusCode, sdk.RedactURL(url))
	}

	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	tmp := filename + ".part"
	file, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	// Belt-and-braces: if anything errors below, remove the partial file
	// so a re-run starts clean.
	defer func() {
		_ = file.Close()
		if _, statErr := os.Stat(tmp); statErr == nil {
			_ = os.Remove(tmp)
		}
	}()

	// Periodic progress to stderr (machine-readable enough for scripts to
	// grep on, brief enough to not flood logs).
	total := resp.ContentLength
	buf := make([]byte, 64*1024)
	var written int64
	lastReport := time.Now()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := file.Write(buf[:n]); werr != nil {
				return fmt.Errorf("write: %w", werr)
			}
			written += int64(n)
		}
		if progressOut != nil && time.Since(lastReport) > 500*time.Millisecond {
			if total > 0 {
				_, _ = fmt.Fprintf(progressOut, i18n.C.DownloadProgressOf, filepath.Base(filename), written, total)
			} else {
				_, _ = fmt.Fprintf(progressOut, i18n.C.DownloadProgress, filepath.Base(filename), written)
			}
			lastReport = time.Now()
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return fmt.Errorf("read: %w", rerr)
		}
	}

	// Close before rename so the file is fully flushed.
	if err := file.Close(); err != nil {
		return fmt.Errorf("close: %w", err)
	}
	if err := os.Rename(tmp, filename); err != nil {
		return fmt.Errorf("finalise: %w", err)
	}
	return nil
}

func Download(url string, filename string) error {
	resp, err := getResponse(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close() // nolint:errcheck

	// Don't add TUI if the header doesn't include content size
	// it's impossible see progress without total
	if resp.ContentLength <= 0 {
		return fmt.Errorf("can't parse content length, aborting download")
	}

	// Create directory path if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return fmt.Errorf("could not create directory path: %w", err)
	}

	// Download beside the target and rename once complete, so an interrupted
	// or failed download never sits under the final name looking finished.
	tmp := filename + ".part"
	file, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("could not create file: %w", err)
	}
	complete := false
	defer func() {
		_ = file.Close()
		if !complete {
			_ = os.Remove(tmp)
		}
	}()

	pw := &progressWriter{
		total:  int(resp.ContentLength),
		file:   file,
		reader: resp.Body,
		done:   make(chan struct{}),
		onProgress: func(ratio float64) {
			p.Send(progressMsg(ratio))
		},
	}

	m := downloadModel{
		pw:       pw,
		progress: progress.New(progress.WithScaledGradient("#6667AB", "#34D399")),
	}
	// Start Bubble Tea
	p = tea.NewProgram(m)

	// Start the download
	go pw.Start()

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running program: %w", err)
	}

	// The program also exits when the user quits it, so only a copy that ran
	// to the end and delivered every byte counts as a download.
	select {
	case <-pw.done:
	default:
		return fmt.Errorf("download of %s was interrupted", filepath.Base(filename))
	}
	if pw.err != nil {
		return fmt.Errorf("download failed: %w", pw.err)
	}
	if pw.downloaded != pw.total {
		return fmt.Errorf("download of %s is incomplete: got %d of %d bytes", filepath.Base(filename), pw.downloaded, pw.total)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("could not write %s: %w", filename, err)
	}
	if err := os.Rename(tmp, filename); err != nil {
		return fmt.Errorf("could not finalise %s: %w", filename, err)
	}
	complete = true
	return nil
}
