package db

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestImportIndexBufferOverflow guards against silent truncation when a record
// in a line-by-line index exceeds the scanner buffer. Pre-fix, bufio.Scanner's
// 256KB ceiling stopped at the first oversized line and the rest of the file
// was lost without an error - the symptom that caused #2580 (cpecve missing
// ~50k of its ~1.6M records, including every linux_kernel 5.15.* row).
func TestImportIndexBufferOverflow(t *testing.T) {
	// Build a CVE list big enough that the encoded line clears 256KB.
	// At ~14 bytes per CVE this gives ~400KB, well over the old ceiling.
	largeCves := make([]string, 30_000)
	for i := range largeCves {
		largeCves[i] = fmt.Sprintf("CVE-2099-%05d", i)
	}
	cvesJSON, err := json.Marshal(largeCves)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	records := []string{
		// Small record - imports trivially.
		`{"part":"a","vendor":"first","product":"p","version":"1.0","cves":["CVE-A"]}`,
		// Oversized record - mimics the cpecve rows that broke the old import.
		fmt.Sprintf(`{"part":"o","vendor":"jumbo","product":"big","version":"5.15.201","cves":%s}`, string(cvesJSON)),
		// Small record AFTER the big one - this is the proof. Pre-fix the
		// scanner stopped on the previous line and never reached this one.
		`{"part":"a","vendor":"after","product":"tail","version":"3.0","cves":["CVE-Z"]}`,
	}

	backup := writeIndex(t, "cpecve", strings.Join(records, "\n")+"\n")

	if _, err := ImportIndex(backup, "cpecve", func(int) {}); err != nil {
		t.Fatalf("ImportIndex: %v", err)
	}

	// All three vendors must be present. Pre-fix only "first" would survive.
	for _, vendor := range []string{"first", "jumbo", "after"} {
		var c int
		if err := testDB.QueryRow(`SELECT COUNT(*) FROM cpecve WHERE vendor = ?`, vendor).Scan(&c); err != nil {
			t.Fatalf("count %q: %v", vendor, err)
		}
		if c != 1 {
			t.Errorf("vendor %q: expected 1 row, got %d (pre-fix the tail-of-file records were silently dropped)", vendor, c)
		}
	}

	// And the oversized row's CVE array must be intact end-to-end - not
	// truncated, not encoded as the wrong shape.
	var storedCves string
	if err := testDB.QueryRow(`SELECT cves FROM cpecve WHERE vendor = 'jumbo'`).Scan(&storedCves); err != nil {
		t.Fatalf("read jumbo cves: %v", err)
	}
	if !strings.Contains(storedCves, "CVE-2099-29999") {
		t.Errorf("oversized row's last CVE missing - was the value truncated? len=%d", len(storedCves))
	}
}

// writeIndex writes NDJSON records into a backup zip, as `offline sync`
// downloads them, and returns its path.
// The basename decides the schema: "osv" has none, so it gets the fallback
// single-"data"-column table.
func writeIndex(t *testing.T, index, contents string) string {
	t.Helper()
	return writeBackup(t, index, map[string]string{index + ".json": contents})
}

// writeBackup writes a backup zip holding files, named as in the archive.
func writeBackup(t *testing.T, index string, files map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), index+".zip")
	out, err := os.Create(path)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	archive := zip.NewWriter(out)
	for name, contents := range files {
		w, err := archive.Create(name)
		if err != nil {
			t.Fatalf("add %s: %v", name, err)
		}
		if _, err := w.Write([]byte(contents)); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	if err := out.Close(); err != nil {
		t.Fatalf("close file: %v", err)
	}
	t.Cleanup(func() {
		_, _ = testDB.Exec(fmt.Sprintf(`DROP TABLE IF EXISTS %q`, strings.ReplaceAll(index, "-", "_")))
	})
	return path
}

func fallbackRecord(t *testing.T, id string, padBytes int) string {
	t.Helper()
	b, err := json.Marshal(map[string]string{"id": id, "pad": strings.Repeat("a", padBytes)})
	if err != nil {
		t.Fatalf("marshal %s: %v", id, err)
	}
	return string(b)
}

