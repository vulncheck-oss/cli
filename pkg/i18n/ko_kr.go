package i18n

import "github.com/MakeNowJust/heredoc/v2"

// Ko is the Korean copy. Empty fields fall back to En.
var Ko = Copy{
	AboutInfo: heredoc.Doc(`
					VulnCheck CLI는 VulnCheck API를 위한 명령줄 인터페이스입니다
					제품에 대한 자세한 정보는 https://vulncheck.com 에서 확인하세요
					API 문서는 https://docs.vulncheck.com 에서 확인하세요
	`),
	InteractiveOnly: "이 명령어는 대화형이므로 CI 환경에서 실행할 수 없습니다. 대신 %s을(를) 사용해 보세요",
	RootShort:       "VulnCheck CLI.",
	RootLong:        "VulnCheck API를 손쉽게 사용하세요.",

	CoreCommandsGroup: "핵심 명령어",
	FlagHelp:          "명령어 도움말 표시",
	FlagJSON:          "stdout에 JSON으로 출력하고 정보/진행 상황은 stderr로 보냄",
	FlagQuiet:         "정보성 출력 숨김 (오류와 페이로드는 계속 표시)",
	FlagNoColor:       "ANSI 색상 출력 비활성화 (NO_COLOR 환경 변수도 적용)",
	FlagNoInteractive: "TUI 프롬프트와 확인 비활성화. 헤드리스 / CI 환경에서 필요",

	VersionShort:  "현재 버전, 빌드 날짜, 변경 로그 URL 표시",
	CommandsShort: "에이전트 / 스킬 기능 탐색을 위해 명령어 트리를 JSON으로 출력",

	OfflineShort:          "오프라인 명령어",
	OfflineSyncShort:      "인덱스 동기화",
	OfflineSyncLong:       "오프라인 사용을 위해 인덱스 동기화",
	OfflineSyncFlagChoose: "캐시된 인덱스가 있어도 동기화할 인덱스를 선택하는 프롬프트 표시",
	OfflineSyncFlagAdd:    "동기화할 특정 인덱스 추가 (쉼표로 구분)",
	OfflineSyncFlagRemove: "동기화에서 특정 인덱스 제거",
	OfflineSyncFlagPurge:  "캐시된 모든 인덱스 삭제",
	OfflineSyncFlagForce:  "인덱스가 최신 상태여도 강제로 동기화",
	OfflinePurlShort:      "오프라인 PURL 조회",
	OfflinePurlLong:       "PURL 스킴으로 오프라인 패키지 데이터 검색",
	OfflineCpeShort:       "오프라인 CPE 조회",
	OfflineCpeLong:        "CPE 스킴으로 오프라인 패키지 데이터 검색",
	OfflineCpeFlagStats:   "통계만 출력",

	OfflineIpintelShort:      "IP 인텔리전스 오프라인 검색",
	OfflineIpintelLong:       "오프라인 IP 인텔리전스 데이터 검색",
	OfflineIpintelAliasShort: "%d일 기간의 IP 인텔리전스 오프라인 검색",
	OfflineIpintelAliasLong:  "%d일 기간의 오프라인 IP 인텔리전스 데이터 검색",
	IpintelFlagCountry:       "국가로 필터링",
	IpintelFlagASN:           "ASN으로 필터링",
	IpintelFlagCIDR:          "CIDR로 필터링",
	IpintelFlagCountryCode:   "국가 코드로 필터링",
	IpintelFlagHostname:      "호스트명으로 필터링",
	IpintelFlagID:            "ID로 필터링",

	AuthShort:       "VulnCheck 포털로 vulncheck 인증",
	AuthStatusShort: "인증 상태 확인",
	AuthStatusLong:  "현재 인증되어 있는지 확인하고, 인증된 경우 계정 정보 표시",
	AuthLoginShort:  "VulnCheck 포털로 인증",
	AuthLoginLong: heredoc.Docf(`
			VulnCheck 계정으로 인증합니다.

			기본 인증 방식은 웹 브라우저 기반 흐름입니다.

			또는 %[1]stoken%[1]s을 사용해 발급된 토큰을 직접 지정할 수 있습니다.

			또는 vulncheck는 %[1]sVULNCHECK_API_TOKEN%[1]s 환경 변수에 있는 인증 토큰을 사용합니다.
			이 방식은 자동화처럼 "헤드리스" 환경에서 vulncheck를 사용할 때 가장 적합합니다.
		`, "`"),
	AuthLoginExample: heredoc.Doc(`
			# 대화형 인증 시작
			$ vulncheck auth login

			# 토큰을 전달하여 vulncheck.com에 인증
			$ vulncheck auth login token vulncheck_******************
	`),
	AuthLoginErrorCI: "이 명령어는 대화형이므로 CI 환경에서 실행할 수 없습니다. 대신 VULNCHECK_API_TOKEN 환경 변수를 사용하세요",

	AuthLoginToken: "인증 토큰으로 VulnCheck 계정 연결",
	AuthLoginWeb:   "웹 브라우저로 VulnCheck 계정에 로그인",

	AuthLogoutShort:             "현재 인증 토큰을 무효화하고 제거",
	AuthLogoutTokenRemoved:      "토큰이 무효화되고 제거되었습니다",
	AuthLogoutErrorFailed:       "토큰을 제거하지 못했습니다",
	AuthLogoutErrorInvalidToken: "토큰이 유효하지 않아 설정에서 제거합니다",

	FlagSaveResults:      "결과를 파일로 저장",
	FlagOutputJson:       "결과를 JSON으로 출력",
	FlagSpecifyFile:      "결과를 저장할 파일 지정",
	FlagSpecifySbomFile:  "SBOM 스캔 결과를 저장할 파일 지정",
	FlagSpecifySbomInput: "폴더에서 SBOM을 생성하는 대신 스캔할 기존 SBOM 파일 지정",
	FlagSpecifySbomOnly:  "스캔을 실행하지 않고 SBOM 파일만 생성",
	FlagIncludeCpes:      "CPE 포함 및 스캔",
	FlagListView:         "basic(기본값) 또는 full. full은 각 항목의 설명을 추가합니다. API에 view로 전달됩니다",
	FlagEnrich:           "로컬 및 온라인 소스(예: proxy.golang.org, Maven Central, NPM, PyPI)의 추가 메타데이터로 생성된 SBOM을 보강합니다. 쉼표로 구분된 범위를 지정하며, 지원 값은 all, golang, java, javascript, python입니다. 제외하려면 앞에 '-'를 붙입니다(예: all,-java). 기본적으로 꺼져 있으며, 활성화하면 실행 시간이 늘어나고 네트워크 접근이 필요합니다. --offline 또는 --sbom-input-file과 함께 사용할 수 없습니다.",
	SavingResultsStart:   "결과를 %s에 저장하는 중",
	SavingResultsEnd:     "결과가 %s에 저장되었습니다",

	TokenShort: "토큰 관리",

	ListTokensShort: "토큰 목록",
	ListTokensFull:  "토큰 %d개 나열",
	BrowseTokens:    "토큰 %d개 탐색 중. 종료하려면 ESC 또는 q, 토큰을 생성하려면 c",

	BrowseTokensShort: "대화형으로 토큰 탐색",

	CreateTokenShort:         "토큰 생성",
	CreateTokenSuccess:       "토큰 %s이(가) 생성되었습니다: %s",
	CreateTokenLabelRequired: "토큰 레이블이 없거나 유효하지 않습니다",

	RemoveTokenShort:      "토큰 제거",
	RemoveTokenSuccess:    "토큰 %s이(가) 제거되었습니다",
	RemoveTokenIDRequired: "토큰 ID가 없거나 유효하지 않습니다",

	IndicesShort: "인덱스 보기",

	ListIndicesShort:  "인덱스 목록",
	ListIndicesSearch: "인덱스 %d개 나열 (검색어: \"%s\")",
	ListIndicesFull:   "인덱스 %d개 나열",

	BrowseIndicesShort:  "인덱스 탐색",
	BrowseIndicesSearch: "인덱스 %d개 나열 (검색어: \"%s\")",
	BrowseIndicesFull:   "인덱스 %d개 나열",

	IndexShort:            "인덱스 탐색 또는 목록 조회",
	IndexListShort:        "지정한 인덱스의 문서 목록 조회",
	IndexBrowseShort:      "대화형으로 인덱스의 문서 탐색",
	IndexErrorRequired:    "인덱스 이름이 필요합니다",
	IndexFlagFullResponse: "전체 응답 출력",

	AdvisoryShort:       "CVE Record Format 5.2 형식의 어드바이저리 조회 (api /v4)",
	AdvisoryFeedsShort:  "필터링에 사용할 수 있는 어드바이저리 피드 목록 (GET /v4/advisory/list)",
	AdvisoryFeedsSearch: "어드바이저리 피드 %d개 나열 (검색어: \"%s\")",
	AdvisoryFeedsFull:   "어드바이저리 피드 %d개 나열",
	AdvisoryListShort:   "어드바이저리 레코드 목록 (GET /v4/advisory)",
	AdvisoryBrowseShort: "대화형으로 어드바이저리 레코드 탐색 (GET /v4/advisory)",
	AdvisoryFound:       "어드바이저리 레코드 %[2]d개 중 %[1]d개",

	NvdShort:            "NVD API 2.0 호환 엔드포인트 조회 (api /rest/json)",
	NvdCvesShort:        "CVE 검색 (GET /rest/json/cves/2.0)",
	NvdCveHistoryShort:  "CVE 변경 이력 검색 (GET /rest/json/cvehistory/2.0)",
	NvdCpesShort:        "CPE 사전 검색 (GET /rest/json/cpes/2.0)",
	NvdCpeMatchShort:    "CPE 일치 기준 검색 (GET /rest/json/cpematch/2.0)",
	NvdSourceShort:      "데이터 소스 목록 (GET /rest/json/source/2.0)",
	NvdFound:            "결과 %[2]d개 중 %[1]d개",
	NvdNextCursor:       "다음 페이지: --cursor %s",
	NvdFlagFullResponse: "totalResults와 nextCursor를 포함한 전체 NVD 응답 출력",

	PackageIntelVulnerabilityPackagesShort: "CVE의 영향을 받는 패키지 목록",
	PackageIntelVulnerabilityPackagesLong: heredoc.Doc(`
		배포판과 언어 생태계 전반에서 CVE의 영향을 받는 패키지를 나열합니다.

		패키지마다 한 행씩, CVE가 해당 패키지에 대해 명시한 status, fixed_version,
		affected_range, remediations를 표시합니다. 기본적으로 affected와
		under_investigation 행만 표시하며, --status all은 모든 상태를 표시합니다.

		GET /package-intel/v1/vulnerabilities/{id}/packages. 패키지 인텔리전스
		권한이 필요합니다.
	`),
	PackageIntelFound:                   "패키지 %d개",
	PackageIntelFoundAll:                "패키지 %d개 (%d페이지)",
	PackageIntelNextCursor:              "다음 페이지: --cursor %s",
	PackageIntelCoverage:                "커버리지: 생태계 %[2]d개 중 %[1]d개 지원",
	PackageIntelNotCovered:              "미지원: %s",
	PackageIntelFlagEcosystem:           "카탈로그 ID 또는 별칭으로 지정한 생태계만 표시 (반복 지정 또는 쉼표로 구분), 예: maven,pypi,debian",
	PackageIntelFlagStatus:              "표시할 상태 (쉼표로 구분): affected, fixed, not_affected, under_investigation 또는 all (기본값 affected,under_investigation)",
	PackageIntelFlagRelease:             "GET /package-intel/v1/ecosystems/{eco}에 나열된 배포판 릴리스, 예: 22.04, 9, leap-15.6 (배포판 전용, 언어 행과는 일치하지 않음)",
	PackageIntelFlagBinary:              "소스 패키지 대신 바이너리 패키지마다 한 행씩 표시 (배포판 전용, 언어 행은 변경 없음)",
	PackageIntelFlagLimit:               "페이지당 행 수, 1~1000 (API 기본값 100)",
	PackageIntelFlagCursor:              "next_cursor 값에서 이어서 조회",
	PackageIntelFlagAll:                 "next_cursor로 자동 페이지 넘김 후 하나로 합친 data 배열 출력",
	PackageIntelFlagFullResponse:        "_meta.coverage와 next_cursor를 포함한 전체 응답 엔벨로프 출력",
	PackageIntelHintRoleRequired:        "토큰에 패키지 인텔리전스 권한이 없습니다.",
	PackageIntelShort:                   "패키지 인텔리전스 조회 (api /package-intel/v1)",
	PackageIntelVulnerabilitiesShort:    "취약점별 패키지 인텔리전스 (api /package-intel/v1/vulnerabilities)",
	PackageIntelFlagEntitlements:        "설치에 사용하는 유료 채널(쉼표로 구분), 예: ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts. 해당 채널의 수정 사항이 fixed_version에 반영됩니다",
	PackageIntelWalkStopped:             "조기 중단: API가 커서를 반복했거나 빈 페이지를 보냈습니다. 나머지가 누락되었을 수 있습니다 (next_cursor %s)",
	PackageIntelEcosystemsShort:         "패키지 인텔리전스 카탈로그 (api /package-intel/v1/ecosystems)",
	PackageIntelEcosystemsListShort:     "패키지 인텔리전스가 지원하는 생태계 목록 표시",
	PackageIntelEcosystemsGetShort:      "ID 또는 별칭으로 생태계 하나 표시",
	PackageIntelEcosystemsPackagesShort: "한 생태계에 저장된 패키지를 페이지 단위로 조회",
	PackageIntelEcosystemsBackupShort:   "한 생태계의 데이터셋 다운로드",
	PackageIntelEcosystemsBackupLong: heredoc.Doc(`
		한 생태계의 데이터셋을 모든 파트까지 포함하여 --dir에 다운로드합니다.

		각 파트는 API가 제공하는 sha256과 대조하여 검사합니다. 일치하지 않는 파트가
		있으면 명령이 실패하며, 이미 있는 파일은 변경되지 않습니다. --urls를 지정하면
		다운로드하는 대신 서명된 다운로드 URL을 출력합니다.

		GET /package-intel/v1/ecosystems/{eco}/backup. 패키지 인텔리전스 권한이
		필요합니다.
	`),
	PackageIntelPackagesShort:    "패키지별 패키지 인텔리전스 (api /package-intel/v1/packages)",
	PackageIntelPackagesGetShort: "purl 또는 아티팩트 해시로 패키지 버전 하나 조회",
	PackageIntelPackagesGetLong: heredoc.Doc(`
		purl 또는 아티팩트의 체크섬으로 패키지 버전 하나를 조회합니다. pkg:로
		시작하는 인수는 purl이고, 그 외에는 해시입니다.

		결과가 비어 있다고 해서 항상 안전한 것은 아닙니다. API에 해당 버전의 레코드가
		없으면 API는 답이 결정되지 않았다고 알리고, 이 명령은 경고를 표시합니다.
		기본적으로 affected 및 under_investigation 취약점만 표시하며, --status all은
		모든 상태를 표시합니다.

		GET /package-intel/v1/packages. 패키지 인텔리전스 권한이 필요합니다.
	`),
	PackageIntelPackagesBatchShort: "purl 또는 아티팩트 해시로 여러 패키지 버전 조회",
	PackageIntelPackagesBatchLong: heredoc.Doc(`
		인수, --from-file 또는 stdin에서 한 줄에 하나씩 입력받아 여러 패키지
		버전을 한 번에 조회합니다. pkg:로 시작하는 입력은 purl이고, 그 외에는
		해시입니다. 입력은 요청당 purl 100개 또는 해시 1,000개씩 전송됩니다.

		출력은 일치한 레코드입니다. 일치하지 않은 입력의 수는 stderr로 출력되며,
		--full을 지정하면 _meta.unmatched가 유지됩니다. API가 읽을 수 없는 purl이나
		지원 생태계 밖의 purl이 하나라도 있으면 해당 요청 전체가 실패합니다.

		POST /package-intel/v1/packages/batch. 패키지 인텔리전스 권한이
		필요합니다.
	`),
	PackageIntelFilesShort:    "파일별 패키지 인텔리전스 (api /package-intel/v1/files)",
	PackageIntelFilesGetShort: "해시, 패키지 또는 CVE로 취약한 파일 조회",
	PackageIntelFilesGetLong: heredoc.Doc(`
		다음 세 가지 방법 중 하나로 취약한 파일을 조회합니다:

		  --hash   이 파일을 포함하는 패키지 버전
		  --purl   이 패키지 버전에 있는 모든 취약한 파일
		  --cve    이 CVE의 근거가 되는 모든 파일(한 페이지씩)

		--cve를 --hash 또는 --purl과 함께 사용하면 해당 CVE를 명시한 일치 항목만
		남습니다. --cursor, --limit 및 --all은 --cve만 사용할 때 적용됩니다.

		GET /package-intel/v1/files. 패키지 인텔리전스 권한이 필요합니다.
	`),
	PackageIntelFilesBatchShort:   "여러 파일 해시 조회 (요청당 1,000개)",
	PackageIntelStatusShort:       "패키지 인텔리전스와 각 데이터셋의 상태 표시",
	PackageIntelOpenAPIShort:      "패키지 인텔리전스 OpenAPI 문서 출력",
	PackageIntelEcosystemsFound:   "생태계 %d개",
	PackageIntelVersionsFound:     "패키지 버전 %d개",
	PackageIntelFilesFound:        "파일 %d개",
	PackageIntelFilesFoundAll:     "파일 %d개 (%d페이지)",
	PackageIntelMatch:             "일치: %s",
	PackageIntelUndetermined:      "미확정(안전하다고 볼 수 없음): %s",
	PackageIntelBatchSkipped:      "전송하지 않음: 어떤 생태계도 지원하지 않는 유형의 purl %d개 (불일치로 집계): %s",
	PackageIntelBatchUndetermined: "%s: 미확정(안전하다고 볼 수 없음): %s",
	PackageIntelBackupDownloaded:  "파일 %d개를 %s에 다운로드했습니다. sha256이 없는 파트는 검사하지 않았습니다",
	PackageIntelUndecided:         "결정되지 않음 (match: %s): 이 버전에 해당하는 레코드가 없으므로, 결과가 비어 있어도 안전하다는 뜻은 아닙니다",
	PackageIntelReputation:        "%[1]s은(는) %[3]s에 의해 %[2]s(으)로 표시되었습니다",
	PackageIntelBatchMatched:      "입력 %[2]d개 중 %[1]d개 일치",
	PackageIntelBatchUnmatched:    "입력 %d개가 일치하지 않습니다. --full을 지정하면 _meta.unmatched에 나열됩니다",
	PackageIntelStatusNotOK:       "패키지 인텔리전스 상태: %s: %s",
	PackageIntelBackupInfo:        "%s 백업: 파일 %d개, 생성 시각 %s",
	PackageIntelBackupFile:        "%s 다운로드 중",
	PackageIntelBackupNoSHA256:    "%s: API가 sha256을 제공하지 않아 검사하지 않았습니다",
	PackageIntelBackupComplete:    "파일 %d개를 %s에 다운로드하고 검사했습니다",
	PackageIntelFlagKind:          "이 종류만: language 또는 os",
	PackageIntelFlagName:          "이 이름의 패키지만",
	PackageIntelFlagNamespace:     "이 네임스페이스의 패키지만",
	PackageIntelFlagBrowseCVE:     "CVE의 영향을 받는 패키지만, 예: CVE-2021-44228",
	PackageIntelFlagArch:          "배포판 아키텍처, 예: amd64, x86_64 (배포판 전용)",
	PackageIntelFlagUpdatedSince:  "이 RFC 3339 시각 이후에 업데이트된 패키지만, 예: 2026-12-01T00:00:00Z",
	PackageIntelFlagAlgorithm:     "길이만으로 구분할 수 없을 때의 해시 알고리즘: md5, sha1, sha256, sha512 또는 blake2b-256",
	PackageIntelFlagPackageType:   "source 또는 binary (배포판 전용)",
	PackageIntelFlagFromFile:      "파일에서 입력을 한 줄에 하나씩 읽기 (# 주석과 빈 줄은 건너뜀)",
	PackageIntelFlagHash:          "파일의 SHA-1, Git blob SHA-1 또는 SHA-256",
	PackageIntelFlagPurl:          "패키지 버전의 purl",
	PackageIntelFlagFilesCVE:      "CVE ID, 예: CVE-2021-44228",
	PackageIntelFlagFileEcosystem: "이 생태계의 일치 항목만",
	PackageIntelFlagTier:          "근거 단계(쉼표로 구분): fix-commit, distro-patch, version-diff, whole-release 또는 all (기본값 fix-commit,distro-patch)",
	PackageIntelFlagDir:           "다운로드할 디렉터리",
	PackageIntelFlagURLs:          "다운로드하는 대신 서명된 다운로드 URL 출력",

	BackupShort: "대량 아카이브 가져오기 또는 다운로드",
	BackupLong: heredoc.Doc(`
		대량 아카이브를 가져오거나 다운로드합니다.

		  backup url|download <index>           v3, 인덱스 고유 레코드
		  backup advisory url|download <feed>   v4, CVE 5.2 레코드, CVE당 하나
	`),
	BackupListShort:     "백업을 사용할 수 있는 인덱스 목록",
	BackupListFull:      "백업 %d개 나열",
	BackupUrlShort:      "인덱스 백업의 임시 서명 URL 가져오기",
	BackupDownloadShort: "인덱스 백업 다운로드",

	BackupDownloadInfo:     "%s 백업 다운로드 중 (생성일: %s)",
	BackupDownloadProgress: "백업을 %s(으)로 다운로드하는 중",
	BackupDownloadComplete: "백업이 다운로드되었습니다",

	BackupAdvisoryShort:         "v4 어드바이저리 피드 백업 다운로드",
	BackupAdvisoryOverwrite:     "%s은(는) 이름에 타임스탬프가 없으므로 다시 다운로드하면 기존 파일을 덮어씁니다",
	BackupAdvisoryListShort:     "백업을 사용할 수 있는 어드바이저리 피드 목록 (GET /v4/backup)",
	BackupAdvisoryListFull:      "어드바이저리 피드 백업 %d개 나열",
	BackupAdvisoryUrlShort:      "어드바이저리 피드 백업의 임시 서명 URL 가져오기 (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadShort: "어드바이저리 피드 백업 다운로드 (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadInfo:  "%s 어드바이저리 피드 백업 다운로드 중",
	BackupAdvisoryErrorRequired: "피드 이름이 필요합니다",
	BackupAdvisoryUnavailable:   "현재 피드 '%s'에 사용할 수 있는 백업이 없습니다",

	CpeShort:               "지정한 cpe와 관련된 CVE 조회",
	CpeExample:             "vulncheck cpe \"%s\"",
	CpeNoCves:              "cpe %s에 대한 CVE가 없습니다",
	CpeCvesFound:           "cpe %[2]s에 대해 CVE %[1]d개가 발견되었습니다",
	CpeErrorSchemeRequired: "cpe 스킴이 필요합니다",

	PurlShort:               "지정한 PURL과 관련된 CVE 또는 취약점 조회",
	PurlExample:             "vulncheck purl \"%s\"",
	PurlErrorSchemeRequired: "purl 스킴이 필요합니다",

	PurlNoVulns:    "purl %s에 대한 취약점이 없습니다",
	PurlVulnFound:  "purl %s에 대해 취약점 1개가 발견되었습니다",
	PurlVulnsFound: "purl %[2]s에 대해 취약점 %[1]d개가 발견되었습니다",
	PurlMalicious:  "purl %s이(가) 악성으로 표시되었습니다 (출처: %s)",

	RuleShort:                 "Initial Access Intelligence의 지정한 룰 조회",
	RuleErrorRequired:         "룰 이름이 필요합니다",
	RuleExample:               "vulncheck rule \"%s\" \nvulncheck rule \"%s\"",
	RuleErrorRuleNameRequired: "룰 이름이 필요합니다",

	TagShort:                "IP 인텔리전스 태그 목록",
	TagExample:              "vulncheck tag \"%s\"",
	TagErrorTagNameRequired: "태그 이름이 필요합니다",

	PdnsShort:                 "IP 인텔리전스 Protective DNS 레코드 목록",
	PdnsExample:               "vulncheck pdns \"%s\"",
	PdnsErrorListNameRequired: "목록 이름이 필요합니다",

	ScanShort:                   "디렉토리에서 취약점 스캔",
	ScanExample:                 "vulncheck scan /path/to/directory",
	ScanSbomStart:               "SBOM 생성 중",
	ScanSbomLoad:                "SBOM 파일 %s 로드 중",
	ScanSbomEnd:                 "SBOM 생성 완료",
	ScanSbomLoaded:              "SBOM 파일 로드 완료",
	ScanExtractPurlStart:        "PURL 추출 중",
	ScanExtractPurlEnd:          "PURL %d개 추출됨",
	ScanScanPurlStart:           "PURL 스캔 중",
	ScanScanPurlStartOffline:    "[OFFLINE] PURL 스캔 중",
	ScanScanPurlProgress:        "PURL 스캔 중 [%d/%d]",
	ScanScanPurlProgressOffline: "[OFFLINE] PURL 스캔 중 [%d/%d]",
	ScanScanPurlEnd:             "PURL 스캔: 패키지 %[2]d개에서 취약점 %[1]d개 발견",
	ScanScanPurlEndPartial:      "PURL 스캔: 패키지 %[3]d개 중 %[2]d개에서 취약점 %[1]d개 발견",
	ScanUnprocessed:             "구성 요소 %[2]d개 중 %[1]d개를 평가할 수 없어 위 집계에서 제외되었습니다:",
	ScanUnprocessedMore:         "  ...외 %d개 (전체 목록은 스캔 출력 파일 참조)",
	ScanMalicious:               "악성으로 표시된 구성 요소 (%d개):",
	ScanScanPurlEndOffline:      "[OFFLINE] PURL 스캔: 패키지 %[2]d개에서 취약점 %[1]d개 발견",

	ScanScanCpeStartOffline:    "[OFFLINE] CPE 스캔 중",
	ScanScanCpeProgressOffline: "[OFFLINE] CPE 스캔 중 [%d/%d]",
	ScanScanCpeEndOffline:      "[OFFLINE] CPE 스캔: %[2]d개에서 취약점 %[1]d개 발견",

	ScanExtractCpeStart: "CPE 추출 중",
	ScanExtractCpeEnd:   "CPE %d개 추출됨",

	ScanVulnMetaStart: "취약점 메타데이터 가져오는 중",
	ScanVulnMetaEnd:   "취약점 메타데이터 가져오기 완료",

	ScanVulnOfflineMetaStart: "[OFFLINE] 취약점 메타데이터 가져오는 중",
	ScanVulnOfflineMetaEnd:   "[OFFLINE] 취약점 메타데이터 가져오기 완료",

	ScanVulnOfflineMetaUnavailable: "vulncheck-nvd2 인덱스가 캐시되지 않아 CVSS 점수, KEV 상태, 설명을 사용할 수 없습니다. 다음을 실행하세요: vulncheck offline sync --add vulncheck-nvd2",

	ScanNoCvesFound:            "패키지 %d개에서 취약점이 발견되지 않았습니다",
	ScanBenchmark:              "스캔 완료 (소요 시간: %s)",
	ScanErrorDirectoryRequired: "오류: 디렉토리가 필요합니다",

	UpgradeShort: "vulncheck CLI를 최신 버전으로 업그레이드",
	UpgradeLong: heredoc.Doc(`
			GitHub 릴리스에서 플랫폼에 맞는 바이너리를 다운로드하고 설치하여
			vulncheck CLI를 최신 버전으로 업그레이드합니다.
		`),

	UpgradeLatestShort: "최신 버전으로 업그레이드",
	UpgradeLatestLong:  "CLI를 최신 버전으로 업그레이드합니다.",

	UpgradeStatusShort: "업그레이드 상태 확인",
	UpgradeStatusLong:  "CLI의 새 버전이 있는지 확인합니다.",

	ErrorUnauthorized: "오류: 권한이 없습니다. 다음 명령어로 인증해 보세요: vulncheck auth login",
	ErrorNoToken:      "토큰을 찾을 수 없습니다. `vulncheck auth login`을 실행하여 인증하거나 `VULNCHECK_API_TOKEN` 환경 변수를 설정하세요.",

	OfflineStatusShort: "오프라인 데이터베이스 상태 확인",
	OfflineStatusLong:  "오프라인 데이터베이스 상태 확인",

	HelpUsage:                    "사용법:",
	HelpAliases:                  "별칭:",
	HelpExamples:                 "예시:",
	HelpAvailableCommands:        "사용 가능한 명령어:",
	HelpAdditionalCommands:       "기타 명령어:",
	HelpFlags:                    "플래그:",
	HelpGlobalFlags:              "전역 플래그:",
	HelpAdditionalTopics:         "추가 도움말 항목:",
	HelpMoreInfo:                 "명령어에 대한 자세한 내용은 \"%s\"를 실행하세요.",
	HelpCommandShort:             "모든 명령어에 대한 도움말",
	HelpCommandLong:              "help는 애플리케이션의 모든 명령어에 대한 도움말을 제공합니다.\n자세한 내용은 %[1]s help [path to command]를 입력하세요.",
	CompletionShort:              "지정한 셸용 자동 완성 스크립트 생성",
	CompletionLong:               "지정한 셸용 %[1]s 자동 완성 스크립트를 생성합니다.\n생성된 스크립트 사용 방법은 각 하위 명령어의 도움말을 참고하세요.\n",
	CompletionShellShort:         "%s용 자동 완성 스크립트 생성",
	CompletionFlagNoDescriptions: "자동 완성 설명 비활성화",
	CompletionBashLong:           "bash 셸용 자동 완성 스크립트를 생성합니다.\n\n이 스크립트는 'bash-completion' 패키지가 필요합니다.\n아직 설치되어 있지 않다면 OS의 패키지 관리자로 설치할 수 있습니다.\n\n현재 셸 세션에 자동 완성을 불러오려면:\n\n\tsource <(%[1]s completion bash)\n\n새 세션마다 자동 완성을 불러오려면 다음을 한 번 실행하세요:\n\n#### Linux:\n\n\t%[1]s completion bash > /etc/bash_completion.d/%[1]s\n\n#### macOS:\n\n\t%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s\n\n이 설정을 적용하려면 새 셸을 시작해야 합니다.\n",
	CompletionZshLong:            "zsh 셸용 자동 완성 스크립트를 생성합니다.\n\n환경에서 셸 자동 완성이 아직 활성화되어 있지 않다면\n활성화해야 합니다. 다음을 한 번 실행하세요:\n\n\techo \"autoload -U compinit; compinit\" >> ~/.zshrc\n\n현재 셸 세션에 자동 완성을 불러오려면:\n\n\tsource <(%[1]s completion zsh)\n\n새 세션마다 자동 완성을 불러오려면 다음을 한 번 실행하세요:\n\n#### Linux:\n\n\t%[1]s completion zsh > \"${fpath[1]}/_%[1]s\"\n\n#### macOS:\n\n\t%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s\n\n이 설정을 적용하려면 새 셸을 시작해야 합니다.\n",
	CompletionFishLong:           "fish 셸용 자동 완성 스크립트를 생성합니다.\n\n현재 셸 세션에 자동 완성을 불러오려면:\n\n\t%[1]s completion fish | source\n\n새 세션마다 자동 완성을 불러오려면 다음을 한 번 실행하세요:\n\n\t%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish\n\n이 설정을 적용하려면 새 셸을 시작해야 합니다.\n",
	CompletionPowershellLong:     "PowerShell용 자동 완성 스크립트를 생성합니다.\n\n현재 셸 세션에 자동 완성을 불러오려면:\n\n\t%[1]s completion powershell | Out-String | Invoke-Expression\n\n새 세션마다 자동 완성을 불러오려면 위 명령어의 출력을\nPowerShell 프로필에 추가하세요.\n",

	// Advisory query flags and validation.
	AdvisoryFlagFeed:            "어드바이저리 피드 이름으로 필터링 ('vulncheck advisory feeds' 참조)",
	AdvisoryFlagCve:             "CVE ID로 필터링 (예: CVE-2019-12255)",
	AdvisoryFlagVendor:          "공급업체 이름으로 필터링",
	AdvisoryFlagProduct:         "제품 이름으로 필터링",
	AdvisoryFlagPlatform:        "OS 또는 플랫폼으로 필터링",
	AdvisoryFlagVersion:         "제품 버전으로 필터링 (semver 인식)",
	AdvisoryFlagCpe:             "CPE로 필터링",
	AdvisoryFlagPurl:            "패키지 URL로 필터링",
	AdvisoryFlagPackageName:     "패키지 이름으로 필터링",
	AdvisoryFlagReferenceURL:    "참조 URL로 필터링",
	AdvisoryFlagReferenceTag:    "참조 태그로 필터링",
	AdvisoryFlagDescriptionLang: "설명 언어로 필터링",
	AdvisoryFlagUpdatedAfter:    "RFC3339 날짜 또는 날짜 수식 이후에 업데이트됨 (예: now-30d)",
	AdvisoryFlagUpdatedBefore:   "RFC3339 날짜 또는 날짜 수식 이전에 업데이트됨",
	AdvisoryFlagLimit:           "페이지당 레코드 수 (최대 %d, 기본값 %d). --all 사용 시 무시됨",
	AdvisoryFlagPage:            "페이지 번호. 페이지 x 개수는 10000을 넘을 수 없음",
	AdvisoryFlagCursor:          "--full이 출력한 next_cursor 값부터 계속. --all 없이 결과 창을 넘어갈 수 있는 유일한 방법",
	AdvisoryFlagStartCursor:     "커서 페이지 매김을 시작하여 --full이 이어서 사용할 next_cursor를 보고하도록 함",
	AdvisoryFlagAll:             "최대 페이지 크기(%d)로 커서를 통해 자동으로 페이지를 넘기며 일치하는 모든 레코드 출력. --page와 함께 사용할 수 없음",
	AdvisoryFlagFull:            "_meta를 포함한 전체 응답 봉투 출력",
	AdvisoryAllWithPage:         "--all은 --page와 함께 사용할 수 없습니다. --all은 커서로 모든 페이지를 처리합니다",
	AdvisoryAllWithCursor:       "--all은 --cursor 또는 --start-cursor와 함께 사용할 수 없습니다. --all이 직접 커서 페이지 매김을 수행합니다",
	AdvisoryAllWithLimit:        "--all은 --limit %d와 함께 사용할 수 없습니다. 항상 최대 페이지 크기 %d로 처리합니다",
	FeedNotFound:                "어드바이저리 피드 '%s'이(가) 존재하지 않습니다",
	FeedNotFoundSuggest:         "어드바이저리 피드 '%s'이(가) 존재하지 않습니다. 다음을 의미했나요: %s",
	FeedNotFoundPrompt:          "어드바이저리 피드 '%s'이(가) 존재하지 않습니다. 다음 중 하나를 의미했나요?",
	IndexNotFound:               "인덱스 '%s'이(가) 존재하지 않습니다",
	IndexNotFoundSuggest:        "인덱스 '%s'이(가) 존재하지 않습니다. 다음을 의미했나요: %s",
	IndexNotFoundPrompt:         "인덱스 '%s'이(가) 존재하지 않습니다. 다음 중 하나를 의미했나요?",
	IndexNameRequired:           "인덱스 이름이 필요합니다",
	IndexInvalidFlagValue:       "--%s 값이 잘못되었습니다: %v",
	IndexFlagAll:                "next_cursor로 자동으로 페이지를 넘기며 하나로 합친 data 배열 출력",

	// Labels for key/value output (r.Stat).
	StatPagesWalked:     "처리한 페이지",
	StatPageSize:        "페이지 크기",
	StatPage:            "페이지",
	StatPageOf:          "%d / %d",
	StatLimit:           "개수",
	StatNextCursor:      "다음 커서",
	StatResultsFound:    "찾은 결과",
	StatResultsFiltered: "찾은 결과/필터링 후",
	StatSearchDuration:  "검색 시간",
	StatSeconds:         "%.2f초",
	StatVulnsFound:      "찾은 취약점",
	StatTokenSource:     "토큰 출처",
	StatFeed:            "피드",
	StatCorpus:          "코퍼스",
	StatFormat:          "형식",
	StatExpires:         "만료",
	StatFilename:        "파일 이름",
	StatDateAdded:       "추가된 날짜",

	// Batch lookups and lookup flags.
	BatchRequiresJSON: "%s 일괄 조회에는 --json 출력이 필요합니다",
	FlagFromFileCPE:   "파일에서 CPE를 한 줄에 하나씩 읽기 (# 주석과 빈 줄은 건너뜀)",
	FlagFromFilePURL:  "파일에서 PURL을 한 줄에 하나씩 읽기 (# 주석과 빈 줄은 건너뜀)",
	FlagFromFileList:  "파일에서 목록 이름을 한 줄에 하나씩 읽기",
	FlagFromFileTag:   "파일에서 태그 이름을 한 줄에 하나씩 읽기",
	RuleResults:       "결과",
	RuleFlagTable:     "표로 출력",

	// NVD flags.
	NvdFlagResultsPerPage:    "페이지당 결과 수 (엔드포인트의 최대값이 기본값이기도 함)",
	NvdFlagStartIndex:        "첫 번째 결과의 오프셋 (0부터 시작)",
	NvdFlagCursor:            "커서 페이지 매김: 첫 페이지에는 \"\"를 전달하고, 이후에는 각 응답의 nextCursor를 전달 (--full 참조)",
	NvdFlagLastModStart:      "이 시점 이후에 마지막으로 수정됨, ISO-8601. --last-mod-end-date 필요",
	NvdFlagLastModEnd:        "이 시점 이전에 마지막으로 수정됨, ISO-8601. --last-mod-start-date 필요",
	NvdFlagCveID:             "단일 CVE ID (예: CVE-2021-44228)",
	NvdFlagCveIDs:            "쉼표로 구분한 CVE ID",
	NvdFlagCpeName:           "완전한 CPE 2.3 이름. 구성이 이와 일치하는 CVE",
	NvdFlagIsVulnerable:      "--cpe-name이 취약한 것으로 표시된 CVE만",
	NvdFlagVirtualMatch:      "구성 기준과 대조할 CPE 2.3 이름 또는 접두사",
	NvdFlagVersionStart:      "버전 하한. --virtual-match-string과 --version-start-type 필요",
	NvdFlagVersionEnd:        "버전 상한. --virtual-match-string과 --version-end-type 필요",
	NvdFlagBoundType:         "including 또는 excluding",
	NvdFlagVulnStatuses:      "쉼표로 구분한 vulnStatus 값 (예: Analyzed,Modified)",
	NvdFlagCveTag:            "disputed, unsupported-when-assigned 또는 exclusively-hosted-service",
	NvdFlagNoRejected:        "거부된 CVE 제외",
	NvdFlagHasKev:            "CISA KEV 카탈로그에 있는 CVE만",
	NvdFlagVcVulnerableCPEs:  "각 레코드에 VulnCheck의 평면 vcVulnerableCPEs 목록 포함",
	NvdFlagPubStart:          "이 시점 이후에 게시됨, ISO-8601. --pub-end-date 필요",
	NvdFlagPubEnd:            "이 시점 이전에 게시됨, ISO-8601. --pub-start-date 필요",
	NvdFlagSourceIdentifier:  "이 출처의 CVE만 (예: cve@mitre.org)",
	NvdFlagHistoryCveID:      "이 CVE에 대한 변경만",
	NvdFlagEventName:         "이 유형의 변경만 (예: \"CVE Modified\")",
	NvdFlagChangeStart:       "이 시점 이후에 변경됨, ISO-8601. --change-end-date 필요",
	NvdFlagChangeEnd:         "이 시점 이전에 변경됨, ISO-8601. --change-start-date 필요",
	NvdFlagCpeNameID:         "NVD UUID로 지정하는 단일 사전 항목",
	NvdFlagCpeMatchString:    "CPE 2.3 이름 또는 접두사 (예: cpe:2.3:a:apache:log4j)",
	NvdFlagMatchCriteriaCpes: "이 일치 기준 UUID가 가리키는 CPE 이름",
	NvdFlagCpeMatchCveID:     "이 CVE의 구성에 있는 일치 기준",
	NvdFlagMatchCriteriaID:   "NVD UUID로 지정하는 단일 일치 기준",
	NvdFlagSourceOnly:        "이 식별자를 가진 출처만 (예: cve@mitre.org)",

	// Offline lookups and sync.
	OfflineIndexRequired:     "계속하려면 인덱스 %s이(가) 필요합니다",
	OfflineSearching:         "인덱스 %s 검색 중 (마지막 업데이트: %s)",
	OfflinePurlUnsupportedOS: "이 운영 체제에 대한 오프라인 PURL 조회는 아직 지원되지 않습니다. support@vulncheck.com으로 문의하세요",
	IpintelTimeframeRequired: "기간 인수가 필요합니다: 기간 (3d, 10d 또는 30d)",
	IpintelTimeframeInvalid:  "잘못된 기간입니다: %s. 다음 중 하나여야 합니다: %v",
	IpintelFilterRequired:    "필터 플래그가 하나 이상 필요합니다",
	IpintelNotCached:         "이 명령에는 인덱스 ipintel-%s이(가) 필요하지만 캐시되어 있지 않습니다",
	IpintelResultLine:        "%2d. IP: %-15s 국가: %-15s ASN: %-10s ID: %s",
	SyncUnexpectedArg:        "예상치 못한 인수 %q입니다. 해당 인덱스를 동기화하려면 --add %s를 사용하세요",
	SyncPurged:               "캐시된 모든 인덱스를 삭제했습니다.",
	SyncNothing:              "동기화할 인덱스가 없습니다. --add <name> (반복 가능), --remove <name> 또는 --purge를 지정하세요",
	SyncSelect:               "동기화할 인덱스 선택",
	SyncCompleted:            "동기화 완료 (소요 시간: %s)",
	SyncNotCached:            "인덱스 %s이(가) 필요하지만 아직 캐시되지 않았습니다. 먼저 `vulncheck offline sync --add %s`를 실행하세요",
	SyncPrompt:               "인덱스 %s이(가) 필요하지만 아직 캐시되지 않았습니다. 다운로드할까요?",
	PackagesExpectOneCVE:     "CVE ID가 하나여야 하지만 %d개를 받았습니다",

	// Authentication.
	LoginInvalidChoice:       "잘못된 선택입니다",
	LoginTokenPrompt:         "인증 토큰을 입력하세요",
	LoginTokenVerifyFailed:   "토큰 확인 실패: %v",
	LoginTokenInvalid:        "지정한 토큰이 유효하지 않습니다",
	LoginWebUnavailable:      "이 방법은 사용할 수 없습니다. vulncheck auth login token을 사용해 보세요",
	LoginWebLaunching:        "브라우저에서 console.vulncheck.com을 여는 중...",
	LoginWebAwaiting:         " 확인을 기다리는 중...",
	LoginWebDenied:           "요청이 거부되었습니다",
	LoginEnvSet:              "%s이(가) 설정되어 있어 CLI가 이미 이를 사용해 인증하므로 `auth login`은 효과가 없습니다",
	LoginEnvSetShadowedHint:  "설정 파일에 다른 토큰이 이미 저장되어 있습니다. 이를 사용하려면 %s. 아니면 환경 토큰을 그대로 계속 사용하세요.",
	LoginEnvSetHint:          "원하는 토큰이 맞다면 할 일이 없습니다. 대신 다른 자격 증명을 설정 파일에 저장하려면 먼저 %s.",
	LoginSelectMethod:        "인증 방법 선택",
	LoginMethodWeb:           "웹 브라우저로 로그인 (Safari에서는 작동하지 않음)",
	LoginMethodToken:         "인증 토큰 붙여넣기",
	LoginSelectFailed:        "인증 방법을 선택하지 못했습니다: %v",
	LoginExistingToken:       "현재 저장된 토큰이 있습니다. 먼저 무효화할까요?",
	Yes:                      "예",
	No:                       "아니요",
	LoginRemoveFailed:        "설정에서 토큰을 제거하지 못했습니다",
	LoginTokenRemovedInvalid: "토큰이 유효하지 않아 설정에서 제거합니다",
	LoginTokenInvalidated:    "토큰이 무효화되었습니다",
	LoginVerifying:           " 토큰 확인 중...",
	LoginVerifiedEnv:         "%s (%s)(으)로 확인되었습니다. %s의 토큰을 사용했으며 설정 파일은 수정하지 않았습니다",
	LoginSaveFailed:          "토큰을 저장하지 못했습니다: %v",
	LoginAuthenticated:       "%s (%s)(으)로 인증되었습니다",
	LogoutEnvSet:             "%s이(가) 설정되어 있습니다. `auth logout`은 환경 변수를 해제할 수 없습니다",
	LogoutEnvSetShadowedHint: "설정 파일에 저장된 토큰을 취소하고 제거하려면 %s. 그런 다음 `vulncheck auth logout`을 다시 실행하세요.",
	LogoutEnvSetHint:         "사용을 중지하려면 %s. 더 이상 작동하지 않게 하려면 `vulncheck token remove <id>`로 취소하세요.",
	AuthStatusEnvVar:         "%s 환경 변수",
	AuthStatusConfigFile:     "설정 파일",
	AuthStatusTokenRejected:  "서버에서 토큰을 거부했습니다",
	AuthStatusOverriding:     "%s이(가) 설정 파일에 저장된 다른 토큰보다 우선합니다.",
	UnsetHintOne:             "환경에서 %s을(를) 제거하세요",
	UnsetHintMany:            "환경에서 %s 및 %s을(를) 제거하세요",
	AuthHintShadowed:         "사용 중인 토큰은 %s에서 왔으며, 설정 파일에 저장된 다른 토큰보다 우선합니다. 저장된 토큰을 사용하려면 %s.",
	AuthHintEnvNotConfig:     "사용 중인 토큰은 설정 파일이 아니라 %s에서 왔습니다.",
	AuthHintEnv:              "사용 중인 토큰은 %s에서 왔습니다.",
	HintLabel:                "힌트: %s\n",
	AuthHelpGitHubActions:    "vulncheck: GitHub Actions 워크플로에서 VulnCheck CLI를 사용하려면 VULNCHECK_API_TOKEN 환경 변수를 설정하세요. 예:\n  env:\n    VULNCHECK_API_TOKEN: ${{ secrets.VULNCHECK_API_TOKEN }}\n시크릿 이름은 직접 만든 것으로 바꾸세요. vulncheck-oss/action은 VC_TOKEN을 사용하며, 이 이름도 계속 허용됩니다.\n존재하지 않는 시크릿은 빈 문자열로 확장되며, 여기서는 토큰이 전혀 없는 것으로 처리됩니다.\n",
	AuthHelpCI:               "vulncheck: 자동화 환경에서 VulnCheck CLI를 사용하려면 VULNCHECK_API_TOKEN 환경 변수를 설정하세요.\n",
	AuthHelpDefault:          "VulnCheck CLI를 시작하려면 다음을 실행하세요: vulncheck auth login\n또는 VulnCheck 포털(https://console.vulncheck.com/token)에서 발급받은 VulnCheck 토큰으로 VULNCHECK_API_TOKEN 환경 변수를 설정하세요.\n",

	// Error messages the classifier gives API and network failures.
	ErrCancelled:         "취소됨",
	ErrUnauthorizedToken: "인증되지 않음: 토큰이 없거나 유효하지 않습니다",
	ErrPaymentRequired:   "결제 필요: 이 엔드포인트는 구독에 포함되어 있지 않습니다",
	ErrForbidden:         "금지됨: 토큰에 이 리소스에 대한 권한이 없습니다",
	ErrNotFound:          "찾을 수 없음",
	ErrRateLimited:       "요청 한도를 초과했습니다. 나중에 다시 시도하세요",
	ErrNetwork:           "네트워크 오류: %s",
	ErrRequestFailed:     "요청 실패: %s",
	ErrDNS:               "DNS 조회 실패: %s",

	// Scan.
	ScanEnrichWithInput: "--sbom-input-file로 미리 만든 SBOM을 읽을 때는 --enrich가 효과가 없습니다",
	ScanEnrichOffline:   "--enrich는 네트워크 연결이 필요하므로 --offline과 함께 사용할 수 없습니다",
	ScanLoadingSbom:     "%s에서 SBOM을 불러오는 중",
	ScanLoadedSbom:      "%s에서 SBOM을 불러왔습니다",
	ScanCpeOnlineSoon:   "온라인 모드의 CPE 추출/스캔은 곧 지원될 예정입니다",
	ScanSavingSbom:      "SBOM을 %s에 저장하는 중",
	ScanSbomSaved:       "SBOM을 %s에 저장했습니다",
	ScanSavingResults:   "결과를 %s에 저장하는 중",
	ScanResultsSaved:    "결과를 %s에 저장했습니다",
	ScanSbomOnlyDone:    "SBOM 생성이 완료되었습니다",
	ScanFlagOffline:     "오프라인 모드로 CVE 찾기 - 캐시된 인덱스 필요",
	ScanFlagOfflineMeta: "오프라인 모드와 함께 사용하여 CVE 메타데이터 채우기 - 캐시된 vulncheck-nvd2 인덱스 필요",
	ScanFlagWarnOnIndex: "인덱스가 로컬에 없으면 종료하지 않고 경고 표시",
	ScanFlagDisableUI:   "대화형 UI 요소(진행률 표시줄, 스피너) 비활성화",

	// Tokens.
	TokenFlagAllowStdout:    "새로 만든 토큰을 stdout JSON에 포함. 기본값은 꺼짐: 토큰은 stderr에 별도의 줄로 기록되므로 `> file.json`으로 캡처해도 비밀 값이 포함되지 않습니다.",
	TokenFlagLimit:          "페이지 크기. 0이면 서버 기본값 사용",
	TokenFlagPage:           "1부터 시작하는 페이지 번호. 0이면 첫 페이지부터 시작",
	TokenFlagAll:            "모든 페이지를 자동으로 넘기며 하나로 합친 목록 출력",
	TokenBrowseNeedsTTY:     "token browse에는 대화형 터미널이 필요합니다. 대신 `vulncheck token list --json`을 사용하세요",
	TokenNotFound:           "선택한 토큰을 찾을 수 없습니다",
	TokenLabelPrompt:        "새 토큰의 레이블을 입력하세요",
	TokenCreated:            "토큰이 생성되었습니다",
	TokenCopyNow:            "새 토큰 (지금 복사하세요. 다시 표시되지 않습니다):",
	PressEnter:              "계속하려면 Enter 키를 누르세요...",
	TokenDetails:            "토큰 세부 정보",
	LabelSource:             "출처:",
	LabelLocation:           "위치:",
	LabelLastActivity:       "마지막 활동:",
	TokenChooseAction:       "작업 선택",
	TokenActionBack:         "토큰 목록으로 돌아가기",
	TokenActionDelete:       "토큰 삭제",
	TokenActionQuit:         "종료",
	TokenInvalidAction:      "잘못된 작업입니다",
	TokenDeleteConfirm:      "토큰 %s을(를) 삭제하시겠습니까?",
	TokenDeleteIrreversible: "이 작업은 되돌릴 수 없습니다.",

	// Upgrade.
	UpgradeFlagForce:              "이미 최신 버전이어도 강제로 업그레이드",
	UpgradeFlagVersion:            "특정 버전으로 업그레이드 (예: 1.0.0)",
	UpgradeFetchLatestFailed:      "최신 릴리스를 가져오지 못했습니다: %v",
	UpgradeFetchVersionFailed:     "버전 %s의 릴리스를 가져오지 못했습니다: %v",
	UpgradeInvalidCurrent:         "현재 버전이 잘못되었습니다: %v",
	UpgradeInvalidLatest:          "최신 버전이 잘못되었습니다: %v",
	UpgradePlatformAssetFailed:    "플랫폼 자산을 확인하지 못했습니다: %v",
	UpgradeAssetNotFound:          "릴리스 %[2]s에서 자산 %[1]s을(를) 찾을 수 없습니다",
	UpgradeInstallFailed:          "다운로드 및 설치 실패: %v",
	UpgradeFromDev:                "🔄 개발 빌드에서 %s(으)로 업그레이드하는 중...\n",
	UpgradeFromTo:                 "🔄 %s에서 %s(으)로 업그레이드하는 중...\n",
	UpgradeForceFromDev:           "🔄 개발 빌드에서 %s(으)로 강제 업그레이드하는 중...\n",
	UpgradeForceFromTo:            "🔄 %s에서 %s(으)로 강제 업그레이드하는 중...\n",
	UpgradeAlreadyLatest:          "✅ 이미 최신 버전입니다 (%s)\n",
	UpgradeSuccess:                "✅ 버전 %s(으)로 업그레이드했습니다!\n",
	UpgradeChangelog:              "🔗 변경 로그: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeDownloading:            "📥 %s 다운로드 중...\n",
	UpgradeChecksumVerified:       "🔒 SHA-256 체크섬을 확인했습니다\n",
	UpgradeExtracting:             "📦 %s 압축 해제 중...\n",
	UpgradeBackupCreated:          "💾 %s에 백업을 만들었습니다\n",
	UpgradeInstalling:             "🔧 새 바이너리 설치 중...\n",
	UpgradeInitiated:              "✅ 업그레이드를 시작했습니다. 곧 바이너리가 교체됩니다.\n",
	UpgradeCheckingCurrent:        "현재 버전 확인 중",
	UpgradeCurrentDev:             "현재 버전: %s (개발 빌드)",
	UpgradeCurrent:                "현재 버전: %s",
	UpgradeFetchingLatest:         "GitHub에서 최신 릴리스를 가져오는 중",
	UpgradeLatestAvailable:        "사용 가능한 최신 버전: %s",
	UpgradeCheckingPlatform:       "플랫폼 호환성 확인 중",
	UpgradePlatformUnavailable:    "플랫폼별 릴리스(%s)를 사용할 수 없습니다",
	UpgradePlatformFound:          "플랫폼 자산을 찾았습니다: %s",
	UpgradePlatformUnavailableFor: "⚠️  버전 %[2]s에는 플랫폼별 릴리스(%[1]s)가 없습니다\n",
	UpgradeLatestStable:           "💡 최신 안정 릴리스는 %s입니다\n",
	UpgradeReleaseNotes:           "🔗 릴리스 노트: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeRunLatestInstall:       "💡 최신 안정 버전을 설치하려면 'vulncheck upgrade latest'를 실행하세요",
	UpgradeAvailable:              "⬆️  업데이트가 있습니다! %s에서 %s(으)로 업그레이드할 수 있습니다\n",
	UpgradeRunLatestUpdate:        "💡 최신 버전으로 업데이트하려면 'vulncheck upgrade latest'를 실행하세요",
	UpgradeRunningLatest:          "✅ 최신 버전을 사용 중입니다 (%s)\n",
	UpgradeRunningNewer:           "🚧 최신 릴리스(%[2]s)보다 새로운 버전(%[1]s)을 사용 중입니다\n",

	// Table column headers and other terminal UI text.
	ColName:             "이름",
	ColTitle:            "제목",
	ColDescription:      "설명",
	ColBackup:           "백업",
	ColWritten:          "작성일",
	ColFeed:             "피드",
	ColAffected:         "영향",
	ColRefs:             "참조",
	ColUpdated:          "업데이트",
	ColAvailable:        "사용 가능",
	ColSource:           "출처",
	ColLocation:         "위치",
	ColLastActivity:     "마지막 활동",
	ColPart:             "구분",
	ColVendor:           "공급업체",
	ColProduct:          "제품",
	ColVersion:          "버전",
	ColUpdate:           "업데이트",
	ColEdition:          "에디션",
	ColType:             "유형",
	ColNamespace:        "네임스페이스",
	ColQualifiers:       "한정자",
	ColSubpath:          "하위 경로",
	ColDetection:        "탐지",
	ColFixedVersion:     "수정된 버전",
	ColFixed:            "수정됨",
	ColCVSSBase:         "CVSS 기본",
	ColCVSSTemporal:     "CVSS 시간",
	ColIndex:            "인덱스",
	ColLastSync:         "마지막 동기화",
	ColSize:             "크기",
	CellYes:             "예",
	CellNo:              "아니요",
	DownloadError:       "다운로드 오류: %s\n",
	DownloadProgressOf:  "%s 다운로드 중: %d/%d바이트\n",
	DownloadProgress:    "%s 다운로드 중: %d바이트\n",
	PressAnyKey:         "종료하려면 아무 키나 누르세요",
	ProgressStartFailed: "진행률 표시를 시작하지 못했습니다: %v",
	Initializing:        "초기화 중...",
	BrowsingIndex:       "인덱스 탐색 중: %s",
}
