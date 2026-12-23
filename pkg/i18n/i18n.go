package i18n

import "github.com/MakeNowJust/heredoc/v2"

type Copy struct {
	AboutInfo       string
	InteractiveOnly string
	RootLong        string

	AuthShort                   string
	AuthStatusShort             string
	AuthStatusLong              string
	AuthLoginShort              string
	AuthLoginLong               string
	AuthLoginExample            string
	AuthLoginErrorCI            string
	AuthLogoutShort             string
	AuthLogoutTokenRemoved      string
	AuthLogoutErrorFailed       string
	AuthLogoutErrorInvalidToken string

	OfflineStatusShort string
	OfflineStatusLong  string

	AuthLoginToken string
	AuthLoginWeb   string

	FlagSaveResults      string
	FlagOutputJson       string
	FlagSpecifyFile      string
	FlagSpecifySbomFile  string
	FlagSpecifySbomInput string
	FlagSpecifySbomOnly  string
	FlagIncludeCpes      string
	FlagEnrich           string
	FlagListView         string
	SavingResultsStart   string
	SavingResultsEnd     string

	TokenShort string

	ListTokensShort string
	ListTokensFull  string

	BrowseTokensShort string
	BrowseTokens      string

	CreateTokenShort         string
	CreateTokenLabelRequired string
	CreateTokenSuccess       string

	RemoveTokenShort      string
	RemoveTokenSuccess    string
	RemoveTokenIDRequired string

	IndicesShort string

	ListIndicesShort  string
	ListIndicesSearch string
	ListIndicesFull   string

	BrowseIndicesShort  string
	BrowseIndicesSearch string
	BrowseIndicesFull   string

	IndexShort            string
	IndexListShort        string
	IndexBrowseShort      string
	IndexErrorRequired    string
	IndexFlagFullResponse string

	AdvisoryShort       string
	AdvisoryFeedsShort  string
	AdvisoryFeedsSearch string
	AdvisoryFeedsFull   string
	AdvisoryListShort   string
	AdvisoryBrowseShort string
	AdvisoryFound       string

	NvdShort            string
	NvdCvesShort        string
	NvdCveHistoryShort  string
	NvdCpesShort        string
	NvdCpeMatchShort    string
	NvdSourceShort      string
	NvdFound            string
	NvdNextCursor       string
	NvdFlagFullResponse string

	PackageIntelVulnerabilitiesShort       string
	PackageIntelVulnerabilityPackagesShort string
	PackageIntelVulnerabilityPackagesLong  string
	PackageIntelFound                      string
	PackageIntelFoundAll                   string
	PackageIntelNextCursor                 string
	PackageIntelCoverage                   string
	PackageIntelNotCovered                 string
	PackageIntelFlagEcosystem              string
	PackageIntelFlagStatus                 string
	PackageIntelFlagRelease                string
	PackageIntelFlagBinary                 string
	PackageIntelFlagEntitlements           string
	PackageIntelWalkStopped                string
	PackageIntelFlagLimit                  string
	PackageIntelFlagCursor                 string
	PackageIntelFlagAll                    string
	PackageIntelFlagFullResponse           string
	PackageIntelHintRoleRequired           string

	PackageIntelEcosystemsShort         string
	PackageIntelEcosystemsListShort     string
	PackageIntelEcosystemsGetShort      string
	PackageIntelEcosystemsPackagesShort string
	PackageIntelEcosystemsBackupShort   string
	PackageIntelEcosystemsBackupLong    string
	PackageIntelPackagesShort           string
	PackageIntelPackagesGetShort        string
	PackageIntelPackagesGetLong         string
	PackageIntelPackagesBatchShort      string
	PackageIntelPackagesBatchLong       string
	PackageIntelFilesShort              string
	PackageIntelFilesGetShort           string
	PackageIntelFilesGetLong            string
	PackageIntelFilesBatchShort         string

	PackageIntelEcosystemsFound   string
	PackageIntelVersionsFound     string
	PackageIntelFilesFound        string
	PackageIntelFilesFoundAll     string
	PackageIntelMatch             string
	PackageIntelUndecided         string
	PackageIntelUndetermined      string
	PackageIntelBatchSkipped      string
	PackageIntelBatchUndetermined string
	PackageIntelBackupDownloaded  string
	PackageIntelBackupUnavailable string
	PackageIntelBackupNotFound    string
	PackageIntelBackupListHint    string
	PackageIntelReputation        string
	PackageIntelBatchMatched      string
	PackageIntelBatchUnmatched    string
	PackageIntelBackupFile        string
	PackageIntelBackupNoSHA256    string
	PackageIntelBackupComplete    string

	PackageIntelFlagKind          string
	PackageIntelFlagName          string
	PackageIntelFlagNamespace     string
	PackageIntelFlagBrowseCVE     string
	PackageIntelFlagArch          string
	PackageIntelFlagUpdatedSince  string
	PackageIntelFlagAlgorithm     string
	PackageIntelFlagPackageType   string
	PackageIntelFlagFromFile      string
	PackageIntelFlagHash          string
	PackageIntelFlagPurl          string
	PackageIntelFlagFilesCVE      string
	PackageIntelFlagFileEcosystem string
	PackageIntelFlagTier          string
	PackageIntelFlagDir           string
	PackageIntelFlagURLs          string

	BackupShort            string
	BackupLong             string
	BackupListShort        string
	BackupListFull         string
	BackupUrlShort         string
	BackupDownloadShort    string
	BackupDownloadInfo     string
	BackupDownloadProgress string
	BackupDownloadComplete string

	BackupAdvisoryShort         string
	BackupAdvisoryOverwrite     string
	BackupAdvisoryListShort     string
	BackupAdvisoryListFull      string
	BackupAdvisoryUrlShort      string
	BackupAdvisoryDownloadShort string
	BackupAdvisoryDownloadInfo  string
	BackupAdvisoryErrorRequired string
	BackupAdvisoryUnavailable   string

	BackupAdvisoryPackageBackup     string
	BackupAdvisoryPackageBackupHint string

	CpeShort               string
	CpeExample             string
	CpeNoCves              string
	CpeCvesFound           string
	CpeErrorSchemeRequired string

	PurlShort               string
	PurlExample             string
	PurlNoVulns             string
	PurlVulnFound           string
	PurlVulnsFound          string
	PurlErrorSchemeRequired string
	PurlMalicious           string

	RuleShort                 string
	RuleErrorRequired         string
	RuleExample               string
	RuleErrorRuleNameRequired string

	TagShort                string
	TagExample              string
	TagErrorTagNameRequired string

	PdnsShort                 string
	PdnsExample               string
	PdnsErrorListNameRequired string

	ScanShort                   string
	ScanExample                 string
	ScanErrorDirectoryRequired  string
	ScanSbomStart               string
	ScanSbomLoad                string
	ScanSbomEnd                 string
	ScanSbomLoaded              string
	ScanExtractPurlStart        string
	ScanExtractPurlEnd          string
	ScanScanPurlStart           string
	ScanScanPurlStartOffline    string
	ScanScanPurlProgress        string
	ScanScanPurlProgressOffline string
	ScanScanPurlEnd             string
	ScanScanPurlEndPartial      string
	ScanUnprocessed             string
	ScanUnprocessedMore         string
	ScanMalicious               string
	ScanScanPurlEndOffline      string
	ScanExtractCpeStart         string
	ScanExtractCpeEnd           string
	ScanScanCpeStartOffline     string
	ScanScanCpeProgressOffline  string
	ScanScanCpeEndOffline       string

	ScanVulnMetaStart string
	ScanVulnMetaEnd   string

	ScanVulnOfflineMetaStart string
	ScanVulnOfflineMetaEnd   string

	ScanVulnOfflineMetaUnavailable string

	ScanNoCvesFound string
	ScanBenchmark   string

	UpgradeShort string
	UpgradeLong  string

	UpgradeLatestShort string
	UpgradeLatestLong  string

	UpgradeStatusShort string
	UpgradeStatusLong  string

	ErrorNoToken      string
	ErrorUnauthorized string
}