// TestImportIndexOversizedRecord covers records past the old 4MB scanner
// ceiling, which is what broke osv for #3628 (its largest record is ~19MB).
// ReadBytes has no ceiling, so the only limit left is SQLITE_MAX_LENGTH.
func TestImportIndexOversizedRecord(t *testing.T) {
	big := fallbackRecord(t, "big", 5_000_000) // comfortably over the old 4MB
	records := []string{
		fallbackRecord(t, "before", 10),
		big,
		// A record after the oversized one: pre-fix the scanner stopped on the
		// previous line and this was silently dropped.
		fallbackRecord(t, "after", 10),
	}
	backup := writeIndex(t, "osv", strings.Join(records, "\n")+"\n")

	if _, err := ImportIndex(backup, "osv", func(int) {}); err != nil {
		t.Fatalf("ImportIndex: %v", err)
	}

	var count int
	if err := testDB.QueryRow(`SELECT COUNT(*) FROM osv`).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != len(records) {
		t.Errorf("expected %d rows, got %d", len(records), count)
	}

	// The oversized record must be stored whole, not truncated.
	var stored int
	if err := testDB.QueryRow(
		`SELECT LENGTH(data) FROM osv WHERE json_extract(data,'$.id') = 'big'`).Scan(&stored); err != nil {
		t.Fatalf("read big record: %v", err)
	}
	if stored != len(big) {
		t.Errorf("oversized record truncated: stored %d bytes, wrote %d", stored, len(big))
	}
}

// TestImportIndexFallbackFlushesBatches guards the flush in the fallback fast
// path. It used to skip the batch-size check and accumulate the whole file,
// which cost 12GB of heap on osv.
func TestImportIndexFallbackFlushesBatches(t *testing.T) {
	const want = 1200 // crosses the 500-record flush threshold twice
	records := make([]string, want)
	for i := range records {
		records[i] = fallbackRecord(t, fmt.Sprintf("rec-%04d", i), 10)
	}
	backup := writeIndex(t, "osv", strings.Join(records, "\n")+"\n")

	// Each flush reports progress exactly once, so the callback count tells us
	// whether the import streamed or buffered the whole file. Row counts alone
	// cannot: the old code accumulated everything and flushed once at the end,
	// which is correct but is the 12GB-of-heap behaviour we are fixing.
	flushes := 0
	if _, err := ImportIndex(backup, "osv", func(int) { flushes++ }); err != nil {
		t.Fatalf("ImportIndex: %v", err)
	}

	var count int
	if err := testDB.QueryRow(`SELECT COUNT(*) FROM osv`).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != want {
		t.Errorf("expected %d rows, got %d - records lost across batch flushes", want, count)
	}
	if flushes < 2 {
		t.Errorf("got %d flush(es) for %d records: the fallback path is buffering the whole file instead of flushing every 500", flushes, want)
	}
}

// TestImportIndexLineEndings covers the framing cases ReadBytes has to handle:
// CRLF endings, blank lines, and a final record with no trailing newline.
// Blank lines are skipped rather than fatal, which is a deliberate relaxation:
// bufio.Scanner emitted an empty token and the import died with "invalid JSON".
func TestImportIndexLineEndings(t *testing.T) {
	contents := fallbackRecord(t, "crlf", 10) + "\r\n" +
		"\n" +
		fallbackRecord(t, "after-blank", 10) + "\n" +
		"\r\n" +
		fallbackRecord(t, "no-trailing-newline", 10) // deliberately unterminated
	backup := writeIndex(t, "osv", contents)

	if _, err := ImportIndex(backup, "osv", func(int) {}); err != nil {
		t.Fatalf("ImportIndex: %v", err)
	}

	for _, id := range []string{"crlf", "after-blank", "no-trailing-newline"} {
		var count int
		if err := testDB.QueryRow(
			`SELECT COUNT(*) FROM osv WHERE json_extract(data,'$.id') = ?`, id).Scan(&count); err != nil {
			t.Fatalf("count %q: %v", id, err)
		}
		if count != 1 {
			t.Errorf("record %q: expected 1 row, got %d", id, count)
		}
	}

	// Blank lines must not have produced rows of their own.
	var total int
	if err := testDB.QueryRow(`SELECT COUNT(*) FROM osv`).Scan(&total); err != nil {
		t.Fatalf("total: %v", err)
	}
	if total != 3 {
		t.Errorf("expected 3 rows, got %d - blank lines should be skipped", total)
	}
}

