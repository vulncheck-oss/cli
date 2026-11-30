package db

import (
	"archive/zip"
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/vulncheck-oss/cli/pkg/cmd/offline/packages"
	"github.com/vulncheck-oss/cli/pkg/sdk"
)

const maxInsertSize int64 = 25_000_000 // 25MB - Conservative but performant
const maxSQLiteVariables = 900         // Slightly below limit of 999 to be safe

// Starting read buffer for line-by-line imports. ReadBytes grows past this
// as needed, so no record size can truncate or fail an import.
const readerBufSize = 256 * 1024

// How far decompression may run ahead of parsing: prefetchDepth chunks of
// prefetchChunkSize bytes.
const (
	prefetchChunkSize = 1 << 20
	prefetchDepth     = 8
)

// ImportIndex loads the JSON files in a downloaded backup zip into the table
// for index, reading them straight out of the archive rather than extracting
// them to disk first. It returns the uncompressed size of the data imported.
func ImportIndex(zipPath string, index string, progressCallback func(int)) (int64, error) {
	db, err := DB()
	if err != nil {
		return 0, err
	}

	// Get schema for this index type
	indexName := packages.IndexFromName(index)
	schema := GetSchema(indexName)
	if schema == nil {
		return 0, fmt.Errorf("no schema found for index %s", indexName)
	}

	archive, err := zip.OpenReader(zipPath)
	if err != nil {
		return 0, fmt.Errorf("failed to open backup %s: %w", zipPath, err)
	}
	defer func() { _ = archive.Close() }()

	// Convert table name to use underscores instead of hyphens
	tableName := strings.ReplaceAll(indexName, "-", "_")

	// Build into a staging table and only swap it in once it is complete. A
	// sync that fails part way through then leaves the previous copy of the
	// index in place, rather than a half-filled table that scans would trust.
	stagingName := tableName + "__importing"
	if _, err := db.Exec(fmt.Sprintf(`DROP TABLE IF EXISTS "%s"`, stagingName)); err != nil {
		return 0, fmt.Errorf("failed to drop leftover staging table: %w", err)
	}

	// Create table with schema
	cols := make([]string, len(schema.Columns))
	for i, col := range schema.Columns {
		def := fmt.Sprintf(`"%s" %s`, col.Name, col.Type)
		if col.NotNull {
			def += " NOT NULL"
		}
		cols[i] = def
	}
	createTableSQL := fmt.Sprintf(`CREATE TABLE "%s" (%s`, stagingName, strings.Join(cols, ", "))

	if indexName == "golang" {
		createTableSQL += `, UNIQUE("name", "version")`
	}

	createTableSQL += ")"

	if _, err := db.Exec(createTableSQL); err != nil {
		return 0, fmt.Errorf("failed to create table: %w", err)
	}

	swapped := false
	defer func() {
		if !swapped {
			_, _ = db.Exec(fmt.Sprintf(`DROP TABLE IF EXISTS "%s"`, stagingName))
		}
	}()

	// The JSON files at the top of the archive, as an extracted backup's
	// *.json used to be found.
	var files []*zip.File
	for _, f := range archive.File {
		if !strings.Contains(f.Name, "/") && strings.HasSuffix(f.Name, ".json") {
			files = append(files, f)
		}
	}
	// Swapping in an empty table would discard a good copy for no data.
	if len(files) == 0 {
		return 0, fmt.Errorf("backup %s contains no JSON files", zipPath)
	}

	// Prepare base insert statement
	colNames := make([]string, len(schema.Columns))
	placeholders := make([]string, len(schema.Columns))
	for i, col := range schema.Columns {
		colNames[i] = fmt.Sprintf(`"%s"`, col.Name)
		placeholders[i] = "?"
	}

	var baseInsertSQL string

	if indexName == "golang" {
		baseInsertSQL = fmt.Sprintf(`INSERT OR REPLACE INTO "%s" (%s) VALUES`,
			stagingName, strings.Join(colNames, ","))
	} else {
		baseInsertSQL = fmt.Sprintf(`INSERT INTO "%s" (%s) VALUES`,
			stagingName, strings.Join(colNames, ","))
	}

	totalSize := int64(0)
	for _, f := range files {
		totalSize += int64(f.UncompressedSize64)
	}

	// Define a consistent progress tracking function
	processedSize := int64(0)
	updateProgress := func(size int64) {
		processedSize += size
		if totalSize > 0 {
			progress := int(float64(processedSize) / float64(totalSize) * 100)
			// Ensure progress doesn't exceed 100%
			if progress > 100 {
				progress = 100
			}
			progressCallback(progress)
		}
	}

	// Process each file
	for _, file := range files {
		if err := importZipEntry(db, file, schema, baseInsertSQL, maxInsertSize, updateProgress); err != nil {
			return 0, fmt.Errorf("failed to import file %s: %w", file.Name, err)
		}
	}

	if err := swapInTable(db, stagingName, tableName, schema); err != nil {
		return 0, err
	}
	swapped = true
	return totalSize, nil
}

