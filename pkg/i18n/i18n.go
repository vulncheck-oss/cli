package i18n

import "github.com/MakeNowJust/heredoc/v2"

// Copy holds the CLI's user-facing text. En is the English copy; each other locale (see
// locale.go) has its own Copy, and any field it leaves empty falls back to En.
//
// Translations keep format verbs (%s, %d, %[1]s), command names, flag names, environment
// variables, API paths and product names (VulnCheck, NVD, CPE, PURL, SBOM, KEV) unchanged;
// TestFormatVerbs checks the verbs.
type Copy struct {
	AboutInfo       string
	InteractiveOnly string
	RootShort       string
	RootLong        string

	CoreCommandsGroup string
	FlagHelp          string
	FlagJSON          string
	FlagQuiet         string
	FlagNoColor       string
	FlagNoInteractive string

	// Cobra's own help text: usage headings, the help and completion commands.
	HelpUsage                    string
	HelpAliases                  string
	HelpExamples                 string
	HelpAvailableCommands        string
	HelpAdditionalCommands       string
	HelpFlags                    string
	HelpGlobalFlags              string
	HelpAdditionalTopics         string
	HelpMoreInfo                 string
	HelpCommandShort             string
	HelpCommandLong              string
	CompletionShort              string
	CompletionLong               string
	CompletionShellShort         string
	CompletionFlagNoDescriptions string
	CompletionBashLong           string
	CompletionZshLong            string
	CompletionFishLong           string
	CompletionPowershellLong     string

	VersionShort  string
	CommandsShort string

	OfflineShort          string
	OfflineSyncShort      string
	OfflineSyncLong       string
	OfflineSyncFlagChoose string
	OfflineSyncFlagAdd    string
	OfflineSyncFlagRemove string
	OfflineSyncFlagPurge  string
	OfflineSyncFlagForce  string
	OfflinePurlShort      string
	OfflinePurlLong       string
	OfflineCpeShort       string
	OfflineCpeLong        string
	OfflineCpeFlagStats   string

	OfflineIpintelShort      string
	OfflineIpintelLong       string
	OfflineIpintelAliasShort string
	OfflineIpintelAliasLong  string
	IpintelFlagCountry       string
	IpintelFlagASN           string
	IpintelFlagCIDR          string
	IpintelFlagCountryCode   string
	IpintelFlagHostname      string
	IpintelFlagID            string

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

	PackageIntelShort                      string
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
	PackageIntelStatusShort             string
	PackageIntelOpenAPIShort            string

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
	PackageIntelReputation        string
	PackageIntelBatchMatched      string
	PackageIntelBatchUnmatched    string
	PackageIntelStatusNotOK       string
	PackageIntelBackupInfo        string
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

	// Advisory query flags and validation.
	AdvisoryFlagFeed            string
	AdvisoryFlagCve             string
	AdvisoryFlagVendor          string
	AdvisoryFlagProduct         string
	AdvisoryFlagPlatform        string
	AdvisoryFlagVersion         string
	AdvisoryFlagCpe             string
	AdvisoryFlagPurl            string
	AdvisoryFlagPackageName     string
	AdvisoryFlagReferenceURL    string
	AdvisoryFlagReferenceTag    string
	AdvisoryFlagDescriptionLang string
	AdvisoryFlagUpdatedAfter    string
	AdvisoryFlagUpdatedBefore   string
	AdvisoryFlagLimit           string
	AdvisoryFlagPage            string
	AdvisoryFlagCursor          string
	AdvisoryFlagStartCursor     string
	AdvisoryFlagAll             string
	AdvisoryFlagFull            string
	AdvisoryAllWithPage         string
	AdvisoryAllWithCursor       string
	AdvisoryAllWithLimit        string
	FeedNotFound                string
	FeedNotFoundSuggest         string
	FeedNotFoundPrompt          string
	IndexNotFound               string
	IndexNotFoundSuggest        string
	IndexNotFoundPrompt         string
	IndexNameRequired           string
	IndexInvalidFlagValue       string
	IndexFlagAll                string

	// Labels for key/value output (r.Stat).
	StatPagesWalked     string
	StatPageSize        string
	StatPage            string
	StatPageOf          string
	StatLimit           string
	StatNextCursor      string
	StatResultsFound    string
	StatResultsFiltered string
	StatSearchDuration  string
	StatSeconds         string
	StatVulnsFound      string
	StatTokenSource     string
	StatFeed            string
	StatCorpus          string
	StatFormat          string
	StatExpires         string
	StatFilename        string
	StatDateAdded       string

	// Batch lookups and lookup flags.
	BatchRequiresJSON string
	FlagFromFileCPE   string
	FlagFromFilePURL  string
	FlagFromFileList  string
	FlagFromFileTag   string
	RuleResults       string
	RuleFlagTable     string

	// NVD flags.
	NvdFlagResultsPerPage    string
	NvdFlagStartIndex        string
	NvdFlagCursor            string
	NvdFlagLastModStart      string
	NvdFlagLastModEnd        string
	NvdFlagCveID             string
	NvdFlagCveIDs            string
	NvdFlagCpeName           string
	NvdFlagIsVulnerable      string
	NvdFlagVirtualMatch      string
	NvdFlagVersionStart      string
	NvdFlagVersionEnd        string
	NvdFlagBoundType         string
	NvdFlagVulnStatuses      string
	NvdFlagCveTag            string
	NvdFlagNoRejected        string
	NvdFlagHasKev            string
	NvdFlagVcVulnerableCPEs  string
	NvdFlagPubStart          string
	NvdFlagPubEnd            string
	NvdFlagSourceIdentifier  string
	NvdFlagHistoryCveID      string
	NvdFlagEventName         string
	NvdFlagChangeStart       string
	NvdFlagChangeEnd         string
	NvdFlagCpeNameID         string
	NvdFlagCpeMatchString    string
	NvdFlagMatchCriteriaCpes string
	NvdFlagCpeMatchCveID     string
	NvdFlagMatchCriteriaID   string
	NvdFlagSourceOnly        string

	// Offline lookups and sync.
	OfflineIndexRequired     string
	OfflineSearching         string
	OfflinePurlUnsupportedOS string
	IpintelTimeframeRequired string
	IpintelTimeframeInvalid  string
	IpintelFilterRequired    string
	IpintelNotCached         string
	IpintelResultLine        string
	SyncUnexpectedArg        string
	SyncPurged               string
	SyncNothing              string
	SyncSelect               string
	SyncCompleted            string
	SyncNotCached            string
	SyncPrompt               string
	PackagesExpectOneCVE     string

	// Authentication.
	LoginInvalidChoice       string
	LoginTokenPrompt         string
	LoginTokenVerifyFailed   string
	LoginTokenInvalid        string
	LoginWebUnavailable      string
	LoginWebLaunching        string
	LoginWebAwaiting         string
	LoginWebDenied           string
	LoginEnvSet              string
	LoginEnvSetShadowedHint  string
	LoginEnvSetHint          string
	LoginSelectMethod        string
	LoginMethodWeb           string
	LoginMethodToken         string
	LoginSelectFailed        string
	LoginExistingToken       string
	Yes                      string
	No                       string
	LoginRemoveFailed        string
	LoginTokenRemovedInvalid string
	LoginTokenInvalidated    string
	LoginVerifying           string
	LoginVerifiedEnv         string
	LoginSaveFailed          string
	LoginAuthenticated       string
	LogoutEnvSet             string
	LogoutEnvSetShadowedHint string
	LogoutEnvSetHint         string
	AuthStatusEnvVar         string
	AuthStatusConfigFile     string
	AuthStatusTokenRejected  string
	AuthStatusOverriding     string
	UnsetHintOne             string
	UnsetHintMany            string
	AuthHintShadowed         string
	AuthHintEnvNotConfig     string
	AuthHintEnv              string
	HintLabel                string
	AuthHelpGitHubActions    string
	AuthHelpCI               string
	AuthHelpDefault          string

	// Error messages the classifier gives API and network failures.
	ErrCancelled         string
	ErrUnauthorizedToken string
	ErrPaymentRequired   string
	ErrForbidden         string
	ErrNotFound          string
	ErrRateLimited       string
	ErrNetwork           string
	ErrRequestFailed     string
	ErrDNS               string

	// Scan.
	ScanEnrichWithInput string
	ScanEnrichOffline   string
	ScanLoadingSbom     string
	ScanLoadedSbom      string
	ScanCpeOnlineSoon   string
	ScanSavingSbom      string
	ScanSbomSaved       string
	ScanSavingResults   string
	ScanResultsSaved    string
	ScanSbomOnlyDone    string
	ScanFlagOffline     string
	ScanFlagOfflineMeta string
	ScanFlagWarnOnIndex string
	ScanFlagDisableUI   string

	// Tokens.
	TokenFlagAllowStdout    string
	TokenFlagLimit          string
	TokenFlagPage           string
	TokenFlagAll            string
	TokenBrowseNeedsTTY     string
	TokenNotFound           string
	TokenLabelPrompt        string
	TokenCreated            string
	TokenCopyNow            string
	PressEnter              string
	TokenDetails            string
	LabelSource             string
	LabelLocation           string
	LabelLastActivity       string
	TokenChooseAction       string
	TokenActionBack         string
	TokenActionDelete       string
	TokenActionQuit         string
	TokenInvalidAction      string
	TokenDeleteConfirm      string
	TokenDeleteIrreversible string

	// Upgrade.
	UpgradeFlagForce              string
	UpgradeFlagVersion            string
	UpgradeFetchLatestFailed      string
	UpgradeFetchVersionFailed     string
	UpgradeInvalidCurrent         string
	UpgradeInvalidLatest          string
	UpgradePlatformAssetFailed    string
	UpgradeAssetNotFound          string
	UpgradeInstallFailed          string
	UpgradeFromDev                string
	UpgradeFromTo                 string
	UpgradeForceFromDev           string
	UpgradeForceFromTo            string
	UpgradeAlreadyLatest          string
	UpgradeSuccess                string
	UpgradeChangelog              string
	UpgradeDownloading            string
	UpgradeChecksumVerified       string
	UpgradeExtracting             string
	UpgradeBackupCreated          string
	UpgradeInstalling             string
	UpgradeInitiated              string
	UpgradeCheckingCurrent        string
	UpgradeCurrentDev             string
	UpgradeCurrent                string
	UpgradeFetchingLatest         string
	UpgradeLatestAvailable        string
	UpgradeCheckingPlatform       string
	UpgradePlatformUnavailable    string
	UpgradePlatformFound          string
	UpgradePlatformUnavailableFor string
	UpgradeLatestStable           string
	UpgradeReleaseNotes           string
	UpgradeRunLatestInstall       string
	UpgradeAvailable              string
	UpgradeRunLatestUpdate        string
	UpgradeRunningLatest          string
	UpgradeRunningNewer           string

	// Table column headers and other terminal UI text.
	ColName             string
	ColTitle            string
	ColDescription      string
	ColBackup           string
	ColWritten          string
	ColFeed             string
	ColAffected         string
	ColRefs             string
	ColUpdated          string
	ColAvailable        string
	ColSource           string
	ColLocation         string
	ColLastActivity     string
	ColPart             string
	ColVendor           string
	ColProduct          string
	ColVersion          string
	ColUpdate           string
	ColEdition          string
	ColType             string
	ColNamespace        string
	ColQualifiers       string
	ColSubpath          string
	ColDetection        string
	ColFixedVersion     string
	ColFixed            string
	ColCVSSBase         string
	ColCVSSTemporal     string
	ColIndex            string
	ColLastSync         string
	ColSize             string
	CellYes             string
	CellNo              string
	DownloadError       string
	DownloadProgressOf  string
	DownloadProgress    string
	PressAnyKey         string
	ProgressStartFailed string
	Initializing        string
	BrowsingIndex       string
}