// TestImportIndexPurlPackages covers what a package-manager import keeps and
// how it is found again: rows are looked up through purl_key, a malicious
// package is kept even without a CVE, and a package with neither is dropped.
func TestImportIndexPurlPackages(t *testing.T) {
	records := []string{
		`{"name":"left-pad","version":"1.0.0","purl":["pkg:pub/left-pad@1.0.0"],"cves":["CVE-2099-0001"],` +
			`"vulnerabilities":[{"detection":"CVE-2099-0001","fixed_version":"1.0.1"}]}`,
		`{"name":"evil","version":"6.6.6","purl":["pkg:pub/evil@6.6.6"],"cves":[],"vulnerabilities":[],` +
			`"research_attributes":{"is_malicious":true,"malicious_source":"https://example.test/MAL-1.json"}}`,
		`{"name":"benign","version":"1.0.0","purl":["pkg:pub/benign@1.0.0"],"cves":[],"research_attributes":{"eol":true}}`,
	}
	backup := writeIndex(t, "pub", strings.Join(records, "\n")+"\n")

	if _, err := ImportIndex(backup, "pub", func(int) {}); err != nil {
		t.Fatalf("ImportIndex: %v", err)
	}

	var count int
	if err := testDB.QueryRow(`SELECT COUNT(*) FROM pub`).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 2 {
		t.Errorf("expected the vulnerable and malicious packages only, got %d rows", count)
	}

	// purl_key is the only index: purl is matched with LIKE '%...%', which
	// can't use one, so an index on it would only cost import time and disk.
	var indexes []string
	rows, err := testDB.Query(`SELECT name FROM sqlite_master WHERE type = 'index' AND tbl_name = 'pub' ORDER BY name`)
	if err != nil {
		t.Fatalf("list indexes: %v", err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan index: %v", err)
		}
		indexes = append(indexes, name)
	}
	_ = rows.Close()
	if want := []string{"idx_pub_purl_key"}; !reflect.DeepEqual(indexes, want) {
		t.Errorf("indexes: got %v, want %v", indexes, want)
	}

	var key string
	if err := testDB.QueryRow(`SELECT purl_key FROM pub WHERE name = 'left-pad'`).Scan(&key); err != nil {
		t.Fatalf("read purl_key: %v", err)
	}
	if key != "pkg:pub/left-pad" {
		t.Errorf("purl_key: got %q, want %q", key, "pkg:pub/left-pad")
	}

	// Mixed case too: the LIKE that purl_key narrows was always
	// case-insensitive, and the key must not change that.
	for _, p := range []string{"pkg:pub/left-pad@1.0.0", "pkg:pub/Left-Pad@1.0.0"} {
		results, _, err := PURLSearch("pub", mustParsePurl(p))
		if err != nil {
			t.Fatalf("PURLSearch %s: %v", p, err)
		}
		if len(results) != 1 || len(results[0].Vulnerabilities) != 1 || results[0].Malicious() {
			t.Errorf("%s: expected one non-malicious entry with one vulnerability, got %+v", p, results)
		}
	}

	results, _, err := PURLSearch("pub", mustParsePurl("pkg:pub/evil@6.6.6"))
	if err != nil {
		t.Fatalf("PURLSearch evil: %v", err)
	}
	if len(results) != 1 || !results[0].Malicious() {
		t.Fatalf("expected the malicious package to be found, got %+v", results)
	}
	if got := results[0].ResearchAttributes.MaliciousSource; got != "https://example.test/MAL-1.json" {
		t.Errorf("malicious source: got %q", got)
	}
}

