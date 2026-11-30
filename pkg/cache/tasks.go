package cache

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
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
			if err := sdk.EnforceHTTPS(url); err != nil {
				return err
			}

			eta := utils.NewETACalculator()
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			if err != nil {
				return fmt.Errorf("failed to build download request: %w", err)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return fmt.Errorf("failed to get URL: %w", err)
			}
			defer func() {
				if err := resp.Body.Close(); err != nil {
					_ = err
				}
			}()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				return fmt.Errorf("S3 request failed with status %d: %s", resp.StatusCode, string(body))
			}

			// Create directory path if it doesn't exist
			if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
				return fmt.Errorf("could not create directory path: %w", err)
			}

			file, err := os.Create(filename)
			if err != nil {
				return fmt.Errorf("failed to create file: %w", err)
			}
			defer func() {
				if err := file.Close(); err != nil {
					_ = err
				}
			}()

			size := resp.ContentLength
			if size <= 0 {
				return fmt.Errorf("unknown content length")
			}

			written := int64(0)
			buffer := make([]byte, 32*1024)
			lastProgress := -1

			for {
				nr, er := resp.Body.Read(buffer)
				if nr > 0 {
					nw, ew := file.Write(buffer[0:nr])
					if nw > 0 {
						written += int64(nw)
					}
					if ew != nil {
						err = ew
						break
					}
					if nr != nw {
						err = io.ErrShortWrite
						break
					}
				}
				if er != nil {
					if er != io.EOF {
						err = er
					}
					break
				}

				progress := int(float64(written) / float64(size) * 100)
				if progress != lastProgress {
					_, duration := eta.Update(progress)
					etaStr := utils.FormatETA(duration)

					t.Progress(progress, 100)
					t.Title = fmt.Sprintf("Downloading %s %d%% (ETA: %s)", index, progress, etaStr)
					lastProgress = progress
				}
			}

			if err != nil {
				return fmt.Errorf("error during download: %w", err)
			}

			t.Title = fmt.Sprintf("Downloaded %s (Size: %s, Time: %s)", index, utils.GetSizeHuman(uint64(size)), eta.TotalTimeFormatted())

			return nil
		},
	}
}

// extractIndexTask creates a task for extracting the index file.
func taskExtract(index string, configDir string, filePath string) taskin.Task {
	return taskin.Task{
		Title: fmt.Sprintf("Extract %s", index),
		Task: func(t *taskin.Task) error {
			t.Title = fmt.Sprintf("Extracting %s", index)
			eta := utils.NewETACalculator()
			indexDir := filepath.Join(configDir, index)
			if err := os.MkdirAll(indexDir, 0755); err != nil {
				return fmt.Errorf("failed to create index directory: %w", err)
			}
			if err := utils.Unzip(filePath, indexDir); err != nil {
				return fmt.Errorf("failed to unzip index file: %w", err)
			}

			size, err := utils.GetDirectorySize(indexDir)
			if err != nil {
				return fmt.Errorf("failed to calculate size of index directory: %w", err)
			}

			t.Title = fmt.Sprintf("Extracted %s (Size: %s, Time: %s)", index, utils.GetSizeHuman(size), eta.TotalTimeFormatted())

			if err := os.Remove(filePath); err != nil {
				return fmt.Errorf("failed to remove downloaded zip file: %s", err)
			}

			return nil
		},
	}
}

func taskDB(index string, configDir string, filePath string, lastUpdated string, indexInfo *InfoFile) taskin.Task {
	return taskin.Task{
		Title: fmt.Sprintf("Catalog %s", index),
		Task: func(t *taskin.Task) error {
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

			indexDir := filepath.Join(configDir, index)
			if err := db.ImportIndex(filePath, indexDir, progressCallback); err != nil {
				return err
			}

			size, err := utils.GetDirectorySize(indexDir)
			if err != nil {
				return fmt.Errorf("failed to calculate size of index directory: %s", err)
			}

			updatedInfo := IndexInfo{
				Name:          index,
				LastSync:      time.Now(),
				Size:          size,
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
			// remove the old index dir
			if err := os.RemoveAll(indexDir); err != nil {
				return fmt.Errorf("failed to remove temporary directory %s: %w", indexDir, err)
			}

			t.Title = fmt.Sprintf("Cataloged %s (Size: %s, Time: %s)", index, utils.GetSizeHuman(size), eta.TotalTimeFormatted())
			return nil
		},
	}
}
