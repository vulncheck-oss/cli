package i18n

import "github.com/MakeNowJust/heredoc/v2"

// ZhTw is the Traditional Chinese (Taiwan) copy. Empty fields fall back to En.
var ZhTw = Copy{
	AboutInfo: heredoc.Doc(`
					VulnCheck CLI 是 VulnCheck API 的命令列介面
					如需進一步了解我們的產品，請造訪 https://vulncheck.com
					API 文件請參閱 https://docs.vulncheck.com
	`),
	InteractiveOnly: "此指令為互動式指令，無法在 CI 環境中執行，請改用 %s",
	RootShort:       "VulnCheck CLI。",
	RootLong:        "順暢地使用 VulnCheck API。",

	CoreCommandsGroup: "核心指令",
	FlagHelp:          "顯示指令說明",
	FlagJSON:          "在 stdout 輸出 JSON；資訊與進度訊息會導向 stderr",
	FlagQuiet:         "隱藏資訊訊息（錯誤與酬載仍會輸出）",
	FlagNoColor:       "停用 ANSI 色彩輸出（亦遵循 NO_COLOR 環境變數）",
	FlagNoInteractive: "停用 TUI 提示與確認；無介面／CI 環境中必須使用",

	VersionShort:  "顯示目前版本、建置日期與變更日誌 URL",
	CommandsShort: "以 JSON 格式輸出指令樹，供代理程式／技能探索可用功能",

	OfflineShort:          "離線指令",
	OfflineSyncShort:      "同步索引",
	OfflineSyncLong:       "同步索引以供離線使用",
	OfflineSyncFlagChoose: "即使已有快取的索引，仍提示選擇要同步的索引",
	OfflineSyncFlagAdd:    "新增要同步的指定索引，以逗號分隔",
	OfflineSyncFlagRemove: "從同步中移除指定索引",
	OfflineSyncFlagPurge:  "清除所有已快取的索引",
	OfflineSyncFlagForce:  "強制同步，即使索引已是最新狀態",
	OfflinePurlShort:      "離線 PURL 查詢",
	OfflinePurlLong:       "透過 PURL 格式搜尋離線套件資料",
	OfflineCpeShort:       "離線 CPE 查詢",
	OfflineCpeLong:        "透過 CPE 格式搜尋離線套件資料",
	OfflineCpeFlagStats:   "僅輸出統計資料",

	OfflineIpintelShort:      "IP 情資 離線搜尋",
	OfflineIpintelLong:       "搜尋離線 IP 情資 資料",
	OfflineIpintelAliasShort: "IP 情資 離線搜尋（%d 天期間）",
	OfflineIpintelAliasLong:  "搜尋 %d 天期間的離線 IP 情資 資料",
	IpintelFlagCountry:       "依國家篩選",
	IpintelFlagASN:           "依 ASN 篩選",
	IpintelFlagCIDR:          "依 CIDR 篩選",
	IpintelFlagCountryCode:   "依國家代碼篩選",
	IpintelFlagHostname:      "依主機名稱篩選",
	IpintelFlagID:            "依 ID 篩選",

	AuthShort:       "透過 VulnCheck 入口網站驗證 vulncheck",
	AuthStatusShort: "檢查驗證狀態",
	AuthStatusLong:  "檢查您目前是否已通過驗證，若已驗證則顯示帳戶資訊",
	AuthLoginShort:  "透過 VulnCheck 入口網站進行驗證",
	AuthLoginLong: heredoc.Docf(`
			使用 VulnCheck 帳戶進行驗證。

			預設的驗證方式為網頁瀏覽器流程。

			您也可以使用 %[1]stoken%[1]s 直接指定已發放的權杖。

			此外，vulncheck 也會使用 %[1]sVULNCHECK_API_TOKEN%[1]s 環境變數中的驗證權杖。
			此方式最適合在自動化等「無介面」情境中使用 vulncheck。
		`, "`"),
	AuthLoginExample: heredoc.Doc(`
			# 開始互動式驗證
			$ vulncheck auth login

			# 傳入權杖以向 vulncheck.com 進行驗證
			$ vulncheck auth login token vulncheck_******************
	`),
	AuthLoginErrorCI: "此指令為互動式指令，無法在 CI 環境中執行，請改用 VULNCHECK_API_TOKEN 環境變數",

	AuthLoginToken: "使用驗證權杖連結 VulnCheck 帳戶",
	AuthLoginWeb:   "使用網頁瀏覽器登入 VulnCheck 帳戶",

	AuthLogoutShort:             "撤銷並移除您目前的驗證權杖",
	AuthLogoutTokenRemoved:      "權杖已撤銷並移除",
	AuthLogoutErrorFailed:       "移除權杖失敗",
	AuthLogoutErrorInvalidToken: "權杖無效，正在從設定中移除",

	FlagSaveResults:      "將結果儲存為檔案",
	FlagOutputJson:       "以 JSON 格式輸出結果",
	FlagSpecifyFile:      "指定儲存結果的檔案",
	FlagSpecifySbomFile:  "指定儲存 SBOM 掃描的檔案",
	FlagSpecifySbomInput: "指定要掃描的現有 SBOM 檔案，而非從資料夾產生",
	FlagSpecifySbomOnly:  "不執行掃描，僅產生 SBOM 檔案",
	FlagIncludeCpes:      "包含並掃描 CPE",
	FlagListView:         "basic（預設）或 full；full 會加入每個項目的說明。以 view 傳遞給 API",
	FlagEnrich:           "以本機與線上來源（例如 proxy.golang.org、Maven Central、NPM、PyPI）的額外中繼資料擴充產生的 SBOM。以逗號分隔範圍；支援的值：all、golang、java、javascript、python。加上 '-' 前綴可排除（例如 all,-java）。預設停用；啟用後會增加執行時間並需要網路連線。無法與 --offline 或 --sbom-input-file 併用。",
	SavingResultsStart:   "正在將結果儲存至 %s",
	SavingResultsEnd:     "結果已儲存至 %s",

	TokenShort: "管理權杖",

	ListTokensShort: "列出權杖",
	ListTokensFull:  "列出 %d 個權杖",
	BrowseTokens:    "瀏覽 %d 個權杖，按 ESC 或 q 離開，按 c 建立權杖",

	BrowseTokensShort: "以互動方式瀏覽權杖",

	CreateTokenShort:         "建立權杖",
	CreateTokenSuccess:       "已成功建立權杖 %s：%s",
	CreateTokenLabelRequired: "權杖標籤遺失或無效",

	RemoveTokenShort:      "移除權杖",
	RemoveTokenSuccess:    "已成功移除權杖 %s",
	RemoveTokenIDRequired: "權杖 ID 遺失或無效",

	IndicesShort: "檢視索引",

	ListIndicesShort:  "列出索引",
	ListIndicesSearch: "列出符合 \"%[2]s\" 的 %[1]d 個索引",
	ListIndicesFull:   "列出 %d 個索引",

	BrowseIndicesShort:  "瀏覽索引",
	BrowseIndicesSearch: "列出符合 \"%[2]s\" 的 %[1]d 個索引",
	BrowseIndicesFull:   "列出 %d 個索引",

	IndexShort:            "瀏覽或列出索引",
	IndexListShort:        "列出指定索引的文件",
	IndexBrowseShort:      "以互動方式瀏覽索引的文件",
	IndexErrorRequired:    "必須提供索引名稱",
	IndexFlagFullResponse: "輸出完整回應",

	AdvisoryShort:       "以 CVE Record Format 5.2 查詢公告（api /v4）",
	AdvisoryFeedsShort:  "列出可用於篩選的公告資料來源（GET /v4/advisory/list）",
	AdvisoryFeedsSearch: "列出符合 \"%[2]s\" 的 %[1]d 個公告資料來源",
	AdvisoryFeedsFull:   "列出 %d 個公告資料來源",
	AdvisoryListShort:   "列出公告紀錄（GET /v4/advisory）",
	AdvisoryBrowseShort: "以互動方式瀏覽公告紀錄（GET /v4/advisory）",
	AdvisoryFound:       "%d／%d 筆公告紀錄",

	NvdShort:            "查詢相容於 NVD API 2.0 的端點（api /rest/json）",
	NvdCvesShort:        "搜尋 CVE（GET /rest/json/cves/2.0）",
	NvdCveHistoryShort:  "搜尋 CVE 變更歷程（GET /rest/json/cvehistory/2.0）",
	NvdCpesShort:        "搜尋 CPE 字典（GET /rest/json/cpes/2.0）",
	NvdCpeMatchShort:    "搜尋 CPE 比對條件（GET /rest/json/cpematch/2.0）",
	NvdSourceShort:      "列出資料來源（GET /rest/json/source/2.0）",
	NvdFound:            "%d／%d 筆結果",
	NvdNextCursor:       "下一頁：--cursor %s",
	NvdFlagFullResponse: "輸出完整的 NVD 回應，包含 totalResults 與 nextCursor",

	PackageIntelVulnerabilityPackagesShort: "列出受 CVE 影響的套件",
	PackageIntelVulnerabilityPackagesLong: heredoc.Doc(`
		列出 CVE 在各發行版與程式語言生態系中影響的套件。

		每個套件一列，顯示 CVE 對其記載的內容：status、fixed_version、
		affected_range 與 remediations。預設僅列出 affected 與
		under_investigation 的列；--status all 會列出所有狀態。

		GET /package-intel/v1/vulnerabilities/{id}/packages。需要 Package
		Intelligence 權限。
	`),
	PackageIntelFound:                   "%d 個套件",
	PackageIntelFoundAll:                "%d 個套件，共 %d 頁",
	PackageIntelNextCursor:              "下一頁：--cursor %s",
	PackageIntelCoverage:                "涵蓋範圍：已涵蓋 %d／%d 個生態系",
	PackageIntelNotCovered:              "未涵蓋：%s",
	PackageIntelFlagEcosystem:           "僅限這些生態系，以目錄 ID 或別名指定（可重複或以逗號分隔），例如 maven,pypi,debian",
	PackageIntelFlagStatus:              "要列出的狀態，以逗號分隔：affected、fixed、not_affected、under_investigation 或 all（預設 affected,under_investigation）",
	PackageIntelFlagRelease:             "發行版版本，依 GET /package-intel/v1/ecosystems/{eco} 列出的格式，例如 22.04、9、leap-15.6（僅限發行版；不會比對程式語言的列）",
	PackageIntelFlagBinary:              "每個二進位套件一列，而非每個原始碼套件一列（僅限發行版；程式語言的列不變）",
	PackageIntelFlagLimit:               "每頁列數，1 至 1000（API 預設 100）",
	PackageIntelFlagCursor:              "從 next_cursor 值繼續",
	PackageIntelFlagAll:                 "透過 next_cursor 自動分頁，並輸出單一合併的資料陣列",
	PackageIntelFlagFullResponse:        "輸出完整的回應封裝，包含 _meta.coverage 與 next_cursor",
	PackageIntelHintRoleRequired:        "您的權杖沒有 Package Intelligence 權限。",
	PackageIntelShort:                   "Package Intelligence 查詢（api /package-intel/v1）",
	PackageIntelVulnerabilitiesShort:    "依漏洞查詢 Package Intelligence（api /package-intel/v1/vulnerabilities）",
	PackageIntelFlagEntitlements:        "您安裝來源的付費通道，以逗號分隔，例如 ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts；其修正會計入 fixed_version",
	PackageIntelWalkStopped:             "提前停止：API 重複了游標或傳回空白頁面；其餘內容可能缺漏（next_cursor %s）",
	PackageIntelEcosystemsShort:         "Package Intelligence 目錄（api /package-intel/v1/ecosystems）",
	PackageIntelEcosystemsListShort:     "列出 Package Intelligence 涵蓋的生態系",
	PackageIntelEcosystemsGetShort:      "依 ID 或別名顯示單一生態系",
	PackageIntelEcosystemsPackagesShort: "分頁瀏覽單一生態系已儲存的套件",
	PackageIntelEcosystemsBackupShort:   "下載單一生態系的資料集",
	PackageIntelEcosystemsBackupLong: heredoc.Doc(`
		將單一生態系的資料集（包含所有分段）下載到 --dir。

		每個分段都會以 API 提供的 sha256 進行檢查；只要有分段不相符，指令就會失敗，
		且不會變更任何既有檔案。--urls 會輸出已簽署的下載 URL，而不進行下載。

		GET /package-intel/v1/ecosystems/{eco}/backup。需要 Package Intelligence
		權限。
	`),
	PackageIntelPackagesShort:    "依套件查詢 Package Intelligence（api /package-intel/v1/packages）",
	PackageIntelPackagesGetShort: "依 purl 或成品雜湊查詢單一套件版本",
	PackageIntelPackagesGetLong: heredoc.Doc(`
		依 purl 或成品的檢查碼查詢單一套件版本。以 pkg: 開頭的引數視為 purl，
		其餘皆視為雜湊。

		結果為空不一定代表沒有問題：當 API 沒有該版本的紀錄時，會表示尚無定論，
		此指令也會發出警告。預設只列出 affected 與 under_investigation 的漏洞；
		--status all 會列出所有狀態。

		GET /package-intel/v1/packages。需要 Package Intelligence 權限。
	`),
	PackageIntelPackagesBatchShort: "依 purl 或成品雜湊查詢多個套件版本",
	PackageIntelPackagesBatchLong: heredoc.Doc(`
		一次查詢多個套件版本，來源可為引數、--from-file 或 stdin，每行一筆。
		以 pkg: 開頭的輸入視為 purl，其餘皆視為雜湊。每次請求會送出 100 個 purl
		或 1,000 個雜湊。

		輸出為相符的紀錄；不相符的輸入筆數會輸出到 stderr，--full 則會保留
		_meta.unmatched。只要有一個 purl 是 API 無法讀取的，或不在涵蓋的生態系內，
		該次請求就會整個失敗。

		POST /package-intel/v1/packages/batch。需要 Package Intelligence 權限。
	`),
	PackageIntelFilesShort:    "依檔案查詢 Package Intelligence（api /package-intel/v1/files）",
	PackageIntelFilesGetShort: "依雜湊、套件或 CVE 查詢有漏洞的檔案",
	PackageIntelFilesGetLong: heredoc.Doc(`
		以下列三種方式之一查詢有漏洞的檔案：

		  --hash   包含此檔案的套件版本
		  --purl   此套件版本中所有有漏洞的檔案
		  --cve    所有可佐證此 CVE 的檔案，一次一頁

		--cve 搭配 --hash 或 --purl 時，只保留指明該 CVE 的相符項目。
		--cursor、--limit 與 --all 僅適用於單獨使用 --cve 的情況。

		GET /package-intel/v1/files。需要 Package Intelligence 權限。
	`),
	PackageIntelFilesBatchShort:   "查詢多個檔案雜湊，每次請求 1,000 個",
	PackageIntelStatusShort:       "顯示 Package Intelligence 與各資料集的健康狀態",
	PackageIntelOpenAPIShort:      "輸出 Package Intelligence 的 OpenAPI 文件",
	PackageIntelEcosystemsFound:   "%d 個生態系",
	PackageIntelVersionsFound:     "%d 個套件版本",
	PackageIntelFilesFound:        "%d 個檔案",
	PackageIntelFilesFoundAll:     "%d 個檔案，共 %d 頁",
	PackageIntelMatch:             "相符：%s",
	PackageIntelUndetermined:      "未確定，不可視為沒有問題：%s",
	PackageIntelBatchSkipped:      "未送出：%d 個 purl 的類型不在任何生態系的涵蓋範圍內（計為不相符）：%s",
	PackageIntelBatchUndetermined: "%s：未確定，不可視為沒有問題：%s",
	PackageIntelBackupDownloaded:  "已將 %d 個檔案下載到 %s；沒有 sha256 的分段未經檢查",
	PackageIntelUndecided:         "尚無定論（match：%s）：沒有任何紀錄可回答此版本，因此結果為空不代表沒有問題",
	PackageIntelReputation:        "%[1]s 被 %[3]s 標記為 %[2]s",
	PackageIntelBatchMatched:      "%[2]d 筆輸入中有 %[1]d 筆相符",
	PackageIntelBatchUnmatched:    "%d 筆輸入不相符；--full 會將其列在 _meta.unmatched 中",
	PackageIntelStatusNotOK:       "Package Intelligence 狀態為 %s：%s",
	PackageIntelBackupInfo:        "%s 備份：%d 個檔案，產生於 %s",
	PackageIntelBackupFile:        "正在下載 %s",
	PackageIntelBackupNoSHA256:    "%s：API 未提供 sha256，因此未經檢查",
	PackageIntelBackupComplete:    "已將 %d 個檔案下載到 %s 並完成檢查",
	PackageIntelFlagKind:          "僅限此類別：language 或 os",
	PackageIntelFlagName:          "僅限此名稱的套件",
	PackageIntelFlagNamespace:     "僅限此命名空間中的套件",
	PackageIntelFlagBrowseCVE:     "僅限受某個 CVE 影響的套件，例如 CVE-2021-44228",
	PackageIntelFlagArch:          "發行版架構，例如 amd64, x86_64（僅限發行版）",
	PackageIntelFlagUpdatedSince:  "僅限自此 RFC 3339 時間以來更新的套件，例如 2026-12-01T00:00:00Z",
	PackageIntelFlagAlgorithm:     "長度無法判別時使用的雜湊演算法：md5、sha1、sha256、sha512 或 blake2b-256",
	PackageIntelFlagPackageType:   "source 或 binary（僅限發行版）",
	PackageIntelFlagFromFile:      "從檔案讀取輸入，每行一筆（略過 # 註解與空白行）",
	PackageIntelFlagHash:          "檔案的 SHA-1、Git blob SHA-1 或 SHA-256",
	PackageIntelFlagPurl:          "套件版本的 purl",
	PackageIntelFlagFilesCVE:      "CVE ID，例如 CVE-2021-44228",
	PackageIntelFlagFileEcosystem: "僅限此生態系中的相符項目",
	PackageIntelFlagTier:          "證據層級，以逗號分隔：fix-commit、distro-patch、version-diff、whole-release 或 all（預設 fix-commit,distro-patch）",
	PackageIntelFlagDir:           "下載目的地目錄",
	PackageIntelFlagURLs:          "輸出已簽署的下載 URL，而不進行下載",

	BackupShort: "取得或下載大量封存檔",
	BackupLong: heredoc.Doc(`
		取得或下載大量封存檔。

		  backup url|download <index>           v3，索引的原生紀錄
		  backup advisory url|download <feed>   v4，CVE 5.2 紀錄，每個 CVE 一筆
	`),
	BackupListShort:     "列出有可用備份的索引",
	BackupListFull:      "列出 %d 個備份",
	BackupUrlShort:      "取得索引備份的臨時簽署 URL",
	BackupDownloadShort: "下載索引的備份",

	BackupDownloadInfo:     "正在下載 %s 的備份，建立於 %s",
	BackupDownloadProgress: "正在將備份下載為 %s",
	BackupDownloadComplete: "備份下載成功",

	BackupAdvisoryShort:         "下載 v4 公告資料來源備份",
	BackupAdvisoryOverwrite:     "%s 的名稱中沒有時間戳記；重複下載會直接覆蓋該檔案",
	BackupAdvisoryListShort:     "列出有可用備份的公告資料來源（GET /v4/backup）",
	BackupAdvisoryListFull:      "列出 %d 個公告資料來源備份",
	BackupAdvisoryUrlShort:      "取得公告資料來源備份的臨時簽署 URL（GET /v4/backup/{feed}）",
	BackupAdvisoryDownloadShort: "下載公告資料來源備份（GET /v4/backup/{feed}）",
	BackupAdvisoryDownloadInfo:  "正在下載 %s 的公告資料來源備份",
	BackupAdvisoryErrorRequired: "必須提供資料來源名稱",
	BackupAdvisoryUnavailable:   "資料來源 '%s' 目前沒有可用的備份",

	CpeShort:               "查詢與指定 CPE 相關的 CVE",
	CpeExample:             "vulncheck cpe \"%s\"",
	CpeNoCves:              "找不到 CPE %s 的 CVE",
	CpeCvesFound:           "找到 %[1]d 個 CPE %[2]s 的 CVE",
	CpeErrorSchemeRequired: "必須提供 CPE 字串",

	PurlShort:               "查詢與指定 PURL 相關的 CVE 或漏洞",
	PurlExample:             "vulncheck purl \"%s\"",
	PurlErrorSchemeRequired: "必須提供 PURL 字串",

	PurlNoVulns:    "找不到 PURL %s 的漏洞",
	PurlVulnFound:  "找到 1 個 PURL %s 的漏洞",
	PurlVulnsFound: "找到 %d 個 PURL %s 的漏洞",
	PurlMalicious:  "PURL %s 已被標記為惡意（來源：%s）",

	RuleShort:                 "查詢 初始存取情資 的指定規則",
	RuleErrorRequired:         "必須提供規則名稱",
	RuleExample:               "vulncheck rule \"%s\" \nvulncheck rule \"%s\"",
	RuleErrorRuleNameRequired: "必須提供規則名稱",

	TagShort:                "列出 IP 情資 標籤",
	TagExample:              "vulncheck tag \"%s\"",
	TagErrorTagNameRequired: "必須提供標籤名稱",

	PdnsShort:                 "列出 IP 情資 Protective DNS 紀錄",
	PdnsExample:               "vulncheck pdns \"%s\"",
	PdnsErrorListNameRequired: "必須提供清單名稱",

	ScanShort:                   "掃描目錄中的漏洞",
	ScanExample:                 "vulncheck scan /path/to/directory",
	ScanSbomStart:               "正在產生 SBOM",
	ScanSbomLoad:                "正在載入 SBOM 檔案 %s",
	ScanSbomEnd:                 "SBOM 已產生",
	ScanSbomLoaded:              "SBOM 檔案已載入",
	ScanExtractPurlStart:        "正在擷取 PURL",
	ScanExtractPurlEnd:          "已擷取 %d 個 PURL",
	ScanScanPurlStart:           "正在掃描 PURL",
	ScanScanPurlStartOffline:    "[OFFLINE] 正在掃描 PURL",
	ScanScanPurlProgress:        "正在掃描 PURL [%d/%d]",
	ScanScanPurlProgressOffline: "[OFFLINE] 正在掃描 PURL [%d/%d]",
	ScanScanPurlEnd:             "掃描 PURL：在 %[2]d 個套件中發現 %[1]d 個漏洞",
	ScanScanPurlEndPartial:      "掃描 PURL：在 %[2]d／%[3]d 個套件中發現 %[1]d 個漏洞",
	ScanUnprocessed:             "%[2]d 個元件中有 %[1]d 個無法評估，未計入上述結果：",
	ScanUnprocessedMore:         "  ……另有 %d 個（完整清單請參閱掃描輸出檔案）",
	ScanMalicious:               "被標記為惡意的元件（%d）：",
	ScanScanPurlEndOffline:      "[OFFLINE] 掃描 PURL：在 %[2]d 個套件中發現 %[1]d 個漏洞",

	ScanScanCpeStartOffline:    "[OFFLINE] 正在掃描 CPE",
	ScanScanCpeProgressOffline: "[OFFLINE] 正在掃描 CPE [%d/%d]",
	ScanScanCpeEndOffline:      "[OFFLINE] 掃描 CPE：在 %[2]d 個 CPE 中發現 %[1]d 個漏洞",

	ScanExtractCpeStart: "正在擷取 CPE",
	ScanExtractCpeEnd:   "已擷取 %d 個 CPE",

	ScanVulnMetaStart: "正在取得漏洞中繼資料",
	ScanVulnMetaEnd:   "已取得漏洞中繼資料",

	ScanVulnOfflineMetaStart: "[OFFLINE] 正在取得漏洞中繼資料",
	ScanVulnOfflineMetaEnd:   "[OFFLINE] 已取得漏洞中繼資料",

	ScanVulnOfflineMetaUnavailable: "由於 vulncheck-nvd2 索引尚未快取，無法取得 CVSS 分數、KEV 狀態與說明。請執行：vulncheck offline sync --add vulncheck-nvd2",

	ScanNoCvesFound:            "在 %d 個套件中未發現漏洞",
	ScanBenchmark:              "掃描完成，耗時 %s",
	ScanErrorDirectoryRequired: "錯誤：必須提供目錄",

	UpgradeShort: "將 vulncheck CLI 升級至最新版本",
	UpgradeLong: heredoc.Doc(`
			從 GitHub releases 下載並安裝適用於您平台的二進位檔，
			將 vulncheck CLI 升級至最新版本。
		`),

	UpgradeLatestShort: "升級至最新版本",
	UpgradeLatestLong:  "將 CLI 升級至最新版本。",

	UpgradeStatusShort: "檢查升級狀態",
	UpgradeStatusLong:  "檢查是否有新版本的 CLI 可用。",

	ErrorUnauthorized: "錯誤：未經授權，請嘗試使用以下指令驗證：vulncheck auth login",
	ErrorNoToken:      "找不到權杖。請執行 `vulncheck auth login` 進行驗證，或設定環境變數 `VULNCHECK_API_TOKEN`。",

	OfflineStatusShort: "檢查離線資料庫的狀態",
	OfflineStatusLong:  "檢查離線資料庫的狀態",

	HelpUsage:                    "用法:",
	HelpAliases:                  "別名:",
	HelpExamples:                 "範例:",
	HelpAvailableCommands:        "可用指令:",
	HelpAdditionalCommands:       "其他指令:",
	HelpFlags:                    "旗標:",
	HelpGlobalFlags:              "全域旗標:",
	HelpAdditionalTopics:         "其他說明主題:",
	HelpMoreInfo:                 "執行 \"%s\" 以取得指令的詳細資訊。",
	HelpCommandShort:             "任何指令的說明",
	HelpCommandLong:              "help 可顯示應用程式中任何指令的說明。\n輸入 %[1]s help [path to command] 即可查看完整說明。",
	CompletionShort:              "為指定的 shell 產生自動完成指令碼",
	CompletionLong:               "為指定的 shell 產生 %[1]s 的自動完成指令碼。\n如何使用產生的指令碼，請參閱各子指令的說明。\n",
	CompletionShellShort:         "產生 %s 的自動完成指令碼",
	CompletionFlagNoDescriptions: "停用自動完成的說明",
	CompletionBashLong:           "產生 bash shell 的自動完成指令碼。\n\n此指令碼需要 'bash-completion' 套件。\n若尚未安裝，可透過作業系統的套件管理員安裝。\n\n若要在目前的 shell 工作階段載入自動完成：\n\n\tsource <(%[1]s completion bash)\n\n若要在每個新工作階段載入自動完成，請執行一次：\n\n#### Linux:\n\n\t%[1]s completion bash > /etc/bash_completion.d/%[1]s\n\n#### macOS:\n\n\t%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s\n\n您需要啟動新的 shell，此設定才會生效。\n",
	CompletionZshLong:            "產生 zsh shell 的自動完成指令碼。\n\n若您的環境尚未啟用 shell 自動完成，\n則需要先啟用。您可以執行一次以下指令：\n\n\techo \"autoload -U compinit; compinit\" >> ~/.zshrc\n\n若要在目前的 shell 工作階段載入自動完成：\n\n\tsource <(%[1]s completion zsh)\n\n若要在每個新工作階段載入自動完成，請執行一次：\n\n#### Linux:\n\n\t%[1]s completion zsh > \"${fpath[1]}/_%[1]s\"\n\n#### macOS:\n\n\t%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s\n\n您需要啟動新的 shell，此設定才會生效。\n",
	CompletionFishLong:           "產生 fish shell 的自動完成指令碼。\n\n若要在目前的 shell 工作階段載入自動完成：\n\n\t%[1]s completion fish | source\n\n若要在每個新工作階段載入自動完成，請執行一次：\n\n\t%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish\n\n您需要啟動新的 shell，此設定才會生效。\n",
	CompletionPowershellLong:     "產生 PowerShell 的自動完成指令碼。\n\n若要在目前的 shell 工作階段載入自動完成：\n\n\t%[1]s completion powershell | Out-String | Invoke-Expression\n\n若要在每個新工作階段載入自動完成，請將上述指令的輸出\n加入您的 PowerShell 設定檔。\n",

	// Advisory query flags and validation.
	AdvisoryFlagFeed:            "依公告資料來源名稱篩選（請參閱 'vulncheck advisory feeds'）",
	AdvisoryFlagCve:             "依 CVE ID 篩選，例如 CVE-2019-12255",
	AdvisoryFlagVendor:          "依廠商名稱篩選",
	AdvisoryFlagProduct:         "依產品名稱篩選",
	AdvisoryFlagPlatform:        "依作業系統或平台篩選",
	AdvisoryFlagVersion:         "依產品版本篩選（支援 semver）",
	AdvisoryFlagCpe:             "依 CPE 篩選",
	AdvisoryFlagPurl:            "依套件 URL 篩選",
	AdvisoryFlagPackageName:     "依套件名稱篩選",
	AdvisoryFlagReferenceURL:    "依參考 URL 篩選",
	AdvisoryFlagReferenceTag:    "依參考標籤篩選",
	AdvisoryFlagDescriptionLang: "依描述語言篩選",
	AdvisoryFlagUpdatedAfter:    "在 RFC3339 日期或日期運算式之後更新，例如 now-30d",
	AdvisoryFlagUpdatedBefore:   "在 RFC3339 日期或日期運算式之前更新",
	AdvisoryFlagLimit:           "每頁記錄數（上限 %d，預設 %d）；使用 --all 時忽略",
	AdvisoryFlagPage:            "頁碼；頁碼 x 筆數不得超過 10000",
	AdvisoryFlagCursor:          "從 --full 輸出的 next_cursor 值繼續；不使用 --all 時，這是超出結果範圍的唯一方式",
	AdvisoryFlagStartCursor:     "開始游標分頁，讓 --full 回報可接續的 next_cursor",
	AdvisoryFlagAll:             "以最大每頁筆數（%d）透過游標自動分頁，並輸出所有符合的記錄；不可與 --page 併用",
	AdvisoryFlagFull:            "輸出完整的回應封套，包含 _meta",
	AdvisoryAllWithPage:         "--all 不可與 --page 併用；--all 會透過游標走訪所有頁面",
	AdvisoryAllWithCursor:       "--all 不可與 --cursor 或 --start-cursor 併用；它會自行處理游標分頁",
	AdvisoryAllWithLimit:        "--all 不可與 --limit %d 併用；它一律以最大每頁筆數 %d 走訪",
	FeedNotFound:                "公告資料來源 '%s' 不存在",
	FeedNotFoundSuggest:         "公告資料來源 '%s' 不存在；您是否要找：%s",
	FeedNotFoundPrompt:          "公告資料來源 '%s' 不存在。您要找的是下列其中之一嗎？",
	IndexNotFound:               "索引 '%s' 不存在",
	IndexNotFoundSuggest:        "索引 '%s' 不存在；您是否要找：%s",
	IndexNotFoundPrompt:         "索引 '%s' 不存在。您要找的是下列其中之一嗎？",
	IndexNameRequired:           "必須提供索引名稱",
	IndexInvalidFlagValue:       "--%s 的值無效：%v",
	IndexFlagAll:                "透過 next_cursor 自動分頁，並輸出合併後的單一 data 陣列",

	// Labels for key/value output (r.Stat).
	StatPagesWalked:     "已走訪頁數",
	StatPageSize:        "每頁筆數",
	StatPage:            "頁碼",
	StatPageOf:          "%d / %d",
	StatLimit:           "筆數上限",
	StatNextCursor:      "下一個游標",
	StatResultsFound:    "找到的結果",
	StatResultsFiltered: "找到/篩選後的結果",
	StatSearchDuration:  "搜尋時間",
	StatSeconds:         "%.2f 秒",
	StatVulnsFound:      "找到的漏洞",
	StatTokenSource:     "權杖來源",
	StatFeed:            "資料來源",
	StatCorpus:          "語料庫",
	StatFormat:          "格式",
	StatExpires:         "到期時間",
	StatFilename:        "檔案名稱",
	StatDateAdded:       "新增日期",

	// Batch lookups and lookup flags.
	BatchRequiresJSON: "批次 %s 查詢需要 --json 輸出",
	FlagFromFileCPE:   "從檔案讀取 CPE，每行一個（略過 # 註解與空白行）",
	FlagFromFilePURL:  "從檔案讀取 PURL，每行一個（略過 # 註解與空白行）",
	FlagFromFileList:  "從檔案讀取清單名稱，每行一個",
	FlagFromFileTag:   "從檔案讀取標籤名稱，每行一個",
	RuleResults:       "結果",
	RuleFlagTable:     "以表格輸出",

	// NVD flags.
	NvdFlagResultsPerPage:    "每頁結果數（端點的上限即為其預設值）",
	NvdFlagStartIndex:        "第一筆結果的位移（從 0 起算）",
	NvdFlagCursor:            "游標分頁：第一頁傳入 \"\"，之後傳入每個回應的 nextCursor（請參閱 --full）",
	NvdFlagLastModStart:      "最後修改時間不早於此時間，ISO-8601。需要 --last-mod-end-date",
	NvdFlagLastModEnd:        "最後修改時間不晚於此時間，ISO-8601。需要 --last-mod-start-date",
	NvdFlagCveID:             "單一 CVE ID，例如 CVE-2021-44228",
	NvdFlagCveIDs:            "以逗號分隔的 CVE ID",
	NvdFlagCpeName:           "完整的 CPE 2.3 名稱；組態符合此名稱的 CVE",
	NvdFlagIsVulnerable:      "僅限 --cpe-name 標記為易受攻擊的 CVE",
	NvdFlagVirtualMatch:      "用於比對組態條件的 CPE 2.3 名稱或前綴",
	NvdFlagVersionStart:      "版本下限；需要 --virtual-match-string 與 --version-start-type",
	NvdFlagVersionEnd:        "版本上限；需要 --virtual-match-string 與 --version-end-type",
	NvdFlagBoundType:         "including 或 excluding",
	NvdFlagVulnStatuses:      "以逗號分隔的 vulnStatus 值，例如 Analyzed,Modified",
	NvdFlagCveTag:            "disputed、unsupported-when-assigned 或 exclusively-hosted-service",
	NvdFlagNoRejected:        "排除已拒絕的 CVE",
	NvdFlagHasKev:            "僅限 CISA KEV 目錄中的 CVE",
	NvdFlagVcVulnerableCPEs:  "在每筆記錄中加入 VulnCheck 的扁平 vcVulnerableCPEs 清單",
	NvdFlagPubStart:          "發布時間不早於此時間，ISO-8601。需要 --pub-end-date",
	NvdFlagPubEnd:            "發布時間不晚於此時間，ISO-8601。需要 --pub-start-date",
	NvdFlagSourceIdentifier:  "僅限來自此來源的 CVE，例如 cve@mitre.org",
	NvdFlagHistoryCveID:      "僅限此 CVE 的變更",
	NvdFlagEventName:         "僅限此類型的變更，例如 \"CVE Modified\"",
	NvdFlagChangeStart:       "變更時間不早於此時間，ISO-8601。需要 --change-end-date",
	NvdFlagChangeEnd:         "變更時間不晚於此時間，ISO-8601。需要 --change-start-date",
	NvdFlagCpeNameID:         "依 NVD UUID 指定的單一字典項目",
	NvdFlagCpeMatchString:    "CPE 2.3 名稱或前綴，例如 cpe:2.3:a:apache:log4j",
	NvdFlagMatchCriteriaCpes: "此比對條件 UUID 對應的 CPE 名稱",
	NvdFlagCpeMatchCveID:     "此 CVE 組態中的比對條件",
	NvdFlagMatchCriteriaID:   "依 NVD UUID 指定的單一比對條件",
	NvdFlagSourceOnly:        "僅限具有此識別碼的來源，例如 cve@mitre.org",

	// Offline lookups and sync.
	OfflineIndexRequired:     "需要索引 %s 才能繼續",
	OfflineSearching:         "正在搜尋索引 %s，最後更新於 %s",
	OfflinePurlUnsupportedOS: "尚不支援此作業系統的離線 PURL 查詢，請聯絡 support@vulncheck.com",
	IpintelTimeframeRequired: "需要時間範圍引數：時間範圍（3d、10d 或 30d）",
	IpintelTimeframeInvalid:  "無效的時間範圍：%s。必須是 %v 其中之一",
	IpintelFilterRequired:    "至少需要一個篩選旗標",
	IpintelNotCached:         "此指令需要索引 ipintel-%s，但尚未快取",
	IpintelResultLine:        "%2d. IP: %-15s 國家: %-15s ASN: %-10s ID: %s",
	SyncUnexpectedArg:        "非預期的引數 %q；請使用 --add %s 同步該索引",
	SyncPurged:               "已清除所有快取的索引。",
	SyncNothing:              "沒有要同步的索引；請傳入 --add <name>（可重複）、--remove <name> 或 --purge",
	SyncSelect:               "選擇要同步的索引",
	SyncCompleted:            "同步完成，耗時：%s",
	SyncNotCached:            "需要索引 %s，但尚未快取；請先執行 `vulncheck offline sync --add %s`",
	SyncPrompt:               "需要索引 %s，但尚未快取。要下載嗎？",
	PackagesExpectOneCVE:     "應提供一個 CVE ID，但收到 %d 個",

	// Authentication.
	LoginInvalidChoice:       "無效的選擇",
	LoginTokenPrompt:         "請輸入您的驗證權杖",
	LoginTokenVerifyFailed:   "權杖驗證失敗：%v",
	LoginTokenInvalid:        "指定的權杖無效",
	LoginWebUnavailable:      "無法使用此方法，請改用 vulncheck auth login token",
	LoginWebLaunching:        "正在嘗試於瀏覽器中開啟 console.vulncheck.com...",
	LoginWebAwaiting:         " 正在等待驗證...",
	LoginWebDenied:           "要求遭拒",
	LoginEnvSet:              "已設定 %s，CLI 已使用它進行驗證，因此 `auth login` 不會有任何作用",
	LoginEnvSetShadowedHint:  "您的設定檔中已儲存另一個權杖。若要使用它，請%s，或繼續照常使用環境變數中的權杖。",
	LoginEnvSetHint:          "如果這就是您要的權杖，則無須任何動作。若要改為在設定檔中儲存其他憑證，請先%s。",
	LoginSelectMethod:        "選擇驗證方式",
	LoginMethodWeb:           "使用網頁瀏覽器登入（不支援 Safari）",
	LoginMethodToken:         "貼上驗證權杖",
	LoginSelectFailed:        "無法選擇驗證方式：%v",
	LoginExistingToken:       "您目前已儲存一個權杖。要先將它撤銷嗎？",
	Yes:                      "是",
	No:                       "否",
	LoginRemoveFailed:        "無法從設定中移除權杖",
	LoginTokenRemovedInvalid: "權杖無效，正在從設定中移除",
	LoginTokenInvalidated:    "已成功撤銷權杖",
	LoginVerifying:           " 正在驗證權杖...",
	LoginVerifiedEnv:         "已驗證為 %s（%s），使用的是來自 %s 的權杖；設定檔未變更",
	LoginSaveFailed:          "無法儲存權杖：%v",
	LoginAuthenticated:       "已驗證為 %s（%s）",
	LogoutEnvSet:             "已設定 %s；`auth logout` 無法取消設定環境變數",
	LogoutEnvSetShadowedHint: "若要撤銷並移除設定檔中儲存的權杖，請%s，然後再次執行 `vulncheck auth logout`。",
	LogoutEnvSetHint:         "若要停止使用，請%s；如果它不應再能使用，請以 `vulncheck token remove <id>` 撤銷。",
	AuthStatusEnvVar:         "%s 環境變數",
	AuthStatusConfigFile:     "設定檔",
	AuthStatusTokenRejected:  "伺服器拒絕了權杖",
	AuthStatusOverriding:     "%s 正在覆寫設定檔中儲存的另一個權杖。",
	UnsetHintOne:             "從環境中移除 %s",
	UnsetHintMany:            "從環境中移除 %s 和 %s",
	AuthHintShadowed:         "使用中的權杖來自 %s，它會覆寫設定檔中儲存的另一個權杖。若要使用已儲存的權杖，請%s。",
	AuthHintEnvNotConfig:     "使用中的權杖來自 %s，而非您的設定檔。",
	AuthHintEnv:              "使用中的權杖來自 %s。",
	HintLabel:                "提示：%s\n",
	AuthHelpGitHubActions:    "vulncheck: 若要在 GitHub Actions 工作流程中使用 VulnCheck CLI，請設定 VULNCHECK_API_TOKEN 環境變數。範例：\n  env:\n    VULNCHECK_API_TOKEN: ${{ secrets.VULNCHECK_API_TOKEN }}\n請替換成您自己的 secret 名稱；vulncheck-oss/action 使用 VC_TOKEN，此名稱仍然可用。\n請注意，不存在的 secret 會展開為空字串，在此視同完全沒有權杖。\n",
	AuthHelpCI:               "vulncheck: 若要在自動化流程中使用 VulnCheck CLI，請設定 VULNCHECK_API_TOKEN 環境變數。\n",
	AuthHelpDefault:          "若要開始使用 VulnCheck CLI，請執行：vulncheck auth login\n或者，將從 VulnCheck 入口網站（https://console.vulncheck.com/token）取得的 VulnCheck 權杖設定到 VULNCHECK_API_TOKEN 環境變數。\n",

	// Error messages the classifier gives API and network failures.
	ErrCancelled:         "已取消",
	ErrUnauthorizedToken: "未經授權：權杖遺失或無效",
	ErrPaymentRequired:   "需要付款：您的訂閱不包含此端點",
	ErrForbidden:         "禁止存取：權杖沒有此資源的權限",
	ErrNotFound:          "找不到",
	ErrRateLimited:       "已超過速率限制；請稍後再試",
	ErrNetwork:           "網路錯誤：%s",
	ErrRequestFailed:     "要求失敗：%s",
	ErrDNS:               "DNS 查詢失敗：%s",

	// Scan.
	ScanEnrichWithInput: "透過 --sbom-input-file 讀取預先產生的 SBOM 時，--enrich 不會有作用",
	ScanEnrichOffline:   "--enrich 需要網路連線，無法與 --offline 併用",
	ScanLoadingSbom:     "正在從 %s 載入 SBOM",
	ScanLoadedSbom:      "已從 %s 載入 SBOM",
	ScanCpeOnlineSoon:   "線上模式的 CPE 擷取/掃描即將推出",
	ScanSavingSbom:      "正在將 SBOM 儲存至 %s",
	ScanSbomSaved:       "已將 SBOM 儲存至 %s",
	ScanSavingResults:   "正在將結果儲存至 %s",
	ScanResultsSaved:    "已將結果儲存至 %s",
	ScanSbomOnlyDone:    "SBOM 產生完成",
	ScanFlagOffline:     "使用離線模式尋找 CVE，需要已快取的索引",
	ScanFlagOfflineMeta: "搭配離線模式填入 CVE 中繼資料，需要已快取的 vulncheck-nvd2 索引",
	ScanFlagWarnOnIndex: "本機沒有索引時顯示警告，而非直接結束",
	ScanFlagDisableUI:   "停用互動式 UI 元素（進度列、讀取動畫）",

	// Tokens.
	TokenFlagAllowStdout:    "在 stdout 的 JSON 中包含新建立的權杖。預設為關閉：權杖會以獨立一行寫入 stderr，因此使用 `> file.json` 擷取時絕不會包含此機密。",
	TokenFlagLimit:          "每頁筆數；0 表示使用伺服器預設值",
	TokenFlagPage:           "從 1 起算的頁碼；0 表示從第一頁開始",
	TokenFlagAll:            "自動走訪所有頁面，並輸出合併後的單一清單",
	TokenBrowseNeedsTTY:     "token browse 需要互動式終端機；請改用 `vulncheck token list --json`",
	TokenNotFound:           "找不到選取的權杖",
	TokenLabelPrompt:        "請輸入新權杖的標籤",
	TokenCreated:            "已建立權杖",
	TokenCopyNow:            "您的新權杖（請立即複製，之後不會再顯示）：",
	PressEnter:              "按 Enter 鍵繼續...",
	TokenDetails:            "權杖詳細資料",
	LabelSource:             "來源：",
	LabelLocation:           "位置：",
	LabelLastActivity:       "最後活動：",
	TokenChooseAction:       "選擇動作",
	TokenActionBack:         "返回權杖清單",
	TokenActionDelete:       "刪除權杖",
	TokenActionQuit:         "結束",
	TokenInvalidAction:      "無效的動作",
	TokenDeleteConfirm:      "確定要刪除權杖 %s 嗎？",
	TokenDeleteIrreversible: "此動作無法復原。",

	// Upgrade.
	UpgradeFlagForce:              "即使已是最新版本，仍強制升級",
	UpgradeFlagVersion:            "升級至指定版本（例如 1.0.0）",
	UpgradeFetchLatestFailed:      "無法取得最新版本：%v",
	UpgradeFetchVersionFailed:     "無法取得版本 %s 的發行版本：%v",
	UpgradeInvalidCurrent:         "目前版本無效：%v",
	UpgradeInvalidLatest:          "最新版本無效：%v",
	UpgradePlatformAssetFailed:    "無法判斷平台資產：%v",
	UpgradeAssetNotFound:          "在發行版本 %[2]s 中找不到資產 %[1]s",
	UpgradeInstallFailed:          "下載並安裝失敗：%v",
	UpgradeFromDev:                "🔄 正在從開發版本升級至 %s...\n",
	UpgradeFromTo:                 "🔄 正在從 %s 升級至 %s...\n",
	UpgradeForceFromDev:           "🔄 正在從開發版本強制升級至 %s...\n",
	UpgradeForceFromTo:            "🔄 正在從 %s 強制升級至 %s...\n",
	UpgradeAlreadyLatest:          "✅ 已是最新版本（%s）\n",
	UpgradeSuccess:                "✅ 已成功升級至版本 %s！\n",
	UpgradeChangelog:              "🔗 變更記錄：https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeDownloading:            "📥 正在下載 %s...\n",
	UpgradeChecksumVerified:       "🔒 已驗證 SHA-256 總和檢查碼\n",
	UpgradeExtracting:             "📦 正在解壓縮 %s...\n",
	UpgradeBackupCreated:          "💾 已在 %s 建立備份\n",
	UpgradeInstalling:             "🔧 正在安裝新的執行檔...\n",
	UpgradeInitiated:              "✅ 已開始升級。執行檔即將被取代。\n",
	UpgradeCheckingCurrent:        "正在檢查目前版本",
	UpgradeCurrentDev:             "目前版本：%s（開發版本）",
	UpgradeCurrent:                "目前版本：%s",
	UpgradeFetchingLatest:         "正在從 GitHub 取得最新版本",
	UpgradeLatestAvailable:        "可用的最新版本：%s",
	UpgradeCheckingPlatform:       "正在檢查平台相容性",
	UpgradePlatformUnavailable:    "沒有平台專用的發行版本（%s）",
	UpgradePlatformFound:          "找到平台資產：%s",
	UpgradePlatformUnavailableFor: "⚠️  版本 %[2]s 沒有平台專用的發行版本（%[1]s）\n",
	UpgradeLatestStable:           "💡 最新的穩定版本是 %s\n",
	UpgradeReleaseNotes:           "🔗 版本資訊：https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeRunLatestInstall:       "💡 執行 'vulncheck upgrade latest' 以安裝最新的穩定版本",
	UpgradeAvailable:              "⬆️  有可用的更新！您可以從 %s 升級至 %s\n",
	UpgradeRunLatestUpdate:        "💡 執行 'vulncheck upgrade latest' 以更新至最新版本",
	UpgradeRunningLatest:          "✅ 您正在使用最新版本（%s）\n",
	UpgradeRunningNewer:           "🚧 您使用的版本（%s）比最新發行版本（%s）還新\n",

	// Table column headers and other terminal UI text.
	ColName:             "名稱",
	ColTitle:            "標題",
	ColDescription:      "描述",
	ColBackup:           "備份",
	ColWritten:          "寫入時間",
	ColFeed:             "資料來源",
	ColAffected:         "受影響",
	ColRefs:             "參考",
	ColUpdated:          "更新時間",
	ColAvailable:        "可用",
	ColSource:           "來源",
	ColLocation:         "位置",
	ColLastActivity:     "最後活動",
	ColPart:             "類別",
	ColVendor:           "廠商",
	ColProduct:          "產品",
	ColVersion:          "版本",
	ColUpdate:           "更新",
	ColEdition:          "版別",
	ColType:             "類型",
	ColNamespace:        "命名空間",
	ColQualifiers:       "限定詞",
	ColSubpath:          "子路徑",
	ColDetection:        "偵測",
	ColFixedVersion:     "修正版本",
	ColFixed:            "已修正",
	ColCVSSBase:         "CVSS 基本",
	ColCVSSTemporal:     "CVSS 時間",
	ColIndex:            "索引",
	ColLastSync:         "最後同步",
	ColSize:             "大小",
	CellYes:             "是",
	CellNo:              "否",
	DownloadError:       "下載時發生錯誤：%s\n",
	DownloadProgressOf:  "正在下載 %s：%d/%d 位元組\n",
	DownloadProgress:    "正在下載 %s：%d 位元組\n",
	PressAnyKey:         "按任意鍵結束",
	ProgressStartFailed: "無法啟動進度顯示：%v",
	Initializing:        "正在初始化...",
	BrowsingIndex:       "正在瀏覽索引：%s",
}