// TestImportIndexFailureKeepsPreviousTable guards the staging-table swap. A
// sync that fails part way through used to leave a half-filled table behind,
// which scans then searched as though it were complete.
func TestImportIndexFailureKeepsPreviousTable(t *testing.T) {
	good := `{"name":"a","version":"1.0.0","purl":["pkg:pub/a@1.0.0"],"cves":["CVE-2099-0003"],` +
		`"vulnerabilities":[{"detection":"CVE-2099-0003","fixed_version":"2.0.0"}]}`

	if _, err := ImportIndex(writeIndex(t, "pub", good+"\n"), "pub", func(int) {}); err != nil {
		t.Fatalf("first ImportIndex: %v", err)
	}

	broken := writeIndex(t, "pub", good+"\n{not json\n")
	if _, err := ImportIndex(broken, "pub", func(int) {}); err == nil {
		t.Fatal("expected the broken import to fail")
	}

	var count int
	if err := testDB.QueryRow(`SELECT COUNT(*) FROM pub`).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Errorf("expected the previous import's single row to survive, got %d", count)
	}

	var staging int
	if err := testDB.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'pub__importing'`).Scan(&staging); err != nil {
		t.Fatalf("check staging: %v", err)
	}
	if staging != 0 {
		t.Error("the failed import left its staging table behind")
	}
}

// TestImportIndexNVD covers the nvd record shape: wrapped in "results", the
// description lifted out of descriptions[0], and JSON columns kept intact.
func TestImportIndexNVD(t *testing.T) {
	record := `{"results":[{"id":"CVE-2099-0002","published":"2099-01-02T03:04:05",` +
		`"descriptions":[{"lang":"en","value":"A & B <script>"}],` +
		`"metrics":{"cvssMetricV31":[{"cvssData":{"baseScore":9.8}}]},` +
		`"weaknesses":[{"source":"nvd@nist.gov","type":"Primary"}]}]}`
	backup := writeIndex(t, "vulncheck-nvd2", record+"\n")
	t.Cleanup(func() {
		_, _ = testDB.Exec(`DROP TABLE IF EXISTS vulncheck_nvd2`)
	})

	if _, err := ImportIndex(backup, "vulncheck-nvd2", func(int) {}); err != nil {
		t.Fatalf("ImportIndex: %v", err)
	}

	got, err := MetaByCVE("CVE-2099-0002")
	if err != nil {
		t.Fatalf("MetaByCVE: %v", err)
	}
	if got.Description != "A & B <script>" {
		t.Errorf("description: got %q", got.Description)
	}
	cve := got.Data[0]
	if cve.Published == nil || *cve.Published != "2099-01-02T03:04:05" {
		t.Errorf("published: got %v", cve.Published)
	}
	if cve.Metrics == nil || cve.Metrics.CvssMetricV31 == nil || len(*cve.Metrics.CvssMetricV31) != 1 {
		t.Errorf("metrics did not round-trip: %+v", cve.Metrics)
	}
	if cve.Weaknesses == nil || len(*cve.Weaknesses) != 1 {
		t.Errorf("weaknesses did not round-trip: %+v", cve.Weaknesses)
	}
}

// TestImportIndexFromArchive covers what is read from a backup zip: every
// JSON file at its top level, whether an array or NDJSON, and nothing else.
func TestImportIndexFromArchive(t *testing.T) {
	row := func(name string) string {
		return fmt.Sprintf(`{"name":%q,"version":"1.0.0","purl":["pkg:pub/%s@1.0.0"],"cves":["CVE-2099-0001"]}`, name, name)
	}
	array := "[" + row("a1") + "," + row("a2") + "]"
	ndjson := row("n1") + "\n" + row("n2") + "\n" + row("n3") + "\n"
	backup := writeBackup(t, "pub", map[string]string{
		"pub-1.json":        array,
		"pub-2.json":        ndjson,
		"README.txt":        "not data",
		"nested/pub-3.json": row("ignored"),
	})

	size, err := ImportIndex(backup, "pub", func(int) {})
	if err != nil {
		t.Fatalf("ImportIndex: %v", err)
	}
	if want := int64(len(array) + len(ndjson)); size != want {
		t.Errorf("size: got %d, want %d", size, want)
	}

	var count int
	if err := testDB.QueryRow(`SELECT COUNT(*) FROM pub`).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 5 {
		t.Errorf("expected 5 rows from the two top-level JSON files, got %d", count)
	}
}

// TestImportIndexEmptyArchive guards against a backup with no data replacing
// a good copy of the index with an empty table.
func TestImportIndexEmptyArchive(t *testing.T) {
	if _, err := ImportIndex(writeIndex(t, "osv", `{"id":"kept"}`+"\n"), "osv", func(int) {}); err != nil {
		t.Fatalf("first ImportIndex: %v", err)
	}

	empty := writeBackup(t, "osv", map[string]string{"README.txt": "no data"})
	if _, err := ImportIndex(empty, "osv", func(int) {}); err == nil {
		t.Fatal("expected an archive with no JSON files to fail")
	}

	var count int
	if err := testDB.QueryRow(`SELECT COUNT(*) FROM osv`).Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Errorf("expected the previous table to survive, got %d rows", count)
	}
}

// TestImportIndexFallbackArray covers an array-format file under the fallback
// schema, as vulncheck-kev's backup is. Each element used to be mapped onto
// the single "data" column by name, found no such field, and was skipped, so
// the sync succeeded with an empty table.
func TestImportIndexFallbackArray(t *testing.T) {
	backup := writeIndex(t, "osv", `[{"id":"k1","cveID":["CVE-2099-0001"]},{"id":"k2"}]`)

	if _, err := ImportIndex(backup, "osv", func(int) {}); err != nil {
		t.Fatalf("ImportIndex: %v", err)
	}

	var ids []string
	rows, err := testDB.Query(`SELECT json_extract(data, '$.id') FROM osv ORDER BY 1`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("scan: %v", err)
		}
		ids = append(ids, id)
	}
	_ = rows.Close()
	if want := []string{"k1", "k2"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("rows: got %v, want %v", ids, want)
	}
}