var C Copy

var En = Copy{
	AboutInfo: heredoc.Doc(`
					The VulnCheck CLI is a command-line interface for the VulnCheck API
					For more information on our products, please visit https://vulncheck.com
					For API Documentation, please visit https://docs.vulncheck.com
	`),
	InteractiveOnly: "This command is interactive and cannot run in a CI environment, please try %s instead",
	RootLong:        "Work seamlessly with the VulnCheck API.",

	AuthShort:       "Authenticate vulncheck with the VulnCheck portal",
	AuthStatusShort: "Check authentication status",
	AuthStatusLong:  "Check if you're currently authenticated and if so, display the account information",
	AuthLoginShort:  "Authenticate with the VulnCheck portal",
	AuthLoginLong: heredoc.Docf(`
			Authenticate with a VulnCheck account.

			The default authentication mode is a web-based browser flow.

			Alternatively, use %[1]stoken%[1]s to specify an issued token directly.

			Alternatively, vulncheck will use the authentication token found in the %[1]sVULNCHECK_API_TOKEN%[1]s environment variable.
			This method is most suitable for "headless" use of vulncheck such as in automation.
		`, "`"),
	AuthLoginExample: heredoc.Doc(`
			# Start interactive authentication
			$ vulncheck auth login

			# Authenticate with vulncheck.com by passing in a token
			$ vulncheck auth login token vulncheck_******************
	`),
	AuthLoginErrorCI: "This command is interactive and cannot be run in a CI environment, use the VULNCHECK_API_TOKEN environment variable instead",

	AuthLoginToken: "Connect a VulnCheck account using an authentication token",
	AuthLoginWeb:   "Log in with a VulnCheck account using a web browser",

	AuthLogoutShort:             "Invalidate and remove your current authentication token",
	AuthLogoutTokenRemoved:      "Token invalidated and removed",
	AuthLogoutErrorFailed:       "Failed to remove token",
	AuthLogoutErrorInvalidToken: "Token was invalid, removing from config",

	FlagSaveResults:      "Save Results as a file",
	FlagOutputJson:       "Output JSON Results",
	FlagSpecifyFile:      "Specify the file to save the results to",
	FlagSpecifySbomFile:  "Specify the file to save your SBOM scan to",
	FlagSpecifySbomInput: "Specify an existing SBOM file to scan instead of creating one from a folder",
	FlagSpecifySbomOnly:  "Do not run a scan and only create a SBOM file",
	FlagIncludeCpes:      "Include and Scan CPEs",
	FlagListView:         "basic (the default) or full; full adds each entry's description. Passed to the API as view",
	FlagEnrich:           "Enrich the generated SBOM with additional metadata from local and online sources (e.g. proxy.golang.org, Maven Central, NPM, PyPI). Comma-separated scopes; supported values: all, golang, java, javascript, python. Prefix with '-' to exclude (e.g. all,-java). Off by default; enabling adds runtime cost and requires network access. Cannot be combined with --offline or --sbom-input-file.",
	SavingResultsStart:   "Saving Results to %s",
	SavingResultsEnd:     "Results saved to %s",

	TokenShort: "Manage Tokens",

	ListTokensShort: "List tokens",
	ListTokensFull:  "Listing %d tokens",
	BrowseTokens:    "Browsing %d tokens, ESC or q to quit, c to create a token",

	BrowseTokensShort: "Browse tokens interactively",

	CreateTokenShort:         "Create a token",
	CreateTokenSuccess:       "Token %s created successfully: %s",
	CreateTokenLabelRequired: "Token Label missing or invalid",

	RemoveTokenShort:      "Remove a token",
	RemoveTokenSuccess:    "Token %s removed successfully",
	RemoveTokenIDRequired: "Token ID missing or invalid",

	IndicesShort: "View indices",

	ListIndicesShort:  "List indices",
	ListIndicesSearch: "Listing %d indices searching for \"%s\"",
	ListIndicesFull:   "Listing %d indices",

	BrowseIndicesShort:  "Browse indices",
	BrowseIndicesSearch: "Listing %d indices searching for \"%s\"",
	BrowseIndicesFull:   "Listing %d indices",

	IndexShort:            "Browse or list an index",
	IndexListShort:        "List documents of a specified index",
	IndexBrowseShort:      "Browse documents of an index interactively",
	IndexErrorRequired:    "index name is required",
	IndexFlagFullResponse: "Output full response",

	AdvisoryShort:       "Query advisories in CVE Record Format 5.2 (api /v4)",
	AdvisoryFeedsShort:  "List the advisory feeds available to filter by (GET /v4/advisory/list)",
	AdvisoryFeedsSearch: "Listing %d advisory feeds searching for \"%s\"",
	AdvisoryFeedsFull:   "Listing %d advisory feeds",
	AdvisoryListShort:   "List advisory records (GET /v4/advisory)",
	AdvisoryBrowseShort: "Browse advisory records interactively (GET /v4/advisory)",
	AdvisoryFound:       "%d of %d advisory records",

	NvdShort:            "Query the NVD API 2.0 compatible endpoints (api /rest/json)",
	NvdCvesShort:        "Search CVEs (GET /rest/json/cves/2.0)",
	NvdCveHistoryShort:  "Search CVE change history (GET /rest/json/cvehistory/2.0)",
	NvdCpesShort:        "Search the CPE dictionary (GET /rest/json/cpes/2.0)",
	NvdCpeMatchShort:    "Search CPE match criteria (GET /rest/json/cpematch/2.0)",
	NvdSourceShort:      "List data sources (GET /rest/json/source/2.0)",
	NvdFound:            "%d of %d results",
	NvdNextCursor:       "Next page: --cursor %s",
	NvdFlagFullResponse: "Output the full NVD response, including totalResults and nextCursor",

	PackageIntelVulnerabilitiesShort:       "Package Intelligence by vulnerability (api /v4/package/vulnerability)",
	PackageIntelVulnerabilityPackagesShort: "List packages affected by a CVE",
	PackageIntelVulnerabilityPackagesLong: heredoc.Doc(`
		List the packages a CVE affects, across distros and language ecosystems.

		One row per package and what the CVE states for it: status, fixed_version,
		affected_range and remediations. By default only affected and
		under_investigation rows are listed; --status all lists every status.

		GET /v4/package/vulnerability/{id}. Requires the Package Intelligence
		entitlement.
	`),
	PackageIntelFound:            "%d packages",
	PackageIntelFoundAll:         "%d packages across %d pages",
	PackageIntelNextCursor:       "Next page: --cursor %s",
	PackageIntelCoverage:         "Coverage: %d of %d ecosystems covered",
	PackageIntelNotCovered:       "Not covered: %s",
	PackageIntelFlagEcosystem:    "Only these ecosystems, by catalog id or alias (repeatable or comma-separated), e.g. maven,pypi,debian",
	PackageIntelFlagStatus:       "Statuses to list, comma-separated: affected, fixed, not_affected, under_investigation, or all (default affected,under_investigation)",
	PackageIntelFlagRelease:      "Distro release as GET /v4/package/ecosystem/{eco} lists it, e.g. 22.04, 9, leap-15.6 (distros only; never matches a language row)",
	PackageIntelFlagBinary:       "One row per binary package instead of per source package (distros only; language rows are unchanged)",
	PackageIntelFlagEntitlements: "Paid channels you install from, comma-separated, e.g. ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts; their fixes count toward fixed_version",
	PackageIntelWalkStopped:      "Stopped early: the API repeated a cursor or sent an empty page; the rest may be missing (next_cursor %s)",
	PackageIntelFlagLimit:        "Rows per page, 1 to 1000 (API default 100)",
	PackageIntelFlagCursor:       "Continue from a next_cursor value",
	PackageIntelFlagAll:          "Auto-paginate via next_cursor and emit a single combined data array",
	PackageIntelFlagFullResponse: "Output the full response envelope, including _meta.coverage and next_cursor",
	PackageIntelHintRoleRequired: "your token lacks the Package Intelligence entitlement, which comes with a Package Intelligence subscription or trial.",

	PackageIntelEcosystemsShort:         "Package Intelligence by ecosystem: catalog, packages and dataset",
	PackageIntelEcosystemsListShort:     "List the ecosystems Package Intelligence covers (GET /v4/package/ecosystem)",
	PackageIntelEcosystemsGetShort:      "Show one ecosystem by id or alias (GET /v4/package/ecosystem/{eco})",
	PackageIntelEcosystemsPackagesShort: "Page through one ecosystem's stored packages (GET /v4/package/list)",
	PackageIntelEcosystemsBackupShort:   "Download one ecosystem's dataset (GET /v4/backup/{eco}-packages)",
	PackageIntelEcosystemsBackupLong: heredoc.Doc(`
		Download one ecosystem's dataset, a single zip file, into --dir. The
		file keeps the name the signed URL gives it.

		Each run requests new signed URLs, which expire after 15 minutes,
		downloads the file and checks it against its sha256; a file that does
		not match fails the command and leaves any file already there
		unchanged. --urls prints the backup response, with its signed URLs,
		instead of downloading.

		The ecosystem may be an id or an alias such as rhel: GET
		/v4/package/ecosystem/{eco} resolves it to the catalog id the backup
		is named for, then GET /v4/backup/{id}-packages returns the URLs.
		Requires a Package Intelligence subscription or trial.
	`),
	PackageIntelPackagesShort:    "Package Intelligence by package (api /v4/package)",
	PackageIntelPackagesGetShort: "Look up one package version by purl or artifact hash",
	PackageIntelPackagesGetLong: heredoc.Doc(`
		Look up one package version by purl or by an artifact's checksum. An
		argument that starts with pkg: is a purl; anything else is a hash.

		An empty result is not always a clean one: when the API has no record
		for the version, it says the answer is not decided, and this command
		warns. By default only affected and under_investigation vulnerabilities
		are listed; --status all lists every status.

		GET /v4/package. Requires the Package Intelligence entitlement.
	`),
	PackageIntelPackagesBatchShort: "Look up many package versions by purl or artifact hash",
	PackageIntelPackagesBatchLong: heredoc.Doc(`
		Look up many package versions at once, from arguments, --from-file or
		stdin, one per line. An input that starts with pkg: is a purl; anything
		else is a hash. Inputs are sent 100 purls or 1,000 hashes per request.

		Output is the matched records; the count of unmatched inputs goes to
		stderr, and --full keeps _meta.unmatched. One purl the API cannot read,
		or one outside the covered ecosystems, fails its whole request.

		POST /v4/package/batch. Requires the Package Intelligence
		entitlement.
	`),
	PackageIntelFilesShort:    "Package Intelligence by file (api /v4/package/file)",
	PackageIntelFilesGetShort: "Look up vulnerable files by hash, by package or by CVE",
	PackageIntelFilesGetLong: heredoc.Doc(`
		Look up vulnerable files in one of three ways:

		  --hash   the package versions that ship this file
		  --purl   every vulnerable file in this package version
		  --cve    every file that evidences this CVE, a page at a time

		--cve with --hash or --purl keeps only the matches that name the CVE.
		--cursor, --limit and --all apply to --cve alone.

		GET /v4/package/file. Requires the Package Intelligence entitlement.
	`),
	PackageIntelFilesBatchShort: "Look up many file hashes, 1,000 per request",

	PackageIntelEcosystemsFound:   "%d ecosystems",
	PackageIntelVersionsFound:     "%d package versions",
	PackageIntelFilesFound:        "%d files",
	PackageIntelFilesFoundAll:     "%d files across %d pages",
	PackageIntelMatch:             "Match: %s",
	PackageIntelUndetermined:      "Undetermined, never clean: %s",
	PackageIntelBatchSkipped:      "Not sent, %d purls whose type no ecosystem covers (counted unmatched): %s",
	PackageIntelBatchUndetermined: "%s: undetermined, never clean: %s",
	PackageIntelBackupDownloaded:  "Downloaded %s; it was not checked",
	PackageIntelBackupUnavailable: "%s has no published backup yet",
	PackageIntelBackupNotFound:    "%s has no backup: GET /v4/backup/%s is not found",
	PackageIntelBackupListHint:    "vulncheck ecosystems list shows the ecosystems; one whose features.browse is false has no backup.",
	PackageIntelUndecided:         "Not decided (match: %s): no record answers for this version, so an empty result does not mean it is clean",
	PackageIntelReputation:        "%s is flagged %s by %s",
	PackageIntelBatchMatched:      "%d of %d inputs matched",
	PackageIntelBatchUnmatched:    "%d inputs unmatched; --full lists them in _meta.unmatched",
	PackageIntelBackupFile:        "Downloading %s to %s",
	PackageIntelBackupNoSHA256:    "%s: the API gave no sha256, so it was not checked",
	PackageIntelBackupComplete:    "Downloaded and checked %s",

	PackageIntelFlagKind:          "Only this kind: language or os",
	PackageIntelFlagName:          "Only packages with this name",
	PackageIntelFlagNamespace:     "Only packages in this namespace",
	PackageIntelFlagBrowseCVE:     "Only packages a CVE affects, e.g. CVE-2021-44228",
	PackageIntelFlagArch:          "Distro architecture, e.g. amd64, x86_64 (distros only)",
	PackageIntelFlagUpdatedSince:  "Only packages updated since this RFC 3339 time, e.g. 2026-12-01T00:00:00Z",
	PackageIntelFlagAlgorithm:     "Hash algorithm when the length is ambiguous: md5, sha1, sha256, sha512 or blake2b-256",
	PackageIntelFlagPackageType:   "source or binary (distros only)",
	PackageIntelFlagFromFile:      "Read inputs from a file, one per line (# comments and blank lines skipped)",
	PackageIntelFlagHash:          "A file's SHA-1, Git blob SHA-1 or SHA-256",
	PackageIntelFlagPurl:          "A package version's purl",
	PackageIntelFlagFilesCVE:      "A CVE id, e.g. CVE-2021-44228",
	PackageIntelFlagFileEcosystem: "Only matches in this ecosystem",
	PackageIntelFlagTier:          "Evidence tiers, comma-separated: fix-commit, distro-patch, version-diff, whole-release, or all (default fix-commit,distro-patch)",
	PackageIntelFlagDir:           "Directory to download into",
	PackageIntelFlagURLs:          "Print the backup response, with its signed download URLs, instead of downloading",

	BackupShort: "Fetch or download a bulk archive",
	BackupLong: heredoc.Doc(`
		Fetch or download a bulk archive.

		  backup url|download <index>           v3, the index's native records
		  backup advisory url|download <feed>   v4, CVE 5.2 records, one per CVE
	`),
	BackupListShort:     "List indices that have a backup available",
	BackupListFull:      "Listing %d backups",
	BackupUrlShort:      "Get the temporary signed URL of the backup of an index",
	BackupDownloadShort: "Download the backup of an index",

	BackupDownloadInfo:     "Downloading backup of %s, created on %s",
	BackupDownloadProgress: "Downloading backup as %s",
	BackupDownloadComplete: "Backup downloaded successfully",

	BackupAdvisoryShort:         "Download a v4 advisory feed backup",
	BackupAdvisoryOverwrite:     "%s has no timestamp in its name; a repeat download replaces it in place",
	BackupAdvisoryListShort:     "List advisory feeds that have a backup available (GET /v4/backup)",
	BackupAdvisoryListFull:      "Listing %d advisory feed backups",
	BackupAdvisoryUrlShort:      "Get the temporary signed URL of an advisory feed backup (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadShort: "Download an advisory feed backup (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadInfo:  "Downloading advisory feed backup of %s",
	BackupAdvisoryErrorRequired: "feed name is required",
	BackupAdvisoryUnavailable:   "no backup is currently available for feed '%s'",

	BackupAdvisoryPackageBackup:     "'%s' is a Package Intelligence backup, not an advisory feed",
	BackupAdvisoryPackageBackupHint: "download it with: vulncheck ecosystems backup %s",

	CpeShort:               "Look up a specified cpe for any related CVEs",
	CpeExample:             "vulncheck cpe \"%s\"",
	CpeNoCves:              "No CVEs were found for cpe %s",
	CpeCvesFound:           "%d CVEs were found for cpe %s",
	CpeErrorSchemeRequired: "cpe scheme is required",

	PurlShort:               "Look up a specified PURL for any CVEs or vulnerabilities",
	PurlExample:             "vulncheck purl \"%s\"",
	PurlErrorSchemeRequired: "purl scheme is required",

	PurlNoVulns:    "No Vulnerabilities were found for purl %s",
	PurlVulnFound:  "1 Vulnerability were found for purl %s",
	PurlVulnsFound: "%d Vulnerabilities were found for purl %s",
	PurlMalicious:  "purl %s is flagged as malicious (source: %s)",

	RuleShort:                 "Look up a specified rule for Initial Access Intelligence",
	RuleErrorRequired:         "rule name is required",
	RuleExample:               "vulncheck rule \"%s\" \nvulncheck rule \"%s\"",
	RuleErrorRuleNameRequired: "rule name is required",

	TagShort:                "List IP Intelligence Tags",
	TagExample:              "vulncheck tag \"%s\"",
	TagErrorTagNameRequired: "tag name is required",

	PdnsShort:                 "List IP Intelligence Protective DNS records",
	PdnsExample:               "vulncheck pdns \"%s\"",
	PdnsErrorListNameRequired: "list name is required",

	ScanShort:                   "Scan a directory for vulnerabilities",
	ScanExample:                 "vulncheck scan /path/to/directory",
	ScanSbomStart:               "Generating SBOM",
	ScanSbomLoad:                "Loading SBOM file %s",
	ScanSbomEnd:                 "SBOM created",
	ScanSbomLoaded:              "SBOM file loadded",
	ScanExtractPurlStart:        "Extracting PURLs",
	ScanExtractPurlEnd:          "%d PURLs extracted",
	ScanScanPurlStart:           "Scanning PURLs",
	ScanScanPurlStartOffline:    "[OFFLINE] Scanning PURLs",
	ScanScanPurlProgress:        "Scanning PURLs [%d/%d]",
	ScanScanPurlProgressOffline: "[OFFLINE] Scanning PURLs [%d/%d]",
	ScanScanPurlEnd:             "Scanning PURLs: %d vulns found in %d packages",
	ScanScanPurlEndPartial:      "Scanning PURLs: %d vulns found in %d of %d packages",
	ScanUnprocessed:             "%d of %d components could not be assessed and are not counted above:",
	ScanUnprocessedMore:         "  ...and %d more (see the scan output file for the full list)",
	ScanMalicious:               "Components flagged as malicious (%d):",
	ScanScanPurlEndOffline:      "[OFFLINE] Scanning PURLs: %d vulns found in %d packages",

	ScanScanCpeStartOffline:    "[OFFLINE] Scanning CPEs",
	ScanScanCpeProgressOffline: "[OFFLINE] Scanning CPEs [%d/%d]",
	ScanScanCpeEndOffline:      "[OFFLINE] Scanning CPEs: %d vulns found in %d",

	ScanExtractCpeStart: "Extracting CPEs",
	ScanExtractCpeEnd:   "%d CPEs extracted",

	ScanVulnMetaStart: "Fetching vulnerability metadata",
	ScanVulnMetaEnd:   "Vulnerability metadata fetched",

	ScanVulnOfflineMetaStart: "[OFFLINE] Fetching vulnerability metadata",
	ScanVulnOfflineMetaEnd:   "[OFFLINE] Vulnerability metadata fetched",

	ScanVulnOfflineMetaUnavailable: "CVSS scores, KEV status, and descriptions are unavailable because the vulncheck-nvd2 index is not cached. Run: vulncheck offline sync --add vulncheck-nvd2",

	ScanNoCvesFound:            "No vulnerabilities found in %d packages",
	ScanBenchmark:              "Scan completed in %s",
	ScanErrorDirectoryRequired: "Error: Directory is required",

	UpgradeShort: "Upgrade the vulncheck CLI to the latest version",
	UpgradeLong: heredoc.Doc(`
			Upgrade the vulncheck CLI to the latest version by downloading
			and installing the appropriate binary for your platform from GitHub releases.
		`),

	UpgradeLatestShort: "Upgrade to the latest version",
	UpgradeLatestLong:  "Upgrade to the latest version of the CLI.",

	UpgradeStatusShort: "Check upgrade status",
	UpgradeStatusLong:  "Check if a new version of the CLI is available.",

	ErrorUnauthorized: "Error: Unauthorized, Try authenticating with: vulncheck auth login",
	ErrorNoToken:      "No token found. Please run `vulncheck auth login` to authenticate or populate the environment variable `VULNCHECK_API_TOKEN`.",

	OfflineStatusShort: "Check the status of the offline database",
	OfflineStatusLong:  "Check the status of the offline database",
}

func Init() {
	C = En
	// TODO: after a 2nd language is added, detect the system language and set the lang variable accordingly
	// look at the LANG environment variable
	// bonus: missing keys of the 2nd language fallback to En
}
