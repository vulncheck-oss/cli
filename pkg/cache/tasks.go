package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fumeapp/taskin"
	"github.com/vulncheck-oss/cli/pkg/config"
	"github.com/vulncheck-oss/cli/pkg/db"
	"github.com/vulncheck-oss/cli/pkg/session"
	"github.com/vulncheck-oss/cli/pkg/sdk"
	"github.com/vulncheck-oss/cli/pkg/utils"
)

// taskDownload creates a task for downloading a file from the given URL.
// The supplied ctx is honoured: SIGINT during a multi-gigabyte download
// will tear down the underlying HTTP read cleanly rather than leaving a
// half-written file behind.
func taskDownload(ctx context.Context, index string, filename string) taskin.Task {
	return taskin.Task{
		Title: fmt.Sprintf("Download %s", index),
		Task: func(t *taskin.Task) error {
			response, err := session.ConnectWithContext(ctx, config.Token()).GetIndexBackup(index)
			if err != nil {
				return fmt.Errorf("failed to get index backup: %w", err)
			}

			if len(response.GetData()) == 0 {
				return fmt.Errorf("no data received for index %s", index)
			}

			url := response.GetData()[0].URL
			expectedSum := response.GetData()[0].Sha256
			if err := sdk.EnforceHTTPS(url); err != nil {
				return err
			}

			eta := utils.NewETACalculator()
			lastProgress := -1
			size, err := downloadBackup(ctx, url, filename, expectedSum, func(progress int) {
				if progress != lastProgress {
					_, duration := eta.Update(progress)
					t.Progress(progress, 100)
					t.Title = fmt.Sprintf("Downloading %s %d%% (ETA: %s)", index, progress, utils.FormatETA(duration))
					lastProgress = progress
				}
			})
			if err != nil {
				return fmt.Errorf("%s backup: %w", index, err)
			}

			t.Title = fmt.Sprintf("Downloaded %s (Size: %s, Time: %s)", index, utils.GetSizeHuman(uint64(size)), eta.TotalTimeFormatted())

			return nil
		},
	}
}

// maxErrorBody caps how much of a failed download's response body is read.
const maxErrorBody = 4096

// downloadBackup saves url to filename, reporting progress as a percentage,
// and returns its size. It verifies the download against expectedSum, a hex
// sha256, unless that is empty, as from an API that predates checksums. A
// partial or corrupt download is deleted rather than left for the import to
// trip over.
func downloadBackup(ctx context.Context, url, filename, expectedSum string, progress func(int)) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to build download request: %w", err)
	}
	resp, err := sdk.DownloadClient().Do(req)
	if err != nil {
		// The transport error embeds the pre-signed URL; keep its signature
		// out of logs.
		return 0, fmt.Errorf("failed to get URL: %s", strings.ReplaceAll(err.Error(), url, sdk.RedactURL(url)))
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		// An error body is a short XML or JSON document; cap it so a
		// misbehaving peer cannot fill memory, and drop control characters
		// so it cannot write escape sequences to the terminal.
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		return 0, fmt.Errorf("S3 request failed with status %d: %s", resp.StatusCode, utils.Printable(string(body)))
	}

	size := resp.ContentLength
	if size <= 0 {
		return 0, fmt.Errorf("unknown content length")
	}

	// Create directory path if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return 0, fmt.Errorf("could not create directory path: %w", err)
	}

	file, err := os.Create(filename)
	if err != nil {
		return 0, fmt.Errorf("failed to create file: %w", err)
	}
	complete := false
	defer func() {
		_ = file.Close()
		if !complete {
			_ = os.Remove(filename)
		}
	}()

	// Hash while writing so verifying the backup costs no extra pass.
	hasher := sha256.New()
	out := io.MultiWriter(file, hasher)

	written := int64(0)
	buffer := make([]byte, 32*1024)
	for {
		nr, er := resp.Body.Read(buffer)
		if nr > 0 {
			nw, ew := out.Write(buffer[0:nr])
			written += int64(nw)
			if ew != nil {
				return 0, fmt.Errorf("error during download: %w", ew)
			}
			if nr != nw {
				return 0, fmt.Errorf("error during download: %w", io.ErrShortWrite)
			}
		}
		if er != nil {
			if er != io.EOF {
				return 0, fmt.Errorf("error during download: %w", er)
			}
			break
		}
		progress(int(float64(written) / float64(size) * 100))
	}

	if expectedSum != "" {
		if sum := hex.EncodeToString(hasher.Sum(nil)); !strings.EqualFold(sum, expectedSum) {
			return 0, fmt.Errorf("checksum mismatch: expected sha256 %s, got %s", expectedSum, sum)
		}
	}
	if err := file.Close(); err != nil {
		return 0, fmt.Errorf("failed to write %s: %w", filename, err)
	}
	complete = true
	return size, nil
}

// taskDB imports the downloaded backup zip, then deletes it whether or not the
// import succeeded.
func taskDB(index string, configDir string, filePath string, lastUpdated string, indexInfo *InfoFile) taskin.Task {
	return taskin.Task{
		Title: fmt.Sprintf("Catalog %s", index),
		Task: func(t *taskin.Task) error {
			defer func() { _ = os.Remove(filePath) }()

			lastProgress := -1
			eta := utils.NewETACalculator()
			t.Title = fmt.Sprintf("Cataloging %s..", index)

			progressCallback := func(progress int) {
				if progress != lastProgress {
					_, duration := eta.Update(progress)
					etaStr := utils.FormatETA(duration)

					t.Progress(progress, 100)
					t.Title = fmt.Sprintf("Cataloging %s %d%% (ETA: %s)",
						index, progress, etaStr)
					lastProgress = progress
				}
			}

			size, err := db.ImportIndex(filePath, index, progressCallback)
			if err != nil {
				return err
			}

			updatedInfo := IndexInfo{
				Name:          index,
				LastSync:      time.Now(),
				Size:          uint64(size),
				LastUpdated:   lastUpdated,
				SchemaVersion: db.SchemaVersionFor(index),
			}

			found := false
			for i, info := range indexInfo.Indices {
				if info.Name == index {
					indexInfo.Indices[i] = updatedInfo
					found = true
					break
				}
			}
			if !found {
				indexInfo.Indices = append(indexInfo.Indices, updatedInfo)
			}
			// Older CLIs extracted the backup here, and a failed sync could leave
			// it behind.
			if safeIndexName(index) {
				indexDir := filepath.Join(configDir, index)
				if err := os.RemoveAll(indexDir); err != nil {
					return fmt.Errorf("failed to remove temporary directory %s: %w", indexDir, err)
				}
			}

			t.Title = fmt.Sprintf("Cataloged %s (Size: %s, Time: %s)", index, utils.GetSizeHuman(uint64(size)), eta.TotalTimeFormatted())
			return nil
		},
	}
}
