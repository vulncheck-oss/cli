package cache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/vulncheck-oss/cli/pkg/config"
	"gopkg.in/yaml.v3"
)

func TestIndices(t *testing.T) {
	originalDir, err := config.IndicesDir()
	assert.NoError(t, err)
	defer func() {
		err := config.SetIndicesDir(originalDir)
		assert.NoError(t, err)
	}()

	tempDir := t.TempDir()
	err = config.SetIndicesDir(tempDir)
	assert.NoError(t, err)

	info, err := Indices()
	assert.NoError(t, err)
	assert.Empty(t, info.Indices)

	mockInfo := InfoFile{
		Indices: []IndexInfo{
			{Name: "test1", LastSync: time.Now(), Size: 1000, LastUpdated: "2023-05-01"},
			{Name: "test2", LastSync: time.Now(), Size: 2000, LastUpdated: "2023-05-02"},
		},
	}
	data, err := yaml.Marshal(mockInfo)
	assert.NoError(t, err)
	err = os.WriteFile(filepath.Join(tempDir, "sync_info.yaml"), data, 0644)
	assert.NoError(t, err)

	info, err = Indices()
	assert.NoError(t, err)
	assert.Len(t, info.Indices, 2)
	assert.Equal(t, "test1", info.Indices[0].Name)
	assert.Equal(t, "test2", info.Indices[1].Name)
}

func TestInfoFile_IndexExists(t *testing.T) {
	info := InfoFile{
		Indices: []IndexInfo{
			{Name: "test1"},
			{Name: "test2"},
		},
	}

	assert.True(t, info.IndexExists("test1"))
	assert.True(t, info.IndexExists("test2"))
	assert.False(t, info.IndexExists("test3"))
}

// TestIndicesSync is not included as it requires mocking external API calls.
// Consider writing an integration test for IndicesSync or mocking the session.Connect function.

func TestInfoFile_GetIndex(t *testing.T) {
	info := InfoFile{
		Indices: []IndexInfo{
			{Name: "test1", Size: 1000},
			{Name: "test2", Size: 2000},
		},
	}

	index := info.GetIndex("test1")
	assert.NotNil(t, index)
	assert.Equal(t, "test1", index.Name)
	assert.Equal(t, uint64(1000), index.Size)

	index = info.GetIndex("test2")
	assert.NotNil(t, index)
	assert.Equal(t, "test2", index.Name)
	assert.Equal(t, uint64(2000), index.Size)

	index = info.GetIndex("test3")
	assert.Nil(t, index)
}

func TestTaskDownloadDirectoryCreation(t *testing.T) {
	tempDir := t.TempDir()

	// Test nested directory path creation
	nestedPath := filepath.Join(tempDir, "deeply", "nested", "path", "file.zip")

	// Simulate the directory creation logic from taskDownload (lines 50-54)
	err := os.MkdirAll(filepath.Dir(nestedPath), 0755)
	assert.NoError(t, err, "should create nested directories without error")

	// Verify the directory structure was created
	dirPath := filepath.Dir(nestedPath)
	info, err := os.Stat(dirPath)
	assert.NoError(t, err, "directory should exist")
	assert.True(t, info.IsDir(), "should be a directory")

	// Test that creating a file works after directory creation
	file, err := os.Create(nestedPath)
	assert.NoError(t, err, "should be able to create file in nested path")
	if file != nil {
		err = file.Close()
		assert.NoError(t, err, "should close file without error")
	}

	// Verify file was created
	_, err = os.Stat(nestedPath)
	assert.NoError(t, err, "file should exist after creation")
}

func TestTaskDownloadDirectoryCreationWithExistingPath(t *testing.T) {
	tempDir := t.TempDir()

	// Create a directory path
	existingPath := filepath.Join(tempDir, "existing", "path")
	err := os.MkdirAll(existingPath, 0755)
	assert.NoError(t, err)

	// Test that MkdirAll is idempotent (lines 50-54 in tasks.go)
	filePath := filepath.Join(existingPath, "file.zip")
	err = os.MkdirAll(filepath.Dir(filePath), 0755)
	assert.NoError(t, err, "MkdirAll should succeed on existing directory")

	// Verify directory still exists with correct permissions
	info, err := os.Stat(existingPath)
	assert.NoError(t, err)
	assert.True(t, info.IsDir())
}

// TestIndexInfo_Outdated covers the re-import trigger: an index imported
// before its table layout changed must be rebuilt on the next sync even when
// the upstream backup has not moved, and other indices must be left alone.
func TestIndexInfo_Outdated(t *testing.T) {
	assert.True(t, (&IndexInfo{Name: "npm"}).Outdated(), "npm synced before schema versions were recorded")
	assert.True(t, (&IndexInfo{Name: "alpine-purls"}).Outdated())
	assert.True(t, (&IndexInfo{Name: "npm", SchemaVersion: 1}).Outdated(), "npm synced before research_attributes was kept")
	assert.False(t, (&IndexInfo{Name: "npm", SchemaVersion: 2}).Outdated())
	assert.False(t, (&IndexInfo{Name: "vulncheck-kev"}).Outdated(), "layout unchanged, no rebuild")
	assert.False(t, (&IndexInfo{Name: "vulncheck-nvd2"}).Outdated(), "layout unchanged, no rebuild")
}

// TestDownloadBackup covers the checks on a downloaded backup: it is kept only
// when complete and, where the API supplies one, matching its sha256.
func TestDownloadBackup(t *testing.T) {
	payload := []byte("backup contents")
	sum := sha256.Sum256(payload)
	goodSum := hex.EncodeToString(sum[:])

	serve := func(t *testing.T, handler http.HandlerFunc) string {
		srv := httptest.NewServer(handler)
		t.Cleanup(srv.Close)
		return srv.URL
	}
	full := func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(payload) }

	tests := []struct {
		name        string
		handler     http.HandlerFunc
		expectedSum string
		wantErr     string
	}{
		{"matching checksum", full, goodSum, ""},
		{"checksum in upper case", full, strings.ToUpper(goodSum), ""},
		{"no checksum supplied", full, "", ""},
		{"checksum mismatch", full, strings.Repeat("0", 64), "checksum mismatch"},
		{"truncated transfer", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", strconv.Itoa(len(payload)*2))
			_, _ = w.Write(payload)
		}, goodSum, "error during download"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "backup.zip")
			size, err := downloadBackup(context.Background(), serve(t, tt.handler), filename, tt.expectedSum, func(int) {})

			_, statErr := os.Stat(filename)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				assert.Equal(t, int64(len(payload)), size)
				assert.NoError(t, statErr, "a verified download is kept")
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
			assert.True(t, os.IsNotExist(statErr), "a bad download is deleted")
		})
	}
}
