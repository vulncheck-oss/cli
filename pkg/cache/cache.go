package cache

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"slices"

	"github.com/fumeapp/taskin"
	"github.com/vulncheck-oss/cli/internal/tasks"
	"github.com/vulncheck-oss/cli/pkg/config"
	"github.com/vulncheck-oss/cli/pkg/db"
	"github.com/vulncheck-oss/cli/pkg/session"
	"github.com/vulncheck-oss/cli/pkg/utils"
	"gopkg.in/yaml.v3"
)

type IndexInfo struct {
	Name        string    `yaml:"name"`
	LastSync    time.Time `yaml:"last_sync"`
	Size        uint64    `yaml:"size"`         // Size in bytes
	LastUpdated string    `yaml:"last_updated"` // From the server

	// SchemaVersion is the table layout the index was imported with (see
	// db.Schema.Version). Zero for indices synced before it was recorded.
	SchemaVersion int `yaml:"schema_version,omitempty"`
}

// Outdated reports whether the index was imported with an older table layout
// than this CLI expects, and so needs re-importing.
func (i *IndexInfo) Outdated() bool {
	return i.SchemaVersion < db.SchemaVersionFor(i.Name)
}

type InfoFile struct {
	Indices []IndexInfo `yaml:"indices"`
}

func Indices() (InfoFile, error) {
	configDir, err := config.IndicesDir()
	if err != nil {
		return InfoFile{}, err
	}
	infoPath := filepath.Join(configDir, "sync_info.yaml")
	var indexInfo InfoFile
	// Load existing sync info
	data, err := os.ReadFile(infoPath)
	if err != nil {
		if os.IsNotExist(err) {
			return InfoFile{}, nil // No indices synced yet
		}
		return InfoFile{}, fmt.Errorf("failed to read sync info: %w", err)
	}

	if err := yaml.Unmarshal(data, &indexInfo); err != nil {
		return InfoFile{}, fmt.Errorf("failed to parse sync info: %w", err)
	}

	return indexInfo, nil
}

func (i *InfoFile) IndexExists(name string) bool {
	for _, index := range i.Indices {
		if index.Name == name {
			return true
		}
	}
	return false
}

func (i *InfoFile) GetIndex(name string) *IndexInfo {
	for _, index := range i.Indices {
		if index.Name == name {
			return &index
		}
	}
	return nil
}

func syncSingleIndex(ctx context.Context, index string, configDir string, indexInfo *InfoFile, force bool) taskin.Tasks {
	response, err := session.ConnectWithContext(ctx, config.Token()).GetIndexBackup(index)
	if err != nil {
		return taskin.Tasks{
			{
				Title: fmt.Sprintf("Error syncing index: %s", index),
				Task: func(t *taskin.Task) error {
					return err
				},
			},
		}
	}

	if len(response.GetData()) == 0 {
		return taskin.Tasks{
			{
				Title: fmt.Sprintf("No data received for index: %s", index),
				Task: func(t *taskin.Task) error {
					return fmt.Errorf("no data received for index %s", index)
				},
			},
		}
	}

	file, err := utils.ExtractFileBasename(response.GetData()[0].URL)
	if err != nil {
		return taskin.Tasks{
			{
				Title: fmt.Sprintf("Error extracting file for index: %s", index),
				Task: func(t *taskin.Task) error {
					return err
				},
			},
		}
	}

	filePath := filepath.Join(configDir, file)
	lastUpdated := response.GetData()[0].DateAdded

	if cached := indexInfo.GetIndex(index); cached != nil && cached.LastUpdated == lastUpdated && !cached.Outdated() && !force {
		return taskin.Tasks{
			{
				Title: fmt.Sprintf("Index %s is already up to date", index),
				Task: func(t *taskin.Task) error {
					return nil
				},
			},
		}
	}

	childTasks := taskin.Tasks{
		taskDownload(ctx, index, filePath),
		taskExtract(index, configDir, filePath),
		taskDB(index, configDir, filePath, lastUpdated, indexInfo),
	}

	return childTasks
}

// IndicesSync runs the sync-download-extract-catalog pipeline for the
// requested indices. Pass disableUI=true to suppress the taskin progress
// bar — required whenever stdout must stay parseable (--json mode) or
// when there is no TTY to render into.
func IndicesSync(ctx context.Context, indices []string, force bool, disableUI bool) error {
	configDir, err := config.IndicesDir()
	if err != nil {
		return err
	}

	infoPath := filepath.Join(configDir, "sync_info.yaml")
	indexInfo, err := Indices()
	if err != nil {
		return fmt.Errorf("failed to get cached indices: %w", err)
	}

	for i := len(indexInfo.Indices) - 1; i >= 0; i-- {
		if !slices.Contains(indices, indexInfo.Indices[i].Name) {
			indexDir := filepath.Join(configDir, indexInfo.Indices[i].Name)
			if err := os.RemoveAll(indexDir); err != nil {
				return fmt.Errorf("failed to remove index directory: %w", err)
			}
			indexInfo.Indices = append(indexInfo.Indices[:i], indexInfo.Indices[i+1:]...)
		}
	}

	// If there are indices to sync, run the sync tasks
	if len(indices) > 0 {
		taskList := taskin.Tasks{}

		for _, index := range indices {
			idx := index
			parentTask := taskin.Task{
				Title: fmt.Sprintf("Sync index %s", idx),
				Task: func(t *taskin.Task) error {
					t.Title = fmt.Sprintf("Syncing index %s", idx)
					return nil
				},
				Tasks: syncSingleIndex(ctx, idx, configDir, &indexInfo, force),
			}

			taskList = append(taskList, parentTask)
		}

		// taskin always writes to os.Stdout — DisableUI only strips ANSI
		// escapes rather than redirecting output. To keep --json output
		// parseable we bypass the taskin runner entirely in headless mode
		// and just execute the task tree in order.
		if disableUI {
			if err := tasks.RunHeadless(taskList, nil); err != nil {
				return err
			}
		} else {
			runner := taskin.New(taskList, taskin.Defaults)
			if err := runner.Run(); err != nil {
				return err
			}
		}
	}

	data, err := yaml.Marshal(indexInfo)
	if err != nil {
		return fmt.Errorf("failed to marshal sync info: %w", err)
	}

	if err := os.WriteFile(infoPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write sync info: %w", err)
	}

	return nil
}

func PurgeIndices() error {
	configDir, err := config.IndicesDir()
	if err != nil {
		return fmt.Errorf("failed to get indices directory: %w", err)
	}

	// Remove the entire indices directory
	if err := os.RemoveAll(configDir); err != nil {
		return fmt.Errorf("failed to remove indices directory: %w", err)
	}

	// Recreate an empty indices directory
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to recreate indices directory: %w", err)
	}

	return nil
}