// swapInTable replaces tableName with the fully imported staging table and
// builds its indexes, all in one transaction.
func swapInTable(db *sql.DB, stagingName, tableName string, schema *Schema) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if _, err := tx.Exec(fmt.Sprintf(`DROP TABLE IF EXISTS "%s"`, tableName)); err != nil {
		return fmt.Errorf("failed to drop existing table: %w", err)
	}
	if _, err := tx.Exec(fmt.Sprintf(`ALTER TABLE "%s" RENAME TO "%s"`, stagingName, tableName)); err != nil {
		return fmt.Errorf("failed to rename staging table: %w", err)
	}

	// Indexes are built after the rows are in, which is far quicker than
	// maintaining them during the import.
	for _, col := range schema.Columns {
		if col.Index {
			indexSQL := fmt.Sprintf(`CREATE INDEX "idx_%s_%s" ON "%s"("%s")`, tableName, col.Name, tableName, col.Name)
			if _, err := tx.Exec(indexSQL); err != nil {
				return fmt.Errorf("failed to create index: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	forgetLayout(tableName)
	return nil
}

func importZipEntry(db *sql.DB, entry *zip.File, schema *Schema, baseInsertSQL string, maxSize int64, progressFn func(int64)) error {
	file, err := entry.Open()
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()

	// Decompress on another goroutine so it overlaps with parsing. Deferred
	// after file.Close, so it runs first and stops reading file before then.
	prefetch := newPrefetchReader(file, prefetchChunkSize, prefetchDepth)
	defer prefetch.Close()

	reader := bufio.NewReaderSize(prefetch, readerBufSize)

	// The first character tells an array of objects from NDJSON.
	firstByte, err := reader.Peek(1)
	if err != nil {
		return fmt.Errorf("failed to read first byte: %w", err)
	}
	isArray := firstByte[0] == '['

	var batch [][]interface{}
	var batchSize int64

	// Shared by both readers: queue a row and flush every 500 rows or maxSize
	// bytes, whichever comes first.
	add := func(values []interface{}, size int64) error {
		batch = append(batch, values)
		batchSize += size
		if batchSize >= maxSize || len(batch) >= 500 {
			if err := executeBatch(db, baseInsertSQL, batch); err != nil {
				return err
			}
			progressFn(batchSize)
			batch = batch[:0]
			batchSize = 0
		}
		return nil
	}

	if isArray {
		// Handle array of objects
		decoder := json.NewDecoder(reader)
		// Read opening bracket
		_, err := decoder.Token()
		if err != nil {
			return fmt.Errorf("failed to read array start: %w", err)
		}

		// Read array elements
		for decoder.More() {
			var raw json.RawMessage
			if err := decoder.Decode(&raw); err != nil {
				return fmt.Errorf("failed to decode JSON object: %w", err)
			}

			// As in the line-by-line fast path below, the fallback schema stores
			// each element whole. Mapping it onto columns instead looked for a
			// "data" field, so every row of an array file such as
			// vulncheck-kev's was skipped.
			if isFallback(schema) {
				if err := add([]interface{}{string(raw)}, int64(len(raw))); err != nil {
					return err
				}
				continue
			}

			var entry map[string]json.RawMessage
			if err := json.Unmarshal(raw, &entry); err != nil {
				return fmt.Errorf("failed to decode JSON object: %w", err)
			}
			if values, err := processEntry(entry, schema); err == nil {
				if err := add(values, int64(len(raw))); err != nil {
					return err
				}
			}
		}
	} else {
		// Line-by-line processing. ReadBytes grows to fit the record.

		for {
			// ReadBytes returns the final line and io.EOF together, so check for
			// real errors first and handle EOF after the line is processed.
			line, readErr := reader.ReadBytes('\n')
			if readErr != nil && !errors.Is(readErr, io.EOF) {
				return fmt.Errorf("failed to read %s: %w", entry.Name, readErr)
			}

			line = bytes.TrimRight(line, "\r\n")
			if len(line) > 0 {
				// Fast path for fallback schema
				if isFallback(schema) {
					if !json.Valid(line) {
						return fmt.Errorf("invalid JSON")
					}
					if err := add([]interface{}{string(line)}, int64(len(line))); err != nil {
						return err
					}
				} else {
					var entry map[string]json.RawMessage
					if err := json.Unmarshal(line, &entry); err != nil {
						return fmt.Errorf("failed to unmarshal JSON: %w", err)
					}

					if values, err := processEntry(entry, schema); err == nil {
						if err := add(values, int64(len(line))); err != nil {
							return err
						}
					}
				}
			}

			if errors.Is(readErr, io.EOF) {
				break
			}
		}
	}

	// Process remaining batch
	if len(batch) > 0 {
		if err := executeBatch(db, baseInsertSQL, batch); err != nil {
			return err
		}
		progressFn(batchSize)
	}

	return nil
}

var errSkipEntry = errors.New("skip entry")

// processEntry maps one record onto the schema's columns. Values are kept as
// raw JSON so JSON columns are stored exactly as they arrived, without a
// decode and re-encode; only scalar columns are decoded.
func processEntry(entry map[string]json.RawMessage, schema *Schema) ([]interface{}, error) {
	// Handle Results wrapper if schema requires it
	if schema.Results {
		var results []map[string]json.RawMessage
		if raw, ok := entry["results"]; ok && json.Unmarshal(raw, &results) == nil && len(results) > 0 && results[0] != nil {
			entry = results[0]
		}
	}

	// Package-manager indices only keep packages worth reporting: those with
	// CVEs, and malicious ones, which rarely have a CVE at all.
	if schema.Name == "purl PM" && !hasElements(entry["cves"]) && !isMalicious(entry["research_attributes"]) {
		return nil, errSkipEntry
	}

	values := make([]interface{}, len(schema.Columns))

	for i, col := range schema.Columns {
		if col.Name == purlKeyColumn {
			values[i] = purlKeyFromJSON(entry["purl"])
			continue
		}

		// for nvd indices, lets store description from descriptions, entry.descriptions[0].value
		if schema.Name == "nvd" && col.Name == "description" {
			if value, ok := firstDescription(entry["descriptions"]); ok {
				values[i] = value
				continue
			}
		}

		raw, exists := entry[col.Name]
		if !exists {
			if col.NotNull {
				return nil, fmt.Errorf("missing required field %s", col.Name)
			}
			values[i] = nil
			continue
		}

		if col.IsJSON && col.Name != "description" {
			values[i] = string(raw)
			continue
		}

		var val interface{}
		if err := json.Unmarshal(raw, &val); err != nil {
			return nil, fmt.Errorf("failed to decode field %s: %w", col.Name, err)
		}

		// Process the version field to extract base version
		if col.Name == "version" {
			if versionStr, ok := val.(string); ok {
				// Extract base version (part before first hyphen)
				parts := strings.Split(versionStr, "-")
				val = parts[0]
			}
		}

		values[i] = val
	}

	return values, nil
}

// hasElements reports whether raw is a non-empty JSON array.
func hasElements(raw json.RawMessage) bool {
	var arr []json.RawMessage
	return json.Unmarshal(raw, &arr) == nil && len(arr) > 0
}

func isMalicious(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	var attrs sdk.PurlResearchAttributes
	return json.Unmarshal(raw, &attrs) == nil && attrs.IsMalicious
}

func firstDescription(raw json.RawMessage) (string, bool) {
	var descriptions []struct {
		Value *string `json:"value"`
	}
	if json.Unmarshal(raw, &descriptions) != nil || len(descriptions) == 0 || descriptions[0].Value == nil {
		return "", false
	}
	return *descriptions[0].Value, true
}

// isFallback reports whether schema stores each record whole in one data column.
func isFallback(schema *Schema) bool {
	return len(schema.Columns) == 1 && schema.Columns[0].Name == "data"
}

func executeBatch(db *sql.DB, baseSQL string, batch [][]interface{}) error {
	if len(batch) == 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func(tx *sql.Tx) {
		_ = tx.Rollback()
	}(tx)

	varsPerRow := len(batch[0])
	maxRowsPerBatch := maxSQLiteVariables / varsPerRow

	for i := 0; i < len(batch); i += maxRowsPerBatch {
		end := i + maxRowsPerBatch
		if end > len(batch) {
			end = len(batch)
		}
		subBatch := batch[i:end]

		// Build VALUES clause and args
		values := make([]string, len(subBatch))
		args := make([]interface{}, 0, len(subBatch)*len(batch[0]))
		placeholder := "(" + strings.Repeat("?,", len(batch[0])-1) + "?)"

		for j, row := range subBatch {
			values[j] = placeholder
			args = append(args, row...)
		}

		// Execute batch insert
		query := baseSQL + " " + strings.Join(values, ",")
		_, err = tx.Exec(query, args...)
		if err != nil {
			return fmt.Errorf("failed to execute batch: %w", err)
		}
	}

	return tx.Commit()
}