// C is the copy in the current language. It starts as English, so code that never calls Init
// (tests, tools) gets English text rather than empty strings.
var C = En

var En = Copy{
	AboutInfo: heredoc.Doc(`
					The VulnCheck CLI is a command-line interface for the VulnCheck API
					For more information on our products, please visit https://vulncheck.com
					For API Documentation, please visit https://docs.vulncheck.com
	`),
	InteractiveOnly: "This command is interactive and cannot run in a CI environment, please try %s instead",
	RootShort:       "VulnCheck CLI.",
	RootLong:        "Work seamlessly with the VulnCheck API.",

	CoreCommandsGroup: "Core Commands",
	FlagHelp:          "Show help for command",
	FlagJSON:          "Emit output as JSON on stdout; info/progress are routed to stderr",
	FlagQuiet:         "Suppress informational output (errors and payloads still render)",
	FlagNoColor:       "Disable ANSI colour output (also honours NO_COLOR env)",
	FlagNoInteractive: "Disable TUI prompts and confirmations; required for headless / CI use",

	HelpUsage:                    "Usage:",
	HelpAliases:                  "Aliases:",
	HelpExamples:                 "Examples:",
	HelpAvailableCommands:        "Available Commands:",
	HelpAdditionalCommands:       "Additional Commands:",
	HelpFlags:                    "Flags:",
	HelpGlobalFlags:              "Global Flags:",
	HelpAdditionalTopics:         "Additional help topics:",
	HelpMoreInfo:                 "Use \"%s\" for more information about a command.",
	HelpCommandShort:             "Help about any command",
	HelpCommandLong:              "Help provides help for any command in the application.\nSimply type %[1]s help [path to command] for full details.",
	CompletionShort:              "Generate the autocompletion script for the specified shell",
	CompletionLong:               "Generate the autocompletion script for %[1]s for the specified shell.\nSee each sub-command's help for details on how to use the generated script.\n",
	CompletionShellShort:         "Generate the autocompletion script for %s",
	CompletionFlagNoDescriptions: "disable completion descriptions",
	CompletionBashLong:           "Generate the autocompletion script for the bash shell.\n\nThis script depends on the 'bash-completion' package.\nIf it is not installed already, you can install it via your OS's package manager.\n\nTo load completions in your current shell session:\n\n\tsource <(%[1]s completion bash)\n\nTo load completions for every new session, execute once:\n\n#### Linux:\n\n\t%[1]s completion bash > /etc/bash_completion.d/%[1]s\n\n#### macOS:\n\n\t%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s\n\nYou will need to start a new shell for this setup to take effect.\n",
	CompletionZshLong:            "Generate the autocompletion script for the zsh shell.\n\nIf shell completion is not already enabled in your environment you will need\nto enable it.  You can execute the following once:\n\n\techo \"autoload -U compinit; compinit\" >> ~/.zshrc\n\nTo load completions in your current shell session:\n\n\tsource <(%[1]s completion zsh)\n\nTo load completions for every new session, execute once:\n\n#### Linux:\n\n\t%[1]s completion zsh > \"${fpath[1]}/_%[1]s\"\n\n#### macOS:\n\n\t%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s\n\nYou will need to start a new shell for this setup to take effect.\n",
	CompletionFishLong:           "Generate the autocompletion script for the fish shell.\n\nTo load completions in your current shell session:\n\n\t%[1]s completion fish | source\n\nTo load completions for every new session, execute once:\n\n\t%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish\n\nYou will need to start a new shell for this setup to take effect.\n",
	CompletionPowershellLong:     "Generate the autocompletion script for powershell.\n\nTo load completions in your current shell session:\n\n\t%[1]s completion powershell | Out-String | Invoke-Expression\n\nTo load completions for every new session, add the output of the above command\nto your powershell profile.\n",

	VersionShort:  "Show the current version, build date, and changelog URL",
	CommandsShort: "Print the command tree as JSON for agent / skill capability discovery",

	OfflineShort:          "Offline commands",
	OfflineSyncShort:      "Sync indices",
	OfflineSyncLong:       "Sync indices for offline use",
	OfflineSyncFlagChoose: "Prompt to choose indices to sync, even if cached ones exist",
	OfflineSyncFlagAdd:    "Add specific indices to sync, separated by commas",
	OfflineSyncFlagRemove: "Remove specific indices from sync",
	OfflineSyncFlagPurge:  "Purge all cached indices",
	OfflineSyncFlagForce:  "Force a sync ignoring if the index is up-to-date",
	OfflinePurlShort:      "Offline PURL lookup",
	OfflinePurlLong:       "Search offline package data via PURL schemes",
	OfflineCpeShort:       "Offline CPE lookup",
	OfflineCpeLong:        "Search offline package data via CPE schemes",
	OfflineCpeFlagStats:   "Output stats only",

	OfflineIpintelShort:      "IP Intel offline search",
	OfflineIpintelLong:       "Search offline IP Intel data",
	OfflineIpintelAliasShort: "IP Intel offline search for a %d-day timeframe",
	OfflineIpintelAliasLong:  "Search offline IP Intel data for a %d-day timeframe",
	IpintelFlagCountry:       "Filter by country",
	IpintelFlagASN:           "Filter by ASN",
	IpintelFlagCIDR:          "Filter by CIDR",
	IpintelFlagCountryCode:   "Filter by country code",
	IpintelFlagHostname:      "Filter by hostname",
	IpintelFlagID:            "Filter by ID",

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

	PackageIntelShort:                      "Package Intelligence lookups (api /package-intel/v1)",
	PackageIntelVulnerabilitiesShort:       "Package Intelligence by vulnerability (api /package-intel/v1/vulnerabilities)",
	PackageIntelVulnerabilityPackagesShort: "List packages affected by a CVE",
	PackageIntelVulnerabilityPackagesLong: heredoc.Doc(`
		List the packages a CVE affects, across distros and language ecosystems.

		One row per package and what the CVE states for it: status, fixed_version,
		affected_range and remediations. By default only affected and
		under_investigation rows are listed; --status all lists every status.

		GET /package-intel/v1/vulnerabilities/{id}/packages. Requires the Package
		Intelligence entitlement.
	`),
	PackageIntelFound:            "%d packages",
	PackageIntelFoundAll:         "%d packages across %d pages",
	PackageIntelNextCursor:       "Next page: --cursor %s",
	PackageIntelCoverage:         "Coverage: %d of %d ecosystems covered",
	PackageIntelNotCovered:       "Not covered: %s",
	PackageIntelFlagEcosystem:    "Only these ecosystems, by catalog id or alias (repeatable or comma-separated), e.g. maven,pypi,debian",
	PackageIntelFlagStatus:       "Statuses to list, comma-separated: affected, fixed, not_affected, under_investigation, or all (default affected,under_investigation)",
	PackageIntelFlagRelease:      "Distro release as GET /package-intel/v1/ecosystems/{eco} lists it, e.g. 22.04, 9, leap-15.6 (distros only; never matches a language row)",
	PackageIntelFlagBinary:       "One row per binary package instead of per source package (distros only; language rows are unchanged)",
	PackageIntelFlagEntitlements: "Paid channels you install from, comma-separated, e.g. ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts; their fixes count toward fixed_version",
	PackageIntelWalkStopped:      "Stopped early: the API repeated a cursor or sent an empty page; the rest may be missing (next_cursor %s)",
	PackageIntelFlagLimit:        "Rows per page, 1 to 1000 (API default 100)",
	PackageIntelFlagCursor:       "Continue from a next_cursor value",
	PackageIntelFlagAll:          "Auto-paginate via next_cursor and emit a single combined data array",
	PackageIntelFlagFullResponse: "Output the full response envelope, including _meta.coverage and next_cursor",
	PackageIntelHintRoleRequired: "your token lacks the Package Intelligence entitlement.",

	PackageIntelEcosystemsShort:         "Package Intelligence catalog (api /package-intel/v1/ecosystems)",
	PackageIntelEcosystemsListShort:     "List the ecosystems Package Intelligence covers",
	PackageIntelEcosystemsGetShort:      "Show one ecosystem by id or alias",
	PackageIntelEcosystemsPackagesShort: "Page through one ecosystem's stored packages",
	PackageIntelEcosystemsBackupShort:   "Download one ecosystem's dataset",
	PackageIntelEcosystemsBackupLong: heredoc.Doc(`
		Download one ecosystem's dataset, every part of it, into --dir.

		Each part is checked against the sha256 the API gives for it; a part
		that does not match fails the command and leaves any file already
		there unchanged. --urls prints the signed download URLs instead of
		downloading.

		GET /package-intel/v1/ecosystems/{eco}/backup. Requires the Package
		Intelligence entitlement.
	`),
	PackageIntelPackagesShort:    "Package Intelligence by package (api /package-intel/v1/packages)",
	PackageIntelPackagesGetShort: "Look up one package version by purl or artifact hash",
	PackageIntelPackagesGetLong: heredoc.Doc(`
		Look up one package version by purl or by an artifact's checksum. An
		argument that starts with pkg: is a purl; anything else is a hash.

		An empty result is not always a clean one: when the API has no record
		for the version, it says the answer is not decided, and this command
		warns. By default only affected and under_investigation vulnerabilities
		are listed; --status all lists every status.

		GET /package-intel/v1/packages. Requires the Package Intelligence
		entitlement.
	`),
	PackageIntelPackagesBatchShort: "Look up many package versions by purl or artifact hash",
	PackageIntelPackagesBatchLong: heredoc.Doc(`
		Look up many package versions at once, from arguments, --from-file or
		stdin, one per line. An input that starts with pkg: is a purl; anything
		else is a hash. Inputs are sent 100 purls or 1,000 hashes per request.

		Output is the matched records; the count of unmatched inputs goes to
		stderr, and --full keeps _meta.unmatched. One purl the API cannot read,
		or one outside the covered ecosystems, fails its whole request.

		POST /package-intel/v1/packages/batch. Requires the Package
		Intelligence entitlement.
	`),
	PackageIntelFilesShort:    "Package Intelligence by file (api /package-intel/v1/files)",
	PackageIntelFilesGetShort: "Look up vulnerable files by hash, by package or by CVE",
	PackageIntelFilesGetLong: heredoc.Doc(`
		Look up vulnerable files in one of three ways:

		  --hash   the package versions that ship this file
		  --purl   every vulnerable file in this package version
		  --cve    every file that evidences this CVE, a page at a time

		--cve with --hash or --purl keeps only the matches that name the CVE.
		--cursor, --limit and --all apply to --cve alone.

		GET /package-intel/v1/files. Requires the Package Intelligence
		entitlement.
	`),
	PackageIntelFilesBatchShort: "Look up many file hashes, 1,000 per request",
	PackageIntelStatusShort:     "Show Package Intelligence's and each dataset's health",
	PackageIntelOpenAPIShort:    "Print the Package Intelligence OpenAPI document",

	PackageIntelEcosystemsFound:   "%d ecosystems",
	PackageIntelVersionsFound:     "%d package versions",
	PackageIntelFilesFound:        "%d files",
	PackageIntelFilesFoundAll:     "%d files across %d pages",
	PackageIntelMatch:             "Match: %s",
	PackageIntelUndetermined:      "Undetermined, never clean: %s",
	PackageIntelBatchSkipped:      "Not sent, %d purls whose type no ecosystem covers (counted unmatched): %s",
	PackageIntelBatchUndetermined: "%s: undetermined, never clean: %s",
	PackageIntelBackupDownloaded:  "Downloaded %d files into %s; a part without a sha256 was not checked",
	PackageIntelUndecided:         "Not decided (match: %s): no record answers for this version, so an empty result does not mean it is clean",
	PackageIntelReputation:        "%s is flagged %s by %s",
	PackageIntelBatchMatched:      "%d of %d inputs matched",
	PackageIntelBatchUnmatched:    "%d inputs unmatched; --full lists them in _meta.unmatched",
	PackageIntelStatusNotOK:       "Package Intelligence is %s: %s",
	PackageIntelBackupInfo:        "%s backup: %d files, generated %s",
	PackageIntelBackupFile:        "Downloading %s",
	PackageIntelBackupNoSHA256:    "%s: the API gave no sha256, so it was not checked",
	PackageIntelBackupComplete:    "Downloaded and checked %d files into %s",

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
	PackageIntelFlagURLs:          "Print the signed download URLs instead of downloading",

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

	CpeShort:               "Look up a specified cpe for any related CVEs",
	CpeExample:             "vulncheck cpe \"%s\"",
	CpeNoCves:              "No CVEs were found for cpe %s",
	CpeCvesFound:           "%d CVEs were found for cpe %s",
	CpeErrorSchemeRequired: "cpe scheme is required",

	PurlShort:               "Look up a specified PURL for any CVEs or vulnerabilities",
	PurlExample:             "vulncheck purl \"%s\"",
	PurlErrorSchemeRequired: "purl scheme is required",

	PurlNoVulns:    "No Vulnerabilities were found for purl %s",
	PurlVulnFound:  "1 vulnerability was found for purl %s",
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
	ScanSbomLoaded:              "SBOM file loaded",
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
	ScanScanCpeEndOffline:      "[OFFLINE] Scanning CPEs: %d vulns found in %d CPEs",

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

	// Advisory query flags and validation.
	AdvisoryFlagFeed:            "Filter by advisory feed name (see 'vulncheck advisory feeds')",
	AdvisoryFlagCve:             "Filter by CVE ID, e.g. CVE-2019-12255",
	AdvisoryFlagVendor:          "Filter by vendor name",
	AdvisoryFlagProduct:         "Filter by product name",
	AdvisoryFlagPlatform:        "Filter by OS or platform",
	AdvisoryFlagVersion:         "Filter by product version (semver aware)",
	AdvisoryFlagCpe:             "Filter by CPE",
	AdvisoryFlagPurl:            "Filter by package URL",
	AdvisoryFlagPackageName:     "Filter by package name",
	AdvisoryFlagReferenceURL:    "Filter by reference URL",
	AdvisoryFlagReferenceTag:    "Filter by reference tag",
	AdvisoryFlagDescriptionLang: "Filter by description language",
	AdvisoryFlagUpdatedAfter:    "Updated after an RFC3339 date or date-math, e.g. now-30d",
	AdvisoryFlagUpdatedBefore:   "Updated before an RFC3339 date or date-math",
	AdvisoryFlagLimit:           "Records per page (max %d, default %d); ignored by --all",
	AdvisoryFlagPage:            "Page number; page x limit may not exceed 10000",
	AdvisoryFlagCursor:          "Continue from a next_cursor value emitted by --full; the only way past the result window without --all",
	AdvisoryFlagStartCursor:     "Begin cursor pagination, so --full reports a next_cursor to continue from",
	AdvisoryFlagAll:             "Auto-paginate via cursor at the maximum page size (%d) and emit every matching record; cannot be combined with --page",
	AdvisoryFlagFull:            "Output the full response envelope, including _meta",
	AdvisoryAllWithPage:         "--all cannot be combined with --page; --all pages through everything via cursor",
	AdvisoryAllWithCursor:       "--all cannot be combined with --cursor or --start-cursor; it drives cursor pagination itself",
	AdvisoryAllWithLimit:        "--all cannot be combined with --limit %d; it always walks at the maximum page size of %d",
	FeedNotFound:                "advisory feed '%s' does not exist",
	FeedNotFoundSuggest:         "advisory feed '%s' does not exist; did you mean: %s",
	FeedNotFoundPrompt:          "advisory feed '%s' does not exist. Did you mean one of these?",
	IndexNotFound:               "index '%s' does not exist",
	IndexNotFoundSuggest:        "index '%s' does not exist; did you mean: %s",
	IndexNotFoundPrompt:         "index '%s' does not exist. Did you mean one of these?",
	IndexNameRequired:           "index name is required",
	IndexInvalidFlagValue:       "invalid value for --%s: %v",
	IndexFlagAll:                "Auto-paginate via next_cursor and emit a single combined data array",

	// Labels for key/value output (r.Stat).
	StatPagesWalked:     "Pages walked",
	StatPageSize:        "Page size",
	StatPage:            "Page",
	StatPageOf:          "%d of %d",
	StatLimit:           "Limit",
	StatNextCursor:      "Next cursor",
	StatResultsFound:    "Results found",
	StatResultsFiltered: "Results found/filtered",
	StatSearchDuration:  "Search duration",
	StatSeconds:         "%.2f seconds",
	StatVulnsFound:      "Vulnerabilities found",
	StatTokenSource:     "Token source",
	StatFeed:            "Feed",
	StatCorpus:          "Corpus",
	StatFormat:          "Format",
	StatExpires:         "Expires",
	StatFilename:        "Filename",
	StatDateAdded:       "Date Added",

	// Batch lookups and lookup flags.
	BatchRequiresJSON: "batch %s lookups require --json output",
	FlagFromFileCPE:   "Read CPEs from a file, one per line (# comments and blank lines skipped)",
	FlagFromFilePURL:  "Read PURLs from a file, one per line (# comments and blank lines skipped)",
	FlagFromFileList:  "Read list names from a file, one per line",
	FlagFromFileTag:   "Read tag names from a file, one per line",
	RuleResults:       "Results",
	RuleFlagTable:     "Output as Table",

	// NVD flags.
	NvdFlagResultsPerPage:    "Results per page (the endpoint's maximum is also its default)",
	NvdFlagStartIndex:        "Zero-based offset of the first result",
	NvdFlagCursor:            "Cursor paging: pass \"\" for the first page, then each response's nextCursor (see --full)",
	NvdFlagLastModStart:      "Last modified on or after, ISO-8601. Requires --last-mod-end-date",
	NvdFlagLastModEnd:        "Last modified on or before, ISO-8601. Requires --last-mod-start-date",
	NvdFlagCveID:             "A single CVE ID, e.g. CVE-2021-44228",
	NvdFlagCveIDs:            "Comma-separated CVE IDs",
	NvdFlagCpeName:           "A complete CPE 2.3 name; CVEs whose configurations match it",
	NvdFlagIsVulnerable:      "Only CVEs where --cpe-name is marked vulnerable",
	NvdFlagVirtualMatch:      "A CPE 2.3 name or prefix matched against configuration criteria",
	NvdFlagVersionStart:      "Lower version bound; requires --virtual-match-string and --version-start-type",
	NvdFlagVersionEnd:        "Upper version bound; requires --virtual-match-string and --version-end-type",
	NvdFlagBoundType:         "including or excluding",
	NvdFlagVulnStatuses:      "Comma-separated vulnStatus values, e.g. Analyzed,Modified",
	NvdFlagCveTag:            "disputed, unsupported-when-assigned or exclusively-hosted-service",
	NvdFlagNoRejected:        "Exclude rejected CVEs",
	NvdFlagHasKev:            "Only CVEs in the CISA KEV catalog",
	NvdFlagVcVulnerableCPEs:  "Include VulnCheck's flat vcVulnerableCPEs list on each record",
	NvdFlagPubStart:          "Published on or after, ISO-8601. Requires --pub-end-date",
	NvdFlagPubEnd:            "Published on or before, ISO-8601. Requires --pub-start-date",
	NvdFlagSourceIdentifier:  "Only CVEs from this source, e.g. cve@mitre.org",
	NvdFlagHistoryCveID:      "Only changes to this CVE",
	NvdFlagEventName:         "Only changes of this type, e.g. \"CVE Modified\"",
	NvdFlagChangeStart:       "Changed on or after, ISO-8601. Requires --change-end-date",
	NvdFlagChangeEnd:         "Changed on or before, ISO-8601. Requires --change-start-date",
	NvdFlagCpeNameID:         "A single dictionary entry by its NVD UUID",
	NvdFlagCpeMatchString:    "A CPE 2.3 name or prefix, e.g. cpe:2.3:a:apache:log4j",
	NvdFlagMatchCriteriaCpes: "The CPE names this match criteria UUID resolves to",
	NvdFlagCpeMatchCveID:     "The match criteria in this CVE's configurations",
	NvdFlagMatchCriteriaID:   "A single match criteria by its NVD UUID",
	NvdFlagSourceOnly:        "Only the source with this identifier, e.g. cve@mitre.org",

	// Offline lookups and sync.
	OfflineIndexRequired:     "index %s is required to proceed",
	OfflineSearching:         "Searching index %s, last updated on %s",
	OfflinePurlUnsupportedOS: "offline PURL lookups for this operating system are not supported yet - please contact support@vulncheck.com",
	IpintelTimeframeRequired: "requires a timeframe argument: the timeframe (3d, 10d, or 30d)",
	IpintelTimeframeInvalid:  "invalid timeframe: %s. Must be one of %v",
	IpintelFilterRequired:    "requires at least one filter flag",
	IpintelNotCached:         "index ipintel-%s is required for this command, and is not cached",
	IpintelResultLine:        "%2d. IP: %-15s Country: %-15s ASN: %-10s ID: %s",
	SyncUnexpectedArg:        "unexpected argument %q; use --add %s to sync that index",
	SyncPurged:               "All cached indices have been purged.",
	SyncNothing:              "no indices to sync; pass --add <name> (repeatable), --remove <name>, or --purge",
	SyncSelect:               "Select indices to sync",
	SyncCompleted:            "Sync completed in: %s",
	SyncNotCached:            "index %s is required and not cached yet; run `vulncheck offline sync --add %s` first",
	SyncPrompt:               "Index %s is required and not cached yet. Do you want to download it?",
	PackagesExpectOneCVE:     "expected one CVE id, got %d",

	// Authentication.
	LoginInvalidChoice:       "Invalid choice",
	LoginTokenPrompt:         "Enter your authentication token",
	LoginTokenVerifyFailed:   "Token verification failed: %v",
	LoginTokenInvalid:        "Invalid token specified",
	LoginWebUnavailable:      "this method is not available, try vulncheck auth login token",
	LoginWebLaunching:        "Attempting to launch console.vulncheck.com in your browser...",
	LoginWebAwaiting:         " Awaiting Verification...",
	LoginWebDenied:           "request denied",
	LoginEnvSet:              "%s is set, so the CLI already authenticates with it and `auth login` would have no effect",
	LoginEnvSetShadowedHint:  "a different token is already saved in your config file. To use it, %s, or keep using the environment token as-is.",
	LoginEnvSetHint:          "nothing to do if that is the token you want. To store a different credential in the config file instead, %s first.",
	LoginSelectMethod:        "Select an authentication method",
	LoginMethodWeb:           "Login with a web browser (Does not work with Safari)",
	LoginMethodToken:         "Paste an authentication token",
	LoginSelectFailed:        "Failed to select authentication method: %v",
	LoginExistingToken:       "You currently have a token saved. Do you want to invalidate it first?",
	Yes:                      "Yes",
	No:                       "No",
	LoginRemoveFailed:        "Failed to remove token from config",
	LoginTokenRemovedInvalid: "Token was not valid, removing from config",
	LoginTokenInvalidated:    "Token invalidated successfully",
	LoginVerifying:           " Verifying token...",
	LoginVerifiedEnv:         "Verified as %s (%s) using the token from %s; config file not modified",
	LoginSaveFailed:          "Failed to save token: %v",
	LoginAuthenticated:       "Authenticated as %s (%s)",
	LogoutEnvSet:             "%s is set; `auth logout` cannot unset an environment variable",
	LogoutEnvSetShadowedHint: "to revoke and remove the token saved in your config file, %s, then run `vulncheck auth logout` again.",
	LogoutEnvSetHint:         "to stop using it, %s; revoke it with `vulncheck token remove <id>` if it should no longer work.",
	AuthStatusEnvVar:         "%s environment variable",
	AuthStatusConfigFile:     "config file",
	AuthStatusTokenRejected:  "token rejected by server",
	AuthStatusOverriding:     "%s is overriding a different token saved in your config file.",
	UnsetHintOne:             "clear %s from your environment",
	UnsetHintMany:            "clear %s and %s from your environment",
	AuthHintShadowed:         "the token in use came from %s, which overrides the different token saved in your config file. To use the saved one, %s.",
	AuthHintEnvNotConfig:     "the token in use came from %s, not your config file.",
	AuthHintEnv:              "the token in use came from %s.",
	HintLabel:                "hint: %s\n",
	AuthHelpGitHubActions: heredoc.Doc(`
		vulncheck: To use VulnCheck CLI in a GitHub Actions workflow, set the VULNCHECK_API_TOKEN environment variable. Example:
		  env:
		    VULNCHECK_API_TOKEN: ${{ secrets.VULNCHECK_API_TOKEN }}
		Substitute your own secret name; vulncheck-oss/action uses VC_TOKEN, which is also still accepted.
		Note that a secret that does not exist expands to an empty string, which reads here as no token at all.
	`),
	AuthHelpCI: heredoc.Doc(`
		vulncheck: To use VulnCheck CLI in automation, set the VULNCHECK_API_TOKEN environment variable.
	`),
	AuthHelpDefault: heredoc.Doc(`
		To get started with VulnCheck CLI, please run: vulncheck auth login
		Alternatively, populate the VULNCHECK_API_TOKEN environment variable with a VulnCheck token acquired from the portal at https://console.vulncheck.com/token.
	`),

	// Error messages the classifier gives API and network failures.
	ErrCancelled:         "cancelled",
	ErrUnauthorizedToken: "unauthorized: token is missing or invalid",
	ErrPaymentRequired:   "payment required: this endpoint is not included in your subscription",
	ErrForbidden:         "forbidden: token lacks permission for this resource",
	ErrNotFound:          "not found",
	ErrRateLimited:       "rate limit exceeded; please retry later",
	ErrNetwork:           "network error: %s",
	ErrRequestFailed:     "request failed: %s",
	ErrDNS:               "dns lookup failed: %s",

	// Scan.
	ScanEnrichWithInput: "--enrich has no effect when reading a pre-built SBOM via --sbom-input-file",
	ScanEnrichOffline:   "--enrich requires network access and cannot be combined with --offline",
	ScanLoadingSbom:     "Loading SBOM from %s",
	ScanLoadedSbom:      "Loaded SBOM from %s",
	ScanCpeOnlineSoon:   "CPE extraction/scanning for online mode is coming soon",
	ScanSavingSbom:      "Saving SBOM to %s",
	ScanSbomSaved:       "SBOM saved to %s",
	ScanSavingResults:   "Saving results to %s",
	ScanResultsSaved:    "Results saved to %s",
	ScanSbomOnlyDone:    "SBOM generation completed successfully",
	ScanFlagOffline:     "Use offline mode to find CVEs - requires indices to be cached",
	ScanFlagOfflineMeta: "Use with offline mode to populate CVE metadata - requires the vulncheck-nvd2 index to be cached",
	ScanFlagWarnOnIndex: "When an index is not present locally, show a warning instead of shutting down",
	ScanFlagDisableUI:   "Disable interactive UI elements (progress bars, spinners)",

	// Tokens.
	TokenFlagAllowStdout:    "Include the newly-created token in the stdout JSON. Off by default: the token is written to stderr on its own line, so `> file.json` capture never contains the secret.",
	TokenFlagLimit:          "Page size; 0 uses the server default",
	TokenFlagPage:           "1-based page number; 0 starts at the first page",
	TokenFlagAll:            "Auto-paginate through every page and emit one combined list",
	TokenBrowseNeedsTTY:     "token browse requires an interactive terminal; use `vulncheck token list --json` instead",
	TokenNotFound:           "selected token not found",
	TokenLabelPrompt:        "Enter a label for the new token",
	TokenCreated:            "Token created",
	TokenCopyNow:            "Your new token (copy it now, it won't be shown again):",
	PressEnter:              "Press Enter to continue...",
	TokenDetails:            "Token Details",
	LabelSource:             "Source:",
	LabelLocation:           "Location:",
	LabelLastActivity:       "Last Activity:",
	TokenChooseAction:       "Choose an action",
	TokenActionBack:         "Go back to token list",
	TokenActionDelete:       "Delete token",
	TokenActionQuit:         "Quit",
	TokenInvalidAction:      "invalid action",
	TokenDeleteConfirm:      "Are you sure you want to delete token %s?",
	TokenDeleteIrreversible: "This action cannot be undone.",

	// Upgrade.
	UpgradeFlagForce:              "Force upgrade even if already on the latest version",
	UpgradeFlagVersion:            "Upgrade to a specific version (e.g., 1.0.0)",
	UpgradeFetchLatestFailed:      "failed to fetch latest release: %v",
	UpgradeFetchVersionFailed:     "failed to fetch release for version %s: %v",
	UpgradeInvalidCurrent:         "invalid current version: %v",
	UpgradeInvalidLatest:          "invalid latest version: %v",
	UpgradePlatformAssetFailed:    "failed to determine platform asset: %v",
	UpgradeAssetNotFound:          "asset %s not found in release %s",
	UpgradeInstallFailed:          "failed to download and install: %v",
	UpgradeFromDev:                "🔄 Upgrading from development build to %s...\n",
	UpgradeFromTo:                 "🔄 Upgrading from %s to %s...\n",
	UpgradeForceFromDev:           "🔄 Force upgrading from development build to %s...\n",
	UpgradeForceFromTo:            "🔄 Force upgrading from %s to %s...\n",
	UpgradeAlreadyLatest:          "✅ Already on the latest version (%s)\n",
	UpgradeSuccess:                "✅ Successfully upgraded to version %s!\n",
	UpgradeChangelog:              "🔗 Changelog: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeDownloading:            "📥 Downloading %s...\n",
	UpgradeChecksumVerified:       "🔒 Verified SHA-256 checksum\n",
	UpgradeExtracting:             "📦 Extracting %s...\n",
	UpgradeBackupCreated:          "💾 Created backup at %s\n",
	UpgradeInstalling:             "🔧 Installing new binary...\n",
	UpgradeInitiated:              "✅ Upgrade process initiated. The binary will be replaced momentarily.\n",
	UpgradeCheckingCurrent:        "Checking current version",
	UpgradeCurrentDev:             "Current version: %s (development build)",
	UpgradeCurrent:                "Current version: %s",
	UpgradeFetchingLatest:         "Fetching latest release from GitHub",
	UpgradeLatestAvailable:        "Latest version available: %s",
	UpgradeCheckingPlatform:       "Checking platform compatibility",
	UpgradePlatformUnavailable:    "Platform-specific release (%s) not available",
	UpgradePlatformFound:          "Platform asset found: %s",
	UpgradePlatformUnavailableFor: "⚠️  Platform-specific release (%s) not available for version %s\n",
	UpgradeLatestStable:           "💡 Latest stable release is %s\n",
	UpgradeReleaseNotes:           "🔗 Release notes: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeRunLatestInstall:       "💡 Run 'vulncheck upgrade latest' to install the latest stable version",
	UpgradeAvailable:              "⬆️  Update available! You can upgrade from %s to %s\n",
	UpgradeRunLatestUpdate:        "💡 Run 'vulncheck upgrade latest' to update to the latest version",
	UpgradeRunningLatest:          "✅ You are running the latest version (%s)\n",
	UpgradeRunningNewer:           "🚧 You are running a newer version (%s) than the latest release (%s)\n",

	// Table column headers and other terminal UI text.
	ColName:             "Name",
	ColTitle:            "Title",
	ColDescription:      "Description",
	ColBackup:           "Backup",
	ColWritten:          "Written",
	ColFeed:             "Feed",
	ColAffected:         "Affected",
	ColRefs:             "Refs",
	ColUpdated:          "Updated",
	ColAvailable:        "Available",
	ColSource:           "Source",
	ColLocation:         "Location",
	ColLastActivity:     "Last Activity",
	ColPart:             "Part",
	ColVendor:           "Vendor",
	ColProduct:          "Product",
	ColVersion:          "Version",
	ColUpdate:           "Update",
	ColEdition:          "Edition",
	ColType:             "Type",
	ColNamespace:        "Namespace",
	ColQualifiers:       "Qualifiers",
	ColSubpath:          "Subpath",
	ColDetection:        "Detection",
	ColFixedVersion:     "Fixed Version",
	ColFixed:            "Fixed",
	ColCVSSBase:         "CVSS Base",
	ColCVSSTemporal:     "CVSS Temporal",
	ColIndex:            "Index",
	ColLastSync:         "Last Sync",
	ColSize:             "Size",
	CellYes:             "yes",
	CellNo:              "no",
	DownloadError:       "Error downloading: %s\n",
	DownloadProgressOf:  "downloading %s: %d/%d bytes\n",
	DownloadProgress:    "downloading %s: %d bytes\n",
	PressAnyKey:         "Press any key to quit",
	ProgressStartFailed: "Could not start progress: %v",
	Initializing:        "Initializing...",
	BrowsingIndex:       "Browsing index: %s",
}
