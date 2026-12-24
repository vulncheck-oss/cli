package i18n

import "github.com/MakeNowJust/heredoc/v2"

// Ja is the Japanese copy. Empty fields fall back to En.
var Ja = Copy{
	AboutInfo: heredoc.Doc(`
					VulnCheck CLI は VulnCheck API 用のコマンドライン インターフェイスです
					製品の詳細については https://vulncheck.com をご覧ください
					API ドキュメントについては https://docs.vulncheck.com をご覧ください
	`),
	InteractiveOnly: "このコマンドは対話型のため CI 環境では実行できません。代わりに %s をお試しください",
	RootShort:       "VulnCheck CLI。",
	RootLong:        "VulnCheck API をシームレスに利用できます。",

	CoreCommandsGroup: "主要コマンド",
	FlagHelp:          "コマンドのヘルプを表示する",
	FlagJSON:          "出力を JSON として stdout に出力する。情報と進捗は stderr にルーティングされます",
	FlagQuiet:         "情報出力を抑制する（エラーとペイロードは引き続き表示されます）",
	FlagNoColor:       "ANSI カラー出力を無効にする（環境変数 NO_COLOR にも従います）",
	FlagNoInteractive: "TUI のプロンプトと確認を無効にする。ヘッドレス / CI での使用に必要です",

	VersionShort:  "現在のバージョン、ビルド日、変更履歴の URL を表示する",
	CommandsShort: "エージェント / スキルの機能検出用にコマンドツリーを JSON として出力する",

	OfflineShort:          "オフライン コマンド",
	OfflineSyncShort:      "インデックスを同期する",
	OfflineSyncLong:       "オフラインで使用するためにインデックスを同期する",
	OfflineSyncFlagChoose: "キャッシュ済みのインデックスがあっても、同期するインデックスを選択するプロンプトを表示する",
	OfflineSyncFlagAdd:    "同期する特定のインデックスをカンマ区切りで追加する",
	OfflineSyncFlagRemove: "特定のインデックスを同期対象から削除する",
	OfflineSyncFlagPurge:  "キャッシュされたすべてのインデックスを削除する",
	OfflineSyncFlagForce:  "インデックスが最新かどうかに関係なく強制的に同期する",
	OfflinePurlShort:      "オフライン PURL 検索",
	OfflinePurlLong:       "PURL スキームでオフラインのパッケージ データを検索する",
	OfflineCpeShort:       "オフライン CPE 検索",
	OfflineCpeLong:        "CPE スキームでオフラインのパッケージ データを検索する",
	OfflineCpeFlagStats:   "統計のみを出力する",

	OfflineIpintelShort:      "IP Intel オフライン検索",
	OfflineIpintelLong:       "オフラインの IP Intel データを検索する",
	OfflineIpintelAliasShort: "%d 日間の IP Intel オフライン検索",
	OfflineIpintelAliasLong:  "%d 日間のオフライン IP Intel データを検索する",
	IpintelFlagCountry:       "国で絞り込む",
	IpintelFlagASN:           "ASN で絞り込む",
	IpintelFlagCIDR:          "CIDR で絞り込む",
	IpintelFlagCountryCode:   "国コードで絞り込む",
	IpintelFlagHostname:      "ホスト名で絞り込む",
	IpintelFlagID:            "ID で絞り込む",

	AuthShort:       "VulnCheck ポータルで vulncheck を認証する",
	AuthStatusShort: "認証ステータスを確認する",
	AuthStatusLong:  "現在認証されているかを確認し、認証されている場合はアカウント情報を表示する",
	AuthLoginShort:  "VulnCheck ポータルで認証する",
	AuthLoginLong: heredoc.Docf(`
			VulnCheck アカウントで認証します。

			デフォルトの認証モードは、Web ブラウザーを使用するフローです。

			または、%[1]stoken%[1]s を使用して、発行済みのトークンを直接指定することもできます。

			または、vulncheck は環境変数 %[1]sVULNCHECK_API_TOKEN%[1]s にある認証トークンを使用します。
			この方法は、自動化など vulncheck を「ヘッドレス」で使用する場合に最適です。
		`, "`"),
	AuthLoginExample: heredoc.Doc(`
			# 対話型の認証を開始する
			$ vulncheck auth login

			# トークンを渡して vulncheck.com で認証する
			$ vulncheck auth login token vulncheck_******************
	`),
	AuthLoginErrorCI: "このコマンドは対話型のため CI 環境では実行できません。代わりに環境変数 VULNCHECK_API_TOKEN を使用してください",

	AuthLoginToken: "認証トークンを使用して VulnCheck アカウントを接続する",
	AuthLoginWeb:   "Web ブラウザーを使用して VulnCheck アカウントでログインする",

	AuthLogoutShort:             "現在の認証トークンを無効化して削除する",
	AuthLogoutTokenRemoved:      "トークンを無効化して削除しました",
	AuthLogoutErrorFailed:       "トークンの削除に失敗しました",
	AuthLogoutErrorInvalidToken: "トークンが無効だったため、設定から削除します",

	FlagSaveResults:      "結果をファイルに保存する",
	FlagOutputJson:       "結果を JSON で出力する",
	FlagSpecifyFile:      "結果の保存先ファイルを指定する",
	FlagSpecifySbomFile:  "SBOM スキャンの保存先ファイルを指定する",
	FlagSpecifySbomInput: "フォルダーから SBOM を作成する代わりに、スキャンする既存の SBOM ファイルを指定する",
	FlagSpecifySbomOnly:  "スキャンを実行せず、SBOM ファイルのみを作成する",
	FlagIncludeCpes:      "CPE を含めてスキャンする",
	FlagListView:         "basic（デフォルト）または full。full では各エントリの説明が追加されます。API には view として渡されます",
	FlagEnrich:           "ローカルおよびオンラインのソース（例: proxy.golang.org、Maven Central、NPM、PyPI）から取得した追加のメタデータで、生成した SBOM をエンリッチする。スコープはカンマ区切りで指定し、サポートされている値は all、golang、java、javascript、python です。除外するには先頭に '-' を付けます（例: all,-java）。デフォルトでは無効です。有効にすると実行時間が増え、ネットワーク アクセスが必要になります。--offline または --sbom-input-file と組み合わせることはできません。",
	SavingResultsStart:   "結果を %s に保存しています",
	SavingResultsEnd:     "結果を %s に保存しました",

	TokenShort: "トークンを管理する",

	ListTokensShort: "トークンを一覧表示する",
	ListTokensFull:  "%d 件のトークンを表示しています",
	BrowseTokens:    "%d 件のトークンを参照しています。ESC または q で終了、c でトークンを作成",

	BrowseTokensShort: "トークンを対話形式で参照する",

	CreateTokenShort:         "トークンを作成する",
	CreateTokenSuccess:       "トークン %s を作成しました: %s",
	CreateTokenLabelRequired: "トークンのラベルがないか、無効です",

	RemoveTokenShort:      "トークンを削除する",
	RemoveTokenSuccess:    "トークン %s を削除しました",
	RemoveTokenIDRequired: "トークン ID がないか、無効です",

	IndicesShort: "インデックスを表示する",

	ListIndicesShort:  "インデックスを一覧表示する",
	ListIndicesSearch: "\"%[2]s\" で検索した %[1]d 件のインデックスを表示しています",
	ListIndicesFull:   "%d 件のインデックスを表示しています",

	BrowseIndicesShort:  "インデックスを参照する",
	BrowseIndicesSearch: "\"%[2]s\" で検索した %[1]d 件のインデックスを表示しています",
	BrowseIndicesFull:   "%d 件のインデックスを表示しています",

	IndexShort:            "インデックスを参照または一覧表示する",
	IndexListShort:        "指定したインデックスのドキュメントを一覧表示する",
	IndexBrowseShort:      "インデックスのドキュメントを対話形式で参照する",
	IndexErrorRequired:    "インデックス名は必須です",
	IndexFlagFullResponse: "完全なレスポンスを出力する",

	AdvisoryShort:       "CVE Record Format 5.2 形式のアドバイザリを照会する（api /v4）",
	AdvisoryFeedsShort:  "絞り込みに使用できるアドバイザリ フィードを一覧表示する（GET /v4/advisory/list）",
	AdvisoryFeedsSearch: "\"%[2]s\" で検索した %[1]d 件のアドバイザリ フィードを表示しています",
	AdvisoryFeedsFull:   "%d 件のアドバイザリ フィードを表示しています",
	AdvisoryListShort:   "アドバイザリ レコードを一覧表示する（GET /v4/advisory）",
	AdvisoryBrowseShort: "アドバイザリ レコードを対話形式で参照する（GET /v4/advisory）",
	AdvisoryFound:       "アドバイザリ レコード %[2]d 件中 %[1]d 件",

	NvdShort:            "NVD API 2.0 互換のエンドポイントを照会する（api /rest/json）",
	NvdCvesShort:        "CVE を検索する（GET /rest/json/cves/2.0）",
	NvdCveHistoryShort:  "CVE の変更履歴を検索する（GET /rest/json/cvehistory/2.0）",
	NvdCpesShort:        "CPE 辞書を検索する（GET /rest/json/cpes/2.0）",
	NvdCpeMatchShort:    "CPE 一致条件を検索する（GET /rest/json/cpematch/2.0）",
	NvdSourceShort:      "データ ソースを一覧表示する（GET /rest/json/source/2.0）",
	NvdFound:            "結果 %[2]d 件中 %[1]d 件",
	NvdNextCursor:       "次のページ: --cursor %s",
	NvdFlagFullResponse: "totalResults と nextCursor を含む NVD の完全なレスポンスを出力する",

	PackageIntelVulnerabilityPackagesShort: "CVE の影響を受けるパッケージを一覧表示する",
	PackageIntelVulnerabilityPackagesLong: heredoc.Doc(`
		ディストリビューションと言語エコシステムをまたいで、CVE の影響を受けるパッケージを一覧表示します。

		パッケージごとに 1 行で、その CVE に関する記載内容（status、fixed_version、
		affected_range、remediations）を表示します。デフォルトでは affected と
		under_investigation の行のみを表示します。--status all ですべてのステータスを表示します。

		GET /package-intel/v1/vulnerabilities/{id}/packages。パッケージインテリジェンスの
		利用権限が必要です。
	`),
	PackageIntelFound:                   "%d 個のパッケージ",
	PackageIntelFoundAll:                "%d 個のパッケージ（%d ページ）",
	PackageIntelNextCursor:              "次のページ: --cursor %s",
	PackageIntelCoverage:                "カバレッジ: %[2]d 個中 %[1]d 個のエコシステムに対応",
	PackageIntelNotCovered:              "未対応: %s",
	PackageIntelFlagEcosystem:           "指定したエコシステムのみ。カタログ ID またはエイリアスで指定（複数回指定またはカンマ区切り）。例: maven,pypi,debian",
	PackageIntelFlagStatus:              "表示するステータス（カンマ区切り）: affected、fixed、not_affected、under_investigation、または all（デフォルト: affected,under_investigation）",
	PackageIntelFlagRelease:             "GET /package-intel/v1/ecosystems/{eco} に表示されるディストリビューションのリリース。例: 22.04、9、leap-15.6（ディストリビューションのみ。言語の行には一致しません）",
	PackageIntelFlagBinary:              "ソース パッケージごとではなくバイナリ パッケージごとに 1 行で表示する（ディストリビューションのみ。言語の行は変わりません）",
	PackageIntelFlagLimit:               "1 ページあたりの行数。1～1000（API のデフォルトは 100）",
	PackageIntelFlagCursor:              "next_cursor の値から続行する",
	PackageIntelFlagAll:                 "next_cursor で自動的にページングし、結合した 1 つの data 配列を出力する",
	PackageIntelFlagFullResponse:        "_meta.coverage と next_cursor を含む完全なレスポンス エンベロープを出力する",
	PackageIntelHintRoleRequired:        "トークンにパッケージインテリジェンスの利用権限がありません。",
	PackageIntelShort:                   "パッケージインテリジェンスの検索（api /package-intel/v1）",
	PackageIntelVulnerabilitiesShort:    "脆弱性別のパッケージインテリジェンス（api /package-intel/v1/vulnerabilities）",
	PackageIntelFlagEntitlements:        "インストール元の有償チャネル（カンマ区切り）。例: ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts。これらの修正は fixed_version に反映されます",
	PackageIntelWalkStopped:             "途中で停止しました: API がカーソルを繰り返したか、空のページを返しました。残りが欠けている可能性があります（next_cursor %s）",
	PackageIntelEcosystemsShort:         "パッケージインテリジェンスのカタログ（api /package-intel/v1/ecosystems）",
	PackageIntelEcosystemsListShort:     "パッケージインテリジェンスが対応するエコシステムを一覧表示する",
	PackageIntelEcosystemsGetShort:      "ID またはエイリアスでエコシステムを 1 つ表示する",
	PackageIntelEcosystemsPackagesShort: "1 つのエコシステムに保存されているパッケージをページ単位でたどる",
	PackageIntelEcosystemsBackupShort:   "1 つのエコシステムのデータセットをダウンロードする",
	PackageIntelEcosystemsBackupLong: heredoc.Doc(`
		1 つのエコシステムのデータセットを、すべてのパートを含めて --dir に
		ダウンロードします。

		各パートは API が示す sha256 と照合されます。一致しないパートがあると
		コマンドは失敗し、すでに存在するファイルは変更されません。--urls を指定すると、
		ダウンロードする代わりに署名付きダウンロード URL を出力します。

		GET /package-intel/v1/ecosystems/{eco}/backup。パッケージインテリジェンスの
		利用権限が必要です。
	`),
	PackageIntelPackagesShort:    "パッケージ別のパッケージインテリジェンス（api /package-intel/v1/packages）",
	PackageIntelPackagesGetShort: "purl またはアーティファクトのハッシュでパッケージ バージョンを 1 つ検索する",
	PackageIntelPackagesGetLong: heredoc.Doc(`
		purl またはアーティファクトのチェックサムでパッケージ バージョンを 1 つ
		検索します。pkg: で始まる引数は purl、それ以外はハッシュとして扱います。

		結果が空でも、問題がないとは限りません。API にそのバージョンのレコードが
		ない場合、API は判定が確定していないと返し、このコマンドは警告を表示します。
		デフォルトでは affected と under_investigation の脆弱性のみを表示します。
		--status all ですべてのステータスを表示します。

		GET /package-intel/v1/packages。パッケージインテリジェンスの利用権限が
		必要です。
	`),
	PackageIntelPackagesBatchShort: "purl またはアーティファクトのハッシュで多数のパッケージ バージョンを検索する",
	PackageIntelPackagesBatchLong: heredoc.Doc(`
		引数、--from-file、または stdin から 1 行に 1 件ずつ受け取り、多数の
		パッケージ バージョンをまとめて検索します。pkg: で始まる入力は purl、
		それ以外はハッシュとして扱います。入力は 1 リクエストあたり purl 100 件
		またはハッシュ 1,000 件ずつ送信されます。

		出力は一致したレコードです。一致しなかった入力の件数は stderr に出力され、
		--full を指定すると _meta.unmatched が保持されます。API が読み取れない purl や、
		対応エコシステム外の purl が 1 件でもあると、そのリクエスト全体が失敗します。

		POST /package-intel/v1/packages/batch。パッケージインテリジェンスの
		利用権限が必要です。
	`),
	PackageIntelFilesShort:    "ファイル別のパッケージインテリジェンス（api /package-intel/v1/files）",
	PackageIntelFilesGetShort: "ハッシュ、パッケージ、または CVE で脆弱なファイルを検索する",
	PackageIntelFilesGetLong: heredoc.Doc(`
		次の 3 つの方法のいずれかで脆弱なファイルを検索します:

		  --hash   このファイルを含むパッケージ バージョン
		  --purl   このパッケージ バージョンに含まれるすべての脆弱なファイル
		  --cve    この CVE の根拠となるすべてのファイル（1 ページずつ）

		--cve を --hash または --purl と併用すると、その CVE を示す一致のみが
		残ります。--cursor、--limit、--all は --cve 単独の場合にのみ適用されます。

		GET /package-intel/v1/files。パッケージインテリジェンスの利用権限が
		必要です。
	`),
	PackageIntelFilesBatchShort:   "多数のファイル ハッシュを検索する（1 リクエストあたり 1,000 件）",
	PackageIntelStatusShort:       "パッケージインテリジェンスと各データセットの稼働状況を表示する",
	PackageIntelOpenAPIShort:      "パッケージインテリジェンスの OpenAPI ドキュメントを出力する",
	PackageIntelEcosystemsFound:   "%d 個のエコシステム",
	PackageIntelVersionsFound:     "%d 個のパッケージ バージョン",
	PackageIntelFilesFound:        "%d 個のファイル",
	PackageIntelFilesFoundAll:     "%d 個のファイル（%d ページ）",
	PackageIntelMatch:             "一致: %s",
	PackageIntelUndetermined:      "未確定（問題なしとは見なせません）: %s",
	PackageIntelBatchSkipped:      "未送信: どのエコシステムも対応していないタイプの purl が %d 件あります（不一致として集計）: %s",
	PackageIntelBatchUndetermined: "%s: 未確定（問題なしとは見なせません）: %s",
	PackageIntelBackupDownloaded:  "%d 個のファイルを %s にダウンロードしました。sha256 のないパートは検証されていません",
	PackageIntelUndecided:         "判定なし（match: %s）: このバージョンに該当するレコードがないため、結果が空でも問題がないことを意味しません",
	PackageIntelReputation:        "%[1]s は %[3]s によって %[2]s と判定されています",
	PackageIntelBatchMatched:      "入力 %[2]d 件中 %[1]d 件が一致しました",
	PackageIntelBatchUnmatched:    "%d 件の入力が一致しませんでした。--full を指定すると _meta.unmatched に一覧表示されます",
	PackageIntelStatusNotOK:       "パッケージインテリジェンスの状態は %s です: %s",
	PackageIntelBackupInfo:        "%s のバックアップ: %d 個のファイル、生成日時 %s",
	PackageIntelBackupFile:        "%s をダウンロードしています",
	PackageIntelBackupNoSHA256:    "%s: API が sha256 を返さなかったため、検証されていません",
	PackageIntelBackupComplete:    "%d 個のファイルを %s にダウンロードし、検証しました",
	PackageIntelFlagKind:          "この種類のみ: language または os",
	PackageIntelFlagName:          "この名前のパッケージのみ",
	PackageIntelFlagNamespace:     "この名前空間のパッケージのみ",
	PackageIntelFlagBrowseCVE:     "CVE の影響を受けるパッケージのみ。例: CVE-2021-44228",
	PackageIntelFlagArch:          "ディストリビューションのアーキテクチャ。例: amd64, x86_64（ディストリビューションのみ）",
	PackageIntelFlagUpdatedSince:  "この RFC 3339 形式の日時以降に更新されたパッケージのみ。例: 2026-12-01T00:00:00Z",
	PackageIntelFlagAlgorithm:     "長さだけでは判別できない場合のハッシュ アルゴリズム: md5、sha1、sha256、sha512、または blake2b-256",
	PackageIntelFlagPackageType:   "source または binary（ディストリビューションのみ）",
	PackageIntelFlagFromFile:      "入力をファイルから 1 行に 1 件ずつ読み込む（# コメントと空行は無視）",
	PackageIntelFlagHash:          "ファイルの SHA-1、Git blob SHA-1、または SHA-256",
	PackageIntelFlagPurl:          "パッケージ バージョンの purl",
	PackageIntelFlagFilesCVE:      "CVE ID。例: CVE-2021-44228",
	PackageIntelFlagFileEcosystem: "このエコシステム内の一致のみ",
	PackageIntelFlagTier:          "エビデンスの階層（カンマ区切り）: fix-commit、distro-patch、version-diff、whole-release、または all（デフォルトは fix-commit,distro-patch）",
	PackageIntelFlagDir:           "ダウンロード先のディレクトリ",
	PackageIntelFlagURLs:          "ダウンロードする代わりに署名付きダウンロード URL を出力する",

	BackupShort: "一括アーカイブを取得またはダウンロードする",
	BackupLong: heredoc.Doc(`
		一括アーカイブを取得またはダウンロードします。

		  backup url|download <index>           v3、インデックス本来のレコード
		  backup advisory url|download <feed>   v4、CVE 5.2 レコード（CVE ごとに 1 件）
	`),
	BackupListShort:     "バックアップを利用できるインデックスを一覧表示する",
	BackupListFull:      "%d 件のバックアップを表示しています",
	BackupUrlShort:      "インデックスのバックアップの一時的な署名付き URL を取得する",
	BackupDownloadShort: "インデックスのバックアップをダウンロードする",

	BackupDownloadInfo:     "%s のバックアップ（作成日: %s）をダウンロードしています",
	BackupDownloadProgress: "バックアップを %s としてダウンロードしています",
	BackupDownloadComplete: "バックアップのダウンロードが完了しました",

	BackupAdvisoryShort:         "v4 アドバイザリ フィードのバックアップをダウンロードする",
	BackupAdvisoryOverwrite:     "%s の名前にはタイムスタンプがないため、再ダウンロードすると同じ場所で置き換えられます",
	BackupAdvisoryListShort:     "バックアップを利用できるアドバイザリ フィードを一覧表示する（GET /v4/backup）",
	BackupAdvisoryListFull:      "%d 件のアドバイザリ フィードのバックアップを表示しています",
	BackupAdvisoryUrlShort:      "アドバイザリ フィードのバックアップの一時的な署名付き URL を取得する（GET /v4/backup/{feed}）",
	BackupAdvisoryDownloadShort: "アドバイザリ フィードのバックアップをダウンロードする（GET /v4/backup/{feed}）",
	BackupAdvisoryDownloadInfo:  "%s のアドバイザリ フィードのバックアップをダウンロードしています",
	BackupAdvisoryErrorRequired: "フィード名は必須です",
	BackupAdvisoryUnavailable:   "フィード '%s' には現在利用できるバックアップがありません",

	CpeShort:               "指定した cpe に関連する CVE を検索する",
	CpeExample:             "vulncheck cpe \"%s\"",
	CpeNoCves:              "cpe %s の CVE は見つかりませんでした",
	CpeCvesFound:           "cpe %[2]s の CVE が %[1]d 件見つかりました",
	CpeErrorSchemeRequired: "cpe スキームは必須です",

	PurlShort:               "指定した PURL の CVE または脆弱性を検索する",
	PurlExample:             "vulncheck purl \"%s\"",
	PurlErrorSchemeRequired: "purl スキームは必須です",

	PurlNoVulns:    "purl %s の脆弱性は見つかりませんでした",
	PurlVulnFound:  "purl %s の脆弱性が 1 件見つかりました",
	PurlVulnsFound: "purl %[2]s の脆弱性が %[1]d 件見つかりました",
	PurlMalicious:  "purl %s は悪意のあるパッケージとしてフラグ付けされています（ソース: %s）",

	RuleShort:                 "Initial Access Intelligence の指定したルールを検索する",
	RuleErrorRequired:         "ルール名は必須です",
	RuleExample:               "vulncheck rule \"%s\" \nvulncheck rule \"%s\"",
	RuleErrorRuleNameRequired: "ルール名は必須です",

	TagShort:                "IP Intelligence のタグを一覧表示する",
	TagExample:              "vulncheck tag \"%s\"",
	TagErrorTagNameRequired: "タグ名は必須です",

	PdnsShort:                 "IP Intelligence の Protective DNS レコードを一覧表示する",
	PdnsExample:               "vulncheck pdns \"%s\"",
	PdnsErrorListNameRequired: "リスト名は必須です",

	ScanShort:                   "ディレクトリをスキャンして脆弱性を探す",
	ScanExample:                 "vulncheck scan /path/to/directory",
	ScanSbomStart:               "SBOM を生成しています",
	ScanSbomLoad:                "SBOM ファイル %s を読み込んでいます",
	ScanSbomEnd:                 "SBOM を作成しました",
	ScanSbomLoaded:              "SBOM ファイルを読み込みました",
	ScanExtractPurlStart:        "PURL を抽出しています",
	ScanExtractPurlEnd:          "%d 個の PURL を抽出しました",
	ScanScanPurlStart:           "PURL をスキャンしています",
	ScanScanPurlStartOffline:    "[OFFLINE] PURL をスキャンしています",
	ScanScanPurlProgress:        "PURL をスキャンしています [%d/%d]",
	ScanScanPurlProgressOffline: "[OFFLINE] PURL をスキャンしています [%d/%d]",
	ScanScanPurlEnd:             "PURL のスキャン: %[2]d 個のパッケージで %[1]d 件の脆弱性が見つかりました",
	ScanScanPurlEndPartial:      "PURL のスキャン: %[3]d 個中 %[2]d 個のパッケージで %[1]d 件の脆弱性が見つかりました",
	ScanUnprocessed:             "%[2]d 個中 %[1]d 個のコンポーネントは評価できなかったため、上記の件数に含まれていません:",
	ScanUnprocessedMore:         "  ...ほか %d 個（全一覧はスキャン出力ファイルを参照してください）",
	ScanMalicious:               "悪意のあるものとしてフラグ付けされたコンポーネント（%d 個）:",
	ScanScanPurlEndOffline:      "[OFFLINE] PURL のスキャン: %[2]d 個のパッケージで %[1]d 件の脆弱性が見つかりました",

	ScanScanCpeStartOffline:    "[OFFLINE] CPE をスキャンしています",
	ScanScanCpeProgressOffline: "[OFFLINE] CPE をスキャンしています [%d/%d]",
	ScanScanCpeEndOffline:      "[OFFLINE] CPE のスキャン: %[2]d 個の CPE で %[1]d 件の脆弱性が見つかりました",

	ScanExtractCpeStart: "CPE を抽出しています",
	ScanExtractCpeEnd:   "%d 個の CPE を抽出しました",

	ScanVulnMetaStart: "脆弱性メタデータを取得しています",
	ScanVulnMetaEnd:   "脆弱性メタデータを取得しました",

	ScanVulnOfflineMetaStart: "[OFFLINE] 脆弱性メタデータを取得しています",
	ScanVulnOfflineMetaEnd:   "[OFFLINE] 脆弱性メタデータを取得しました",

	ScanVulnOfflineMetaUnavailable: "vulncheck-nvd2 インデックスがキャッシュされていないため、CVSS スコア、KEV ステータス、説明を利用できません。次を実行してください: vulncheck offline sync --add vulncheck-nvd2",

	ScanNoCvesFound:            "%d 個のパッケージで脆弱性は見つかりませんでした",
	ScanBenchmark:              "スキャンは %s で完了しました",
	ScanErrorDirectoryRequired: "エラー: ディレクトリは必須です",

	UpgradeShort: "vulncheck CLI を最新バージョンにアップグレードする",
	UpgradeLong: heredoc.Doc(`
			GitHub リリースからお使いのプラットフォームに適したバイナリをダウンロードして
			インストールし、vulncheck CLI を最新バージョンにアップグレードします。
		`),

	UpgradeLatestShort: "最新バージョンにアップグレードする",
	UpgradeLatestLong:  "CLI を最新バージョンにアップグレードします。",

	UpgradeStatusShort: "アップグレードのステータスを確認する",
	UpgradeStatusLong:  "CLI の新しいバージョンが利用可能かどうかを確認します。",

	ErrorUnauthorized: "エラー: 認証されていません。次のコマンドで認証してください: vulncheck auth login",
	ErrorNoToken:      "トークンが見つかりません。`vulncheck auth login` を実行して認証するか、環境変数 `VULNCHECK_API_TOKEN` を設定してください。",

	OfflineStatusShort: "オフライン データベースのステータスを確認する",
	OfflineStatusLong:  "オフライン データベースのステータスを確認します",

	HelpUsage:                    "使い方:",
	HelpAliases:                  "エイリアス:",
	HelpExamples:                 "例:",
	HelpAvailableCommands:        "利用可能なコマンド:",
	HelpAdditionalCommands:       "その他のコマンド:",
	HelpFlags:                    "フラグ:",
	HelpGlobalFlags:              "グローバルフラグ:",
	HelpAdditionalTopics:         "その他のヘルプトピック:",
	HelpMoreInfo:                 "コマンドの詳細は \"%s\" を実行してください。",
	HelpCommandShort:             "任意のコマンドのヘルプを表示する",
	HelpCommandLong:              "help はアプリケーションの任意のコマンドのヘルプを表示します。\n詳細は %[1]s help [path to command] と入力してください。",
	CompletionShort:              "指定したシェル用の自動補完スクリプトを生成する",
	CompletionLong:               "指定したシェル用に %[1]s の自動補完スクリプトを生成します。\n生成したスクリプトの使い方は、各サブコマンドのヘルプを参照してください。\n",
	CompletionShellShort:         "%s 用の自動補完スクリプトを生成する",
	CompletionFlagNoDescriptions: "補完の説明を表示しない",
	CompletionBashLong:           "bash シェル用の自動補完スクリプトを生成します。\n\nこのスクリプトには 'bash-completion' パッケージが必要です。\nまだインストールされていない場合は、OS のパッケージマネージャーでインストールできます。\n\n現在のシェルセッションで補完を読み込むには:\n\n\tsource <(%[1]s completion bash)\n\n新しいセッションで毎回補完を読み込むには、次を一度実行します:\n\n#### Linux:\n\n\t%[1]s completion bash > /etc/bash_completion.d/%[1]s\n\n#### macOS:\n\n\t%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s\n\nこの設定を有効にするには、新しいシェルを起動する必要があります。\n",
	CompletionZshLong:            "zsh シェル用の自動補完スクリプトを生成します。\n\nお使いの環境でシェル補完がまだ有効になっていない場合は、\n有効にする必要があります。次を一度実行してください:\n\n\techo \"autoload -U compinit; compinit\" >> ~/.zshrc\n\n現在のシェルセッションで補完を読み込むには:\n\n\tsource <(%[1]s completion zsh)\n\n新しいセッションで毎回補完を読み込むには、次を一度実行します:\n\n#### Linux:\n\n\t%[1]s completion zsh > \"${fpath[1]}/_%[1]s\"\n\n#### macOS:\n\n\t%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s\n\nこの設定を有効にするには、新しいシェルを起動する必要があります。\n",
	CompletionFishLong:           "fish シェル用の自動補完スクリプトを生成します。\n\n現在のシェルセッションで補完を読み込むには:\n\n\t%[1]s completion fish | source\n\n新しいセッションで毎回補完を読み込むには、次を一度実行します:\n\n\t%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish\n\nこの設定を有効にするには、新しいシェルを起動する必要があります。\n",
	CompletionPowershellLong:     "PowerShell 用の自動補完スクリプトを生成します。\n\n現在のシェルセッションで補完を読み込むには:\n\n\t%[1]s completion powershell | Out-String | Invoke-Expression\n\n新しいセッションで毎回補完を読み込むには、上のコマンドの出力を\nPowerShell プロファイルに追加します。\n",

	// Advisory query flags and validation.
	AdvisoryFlagFeed:            "アドバイザリ フィード名で絞り込む（'vulncheck advisory feeds' を参照）",
	AdvisoryFlagCve:             "CVE ID で絞り込む（例: CVE-2019-12255）",
	AdvisoryFlagVendor:          "ベンダー名で絞り込む",
	AdvisoryFlagProduct:         "製品名で絞り込む",
	AdvisoryFlagPlatform:        "OS またはプラットフォームで絞り込む",
	AdvisoryFlagVersion:         "製品バージョンで絞り込む（semver 対応）",
	AdvisoryFlagCpe:             "CPE で絞り込む",
	AdvisoryFlagPurl:            "パッケージ URL で絞り込む",
	AdvisoryFlagPackageName:     "パッケージ名で絞り込む",
	AdvisoryFlagReferenceURL:    "参照 URL で絞り込む",
	AdvisoryFlagReferenceTag:    "参照タグで絞り込む",
	AdvisoryFlagDescriptionLang: "説明文の言語で絞り込む",
	AdvisoryFlagUpdatedAfter:    "RFC3339 形式の日付または日付式（例: now-30d）より後に更新されたもの",
	AdvisoryFlagUpdatedBefore:   "RFC3339 形式の日付または日付式より前に更新されたもの",
	AdvisoryFlagLimit:           "1 ページあたりのレコード数（最大 %d、既定 %d）。--all 指定時は無視されます",
	AdvisoryFlagPage:            "ページ番号。ページ x 件数は 10000 を超えられません",
	AdvisoryFlagCursor:          "--full が出力した next_cursor の値から続ける。--all を使わずに結果ウィンドウより先へ進む唯一の方法です",
	AdvisoryFlagStartCursor:     "カーソル方式のページングを開始し、--full が続きの next_cursor を返すようにする",
	AdvisoryFlagAll:             "最大ページサイズ（%d）でカーソルを使って自動的にページを進め、一致するすべてのレコードを出力する。--page とは併用できません",
	AdvisoryFlagFull:            "_meta を含むレスポンス全体を出力する",
	AdvisoryAllWithPage:         "--all は --page と併用できません。--all はカーソルですべてのページを処理します",
	AdvisoryAllWithCursor:       "--all は --cursor や --start-cursor と併用できません。--all 自身がカーソル方式のページングを行います",
	AdvisoryAllWithLimit:        "--all は --limit %d と併用できません。常に最大ページサイズ %d で処理します",
	FeedNotFound:                "アドバイザリ フィード '%s' は存在しません",
	FeedNotFoundSuggest:         "アドバイザリ フィード '%s' は存在しません。もしかして: %s",
	FeedNotFoundPrompt:          "アドバイザリ フィード '%s' は存在しません。次のいずれかですか?",
	IndexNotFound:               "インデックス '%s' は存在しません",
	IndexNotFoundSuggest:        "インデックス '%s' は存在しません。もしかして: %s",
	IndexNotFoundPrompt:         "インデックス '%s' は存在しません。次のいずれかですか?",
	IndexNameRequired:           "インデックス名は必須です",
	IndexInvalidFlagValue:       "--%s の値が無効です: %v",
	IndexFlagAll:                "next_cursor で自動的にページを進め、結合した 1 つの data 配列を出力する",

	// Labels for key/value output (r.Stat).
	StatPagesWalked:     "処理したページ数",
	StatPageSize:        "ページサイズ",
	StatPage:            "ページ",
	StatPageOf:          "%d / %d",
	StatLimit:           "件数",
	StatNextCursor:      "次のカーソル",
	StatResultsFound:    "検出結果",
	StatResultsFiltered: "検出結果/絞り込み後",
	StatSearchDuration:  "検索時間",
	StatSeconds:         "%.2f 秒",
	StatVulnsFound:      "検出された脆弱性",
	StatTokenSource:     "トークンの取得元",
	StatFeed:            "フィード",
	StatCorpus:          "コーパス",
	StatFormat:          "形式",
	StatExpires:         "有効期限",
	StatFilename:        "ファイル名",
	StatDateAdded:       "追加日",

	// Batch lookups and lookup flags.
	BatchRequiresJSON: "%s の一括検索には --json 出力が必要です",
	FlagFromFileCPE:   "ファイルから CPE を 1 行に 1 つずつ読み込む（# のコメントと空行はスキップ）",
	FlagFromFilePURL:  "ファイルから PURL を 1 行に 1 つずつ読み込む（# のコメントと空行はスキップ）",
	FlagFromFileList:  "ファイルからリスト名を 1 行に 1 つずつ読み込む",
	FlagFromFileTag:   "ファイルからタグ名を 1 行に 1 つずつ読み込む",
	RuleResults:       "結果",
	RuleFlagTable:     "表形式で出力する",

	// NVD flags.
	NvdFlagResultsPerPage:    "1 ページあたりの結果数（エンドポイントの最大値が既定値でもあります）",
	NvdFlagStartIndex:        "最初の結果のオフセット（0 始まり）",
	NvdFlagCursor:            "カーソル方式のページング: 最初のページには \"\" を渡し、以降は各レスポンスの nextCursor を渡す（--full を参照）",
	NvdFlagLastModStart:      "この日時以降に最終更新されたもの（ISO-8601）。--last-mod-end-date が必要です",
	NvdFlagLastModEnd:        "この日時以前に最終更新されたもの（ISO-8601）。--last-mod-start-date が必要です",
	NvdFlagCveID:             "単一の CVE ID（例: CVE-2021-44228）",
	NvdFlagCveIDs:            "カンマ区切りの CVE ID",
	NvdFlagCpeName:           "完全な CPE 2.3 名。構成がこれに一致する CVE",
	NvdFlagIsVulnerable:      "--cpe-name が脆弱とマークされている CVE のみ",
	NvdFlagVirtualMatch:      "構成条件と照合する CPE 2.3 名またはプレフィックス",
	NvdFlagVersionStart:      "バージョンの下限。--virtual-match-string と --version-start-type が必要です",
	NvdFlagVersionEnd:        "バージョンの上限。--virtual-match-string と --version-end-type が必要です",
	NvdFlagBoundType:         "including または excluding",
	NvdFlagVulnStatuses:      "カンマ区切りの vulnStatus 値（例: Analyzed,Modified）",
	NvdFlagCveTag:            "disputed、unsupported-when-assigned または exclusively-hosted-service",
	NvdFlagNoRejected:        "却下された CVE を除外する",
	NvdFlagHasKev:            "CISA KEV カタログに含まれる CVE のみ",
	NvdFlagVcVulnerableCPEs:  "VulnCheck のフラットな vcVulnerableCPEs リストを各レコードに含める",
	NvdFlagPubStart:          "この日時以降に公開されたもの（ISO-8601）。--pub-end-date が必要です",
	NvdFlagPubEnd:            "この日時以前に公開されたもの（ISO-8601）。--pub-start-date が必要です",
	NvdFlagSourceIdentifier:  "このソースの CVE のみ（例: cve@mitre.org）",
	NvdFlagHistoryCveID:      "この CVE への変更のみ",
	NvdFlagEventName:         "この種類の変更のみ（例: \"CVE Modified\"）",
	NvdFlagChangeStart:       "この日時以降に変更されたもの（ISO-8601）。--change-end-date が必要です",
	NvdFlagChangeEnd:         "この日時以前に変更されたもの（ISO-8601）。--change-start-date が必要です",
	NvdFlagCpeNameID:         "NVD UUID で指定する単一の辞書エントリ",
	NvdFlagCpeMatchString:    "CPE 2.3 名またはプレフィックス（例: cpe:2.3:a:apache:log4j）",
	NvdFlagMatchCriteriaCpes: "このマッチ条件 UUID が解決される CPE 名",
	NvdFlagCpeMatchCveID:     "この CVE の構成に含まれるマッチ条件",
	NvdFlagMatchCriteriaID:   "NVD UUID で指定する単一のマッチ条件",
	NvdFlagSourceOnly:        "この識別子を持つソースのみ（例: cve@mitre.org）",

	// Offline lookups and sync.
	OfflineIndexRequired:     "続行するにはインデックス %s が必要です",
	OfflineSearching:         "インデックス %s を検索しています（最終更新日: %s）",
	OfflinePurlUnsupportedOS: "この OS のオフライン PURL 検索にはまだ対応していません。support@vulncheck.com までお問い合わせください",
	IpintelTimeframeRequired: "期間の引数が必要です: 期間（3d、10d、30d のいずれか）",
	IpintelTimeframeInvalid:  "無効な期間です: %s。次のいずれかを指定してください: %v",
	IpintelFilterRequired:    "フィルター フラグを 1 つ以上指定する必要があります",
	IpintelNotCached:         "このコマンドにはインデックス ipintel-%s が必要ですが、キャッシュされていません",
	IpintelResultLine:        "%2d. IP: %-15s 国: %-15s ASN: %-10s ID: %s",
	SyncUnexpectedArg:        "予期しない引数 %q です。そのインデックスを同期するには --add %s を使用してください",
	SyncPurged:               "キャッシュされたインデックスをすべて削除しました。",
	SyncNothing:              "同期するインデックスがありません。--add <name>（複数指定可）、--remove <name>、または --purge を指定してください",
	SyncSelect:               "同期するインデックスを選択してください",
	SyncCompleted:            "同期が完了しました: %s",
	SyncNotCached:            "インデックス %s が必要ですが、まだキャッシュされていません。先に `vulncheck offline sync --add %s` を実行してください",
	SyncPrompt:               "インデックス %s が必要ですが、まだキャッシュされていません。ダウンロードしますか?",
	PackagesExpectOneCVE:     "CVE ID は 1 つだけ指定してください（%d 個指定されました）",

	// Authentication.
	LoginInvalidChoice:       "無効な選択です",
	LoginTokenPrompt:         "認証トークンを入力してください",
	LoginTokenVerifyFailed:   "トークンの検証に失敗しました: %v",
	LoginTokenInvalid:        "指定されたトークンは無効です",
	LoginWebUnavailable:      "この方法は利用できません。vulncheck auth login token を試してください",
	LoginWebLaunching:        "ブラウザーで console.vulncheck.com を開いています...",
	LoginWebAwaiting:         " 確認を待っています...",
	LoginWebDenied:           "リクエストが拒否されました",
	LoginEnvSet:              "%s が設定されているため、CLI はすでにそれで認証しており、`auth login` は効果がありません",
	LoginEnvSetShadowedHint:  "設定ファイルには別のトークンがすでに保存されています。それを使うには、%s。または、環境変数のトークンをそのまま使い続けてください。",
	LoginEnvSetHint:          "それが使いたいトークンであれば、何もする必要はありません。代わりに別の認証情報を設定ファイルに保存するには、先に%s。",
	LoginSelectMethod:        "認証方法を選択してください",
	LoginMethodWeb:           "Web ブラウザーでログイン（Safari では動作しません）",
	LoginMethodToken:         "認証トークンを貼り付け",
	LoginSelectFailed:        "認証方法を選択できませんでした: %v",
	LoginExistingToken:       "トークンがすでに保存されています。先に無効化しますか?",
	Yes:                      "はい",
	No:                       "いいえ",
	LoginRemoveFailed:        "設定からトークンを削除できませんでした",
	LoginTokenRemovedInvalid: "トークンが無効だったため、設定から削除します",
	LoginTokenInvalidated:    "トークンを無効化しました",
	LoginVerifying:           " トークンを検証しています...",
	LoginVerifiedEnv:         "%s（%s）として確認しました。トークンは %s のものを使用しており、設定ファイルは変更していません",
	LoginSaveFailed:          "トークンを保存できませんでした: %v",
	LoginAuthenticated:       "%s（%s）として認証しました",
	LogoutEnvSet:             "%s が設定されています。`auth logout` では環境変数を解除できません",
	LogoutEnvSetShadowedHint: "設定ファイルに保存されたトークンを取り消して削除するには、%s。その後、もう一度 `vulncheck auth logout` を実行してください。",
	LogoutEnvSetHint:         "使用をやめるには、%s。今後使えないようにする場合は `vulncheck token remove <id>` で取り消してください。",
	AuthStatusEnvVar:         "環境変数 %s",
	AuthStatusConfigFile:     "設定ファイル",
	AuthStatusTokenRejected:  "サーバーがトークンを拒否しました",
	AuthStatusOverriding:     "%s が、設定ファイルに保存された別のトークンより優先されています。",
	UnsetHintOne:             "環境から %s を削除してください",
	UnsetHintMany:            "環境から %s と %s を削除してください",
	AuthHintShadowed:         "使用中のトークンは %s のもので、設定ファイルに保存された別のトークンより優先されています。保存済みのトークンを使うには、%s。",
	AuthHintEnvNotConfig:     "使用中のトークンは設定ファイルではなく %s のものです。",
	AuthHintEnv:              "使用中のトークンは %s のものです。",
	HintLabel:                "ヒント: %s\n",
	AuthHelpGitHubActions:    "vulncheck: GitHub Actions のワークフローで VulnCheck CLI を使うには、環境変数 VULNCHECK_API_TOKEN を設定してください。例:\n  env:\n    VULNCHECK_API_TOKEN: ${{ secrets.VULNCHECK_API_TOKEN }}\nシークレット名はご自身のものに置き換えてください。vulncheck-oss/action は VC_TOKEN を使用しており、こちらも引き続き使用できます。\n存在しないシークレットは空文字列に展開され、ここではトークンがないものとして扱われます。\n",
	AuthHelpCI:               "vulncheck: 自動化で VulnCheck CLI を使うには、環境変数 VULNCHECK_API_TOKEN を設定してください。\n",
	AuthHelpDefault:          "VulnCheck CLI を使い始めるには、次を実行してください: vulncheck auth login\nまたは、VulnCheck ポータル（https://console.vulncheck.com/token）で取得した VulnCheck トークンを環境変数 VULNCHECK_API_TOKEN に設定してください。\n",

	// Error messages the classifier gives API and network failures.
	ErrCancelled:         "キャンセルされました",
	ErrUnauthorizedToken: "認証されていません: トークンがないか無効です",
	ErrPaymentRequired:   "支払いが必要です: このエンドポイントはご利用のプランに含まれていません",
	ErrForbidden:         "アクセスが拒否されました: トークンにこのリソースへの権限がありません",
	ErrNotFound:          "見つかりません",
	ErrRateLimited:       "レート制限を超えました。しばらくしてから再試行してください",
	ErrNetwork:           "ネットワーク エラー: %s",
	ErrRequestFailed:     "リクエストに失敗しました: %s",
	ErrDNS:               "DNS の名前解決に失敗しました: %s",

	// Scan.
	ScanEnrichWithInput: "--sbom-input-file で作成済みの SBOM を読み込む場合、--enrich は効果がありません",
	ScanEnrichOffline:   "--enrich にはネットワーク接続が必要なため、--offline とは併用できません",
	ScanLoadingSbom:     "%s から SBOM を読み込んでいます",
	ScanLoadedSbom:      "%s から SBOM を読み込みました",
	ScanCpeOnlineSoon:   "オンライン モードでの CPE の抽出とスキャンは近日対応予定です",
	ScanSavingSbom:      "SBOM を %s に保存しています",
	ScanSbomSaved:       "SBOM を %s に保存しました",
	ScanSavingResults:   "結果を %s に保存しています",
	ScanResultsSaved:    "結果を %s に保存しました",
	ScanSbomOnlyDone:    "SBOM の生成が完了しました",
	ScanFlagOffline:     "オフライン モードで CVE を検索する（インデックスのキャッシュが必要）",
	ScanFlagOfflineMeta: "オフライン モードと併用して CVE メタデータを補完する（vulncheck-nvd2 インデックスのキャッシュが必要）",
	ScanFlagWarnOnIndex: "インデックスがローカルにない場合、終了せずに警告を表示する",
	ScanFlagDisableUI:   "対話型の UI 要素（プログレスバー、スピナー）を無効にする",

	// Tokens.
	TokenFlagAllowStdout:    "新しく作成したトークンを stdout の JSON に含める。既定ではオフ: トークンは stderr に単独の行として書き出されるため、`> file.json` でキャプチャしてもシークレットが含まれることはありません。",
	TokenFlagLimit:          "ページサイズ。0 ではサーバーの既定値を使用",
	TokenFlagPage:           "1 始まりのページ番号。0 では最初のページから開始",
	TokenFlagAll:            "すべてのページを自動的に取得し、結合した 1 つのリストを出力する",
	TokenBrowseNeedsTTY:     "token browse には対話型ターミナルが必要です。代わりに `vulncheck token list --json` を使用してください",
	TokenNotFound:           "選択したトークンが見つかりません",
	TokenLabelPrompt:        "新しいトークンのラベルを入力してください",
	TokenCreated:            "トークンを作成しました",
	TokenCopyNow:            "新しいトークン（今すぐコピーしてください。再表示されません）:",
	PressEnter:              "Enter キーを押して続行...",
	TokenDetails:            "トークンの詳細",
	LabelSource:             "取得元:",
	LabelLocation:           "場所:",
	LabelLastActivity:       "最終アクティビティ:",
	TokenChooseAction:       "操作を選択してください",
	TokenActionBack:         "トークン一覧に戻る",
	TokenActionDelete:       "トークンを削除",
	TokenActionQuit:         "終了",
	TokenInvalidAction:      "無効な操作です",
	TokenDeleteConfirm:      "トークン %s を削除してもよろしいですか?",
	TokenDeleteIrreversible: "この操作は元に戻せません。",

	// Upgrade.
	UpgradeFlagForce:              "すでに最新バージョンでも強制的にアップグレードする",
	UpgradeFlagVersion:            "特定のバージョンにアップグレードする（例: 1.0.0）",
	UpgradeFetchLatestFailed:      "最新リリースを取得できませんでした: %v",
	UpgradeFetchVersionFailed:     "バージョン %s のリリースを取得できませんでした: %v",
	UpgradeInvalidCurrent:         "現在のバージョンが無効です: %v",
	UpgradeInvalidLatest:          "最新バージョンが無効です: %v",
	UpgradePlatformAssetFailed:    "プラットフォーム用のアセットを特定できませんでした: %v",
	UpgradeAssetNotFound:          "アセット %s がリリース %s に見つかりません",
	UpgradeInstallFailed:          "ダウンロードとインストールに失敗しました: %v",
	UpgradeFromDev:                "🔄 開発ビルドから %s にアップグレードしています...\n",
	UpgradeFromTo:                 "🔄 %s から %s にアップグレードしています...\n",
	UpgradeForceFromDev:           "🔄 開発ビルドから %s に強制アップグレードしています...\n",
	UpgradeForceFromTo:            "🔄 %s から %s に強制アップグレードしています...\n",
	UpgradeAlreadyLatest:          "✅ すでに最新バージョンです（%s）\n",
	UpgradeSuccess:                "✅ バージョン %s にアップグレードしました!\n",
	UpgradeChangelog:              "🔗 変更履歴: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeDownloading:            "📥 %s をダウンロードしています...\n",
	UpgradeChecksumVerified:       "🔒 SHA-256 チェックサムを検証しました\n",
	UpgradeExtracting:             "📦 %s を展開しています...\n",
	UpgradeBackupCreated:          "💾 バックアップを %s に作成しました\n",
	UpgradeInstalling:             "🔧 新しいバイナリをインストールしています...\n",
	UpgradeInitiated:              "✅ アップグレードを開始しました。まもなくバイナリが置き換えられます。\n",
	UpgradeCheckingCurrent:        "現在のバージョンを確認しています",
	UpgradeCurrentDev:             "現在のバージョン: %s（開発ビルド）",
	UpgradeCurrent:                "現在のバージョン: %s",
	UpgradeFetchingLatest:         "GitHub から最新リリースを取得しています",
	UpgradeLatestAvailable:        "利用可能な最新バージョン: %s",
	UpgradeCheckingPlatform:       "プラットフォームの互換性を確認しています",
	UpgradePlatformUnavailable:    "プラットフォーム用のリリース（%s）はありません",
	UpgradePlatformFound:          "プラットフォーム用のアセットが見つかりました: %s",
	UpgradePlatformUnavailableFor: "⚠️  バージョン %[2]s にはプラットフォーム用のリリース（%[1]s）がありません\n",
	UpgradeLatestStable:           "💡 最新の安定版は %s です\n",
	UpgradeReleaseNotes:           "🔗 リリースノート: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeRunLatestInstall:       "💡 最新の安定版をインストールするには 'vulncheck upgrade latest' を実行してください",
	UpgradeAvailable:              "⬆️  アップデートがあります! %s から %s にアップグレードできます\n",
	UpgradeRunLatestUpdate:        "💡 最新バージョンに更新するには 'vulncheck upgrade latest' を実行してください",
	UpgradeRunningLatest:          "✅ 最新バージョンを使用しています（%s）\n",
	UpgradeRunningNewer:           "🚧 最新リリース（%[2]s）より新しいバージョン（%[1]s）を使用しています\n",

	// Table column headers and other terminal UI text.
	ColName:             "名前",
	ColTitle:            "タイトル",
	ColDescription:      "説明",
	ColBackup:           "バックアップ",
	ColWritten:          "書き込み日",
	ColFeed:             "フィード",
	ColAffected:         "影響",
	ColRefs:             "参照",
	ColUpdated:          "更新日",
	ColAvailable:        "利用可",
	ColSource:           "取得元",
	ColLocation:         "場所",
	ColLastActivity:     "最終アクティビティ",
	ColPart:             "種別",
	ColVendor:           "ベンダー",
	ColProduct:          "製品",
	ColVersion:          "バージョン",
	ColUpdate:           "アップデート",
	ColEdition:          "エディション",
	ColType:             "タイプ",
	ColNamespace:        "名前空間",
	ColQualifiers:       "修飾子",
	ColSubpath:          "サブパス",
	ColDetection:        "検出",
	ColFixedVersion:     "修正バージョン",
	ColFixed:            "修正済み",
	ColCVSSBase:         "CVSS 基本",
	ColCVSSTemporal:     "CVSS 現状",
	ColIndex:            "インデックス",
	ColLastSync:         "最終同期",
	ColSize:             "サイズ",
	CellYes:             "はい",
	CellNo:              "いいえ",
	DownloadError:       "ダウンロード エラー: %s\n",
	DownloadProgressOf:  "%s をダウンロード中: %d/%d バイト\n",
	DownloadProgress:    "%s をダウンロード中: %d バイト\n",
	PressAnyKey:         "いずれかのキーを押して終了",
	ProgressStartFailed: "進行状況を表示できませんでした: %v",
	Initializing:        "初期化しています...",
	BrowsingIndex:       "インデックスを参照中: %s",
}
