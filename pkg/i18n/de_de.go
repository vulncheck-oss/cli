package i18n

import "github.com/MakeNowJust/heredoc/v2"

// De is the German copy. Empty fields fall back to En.
var De = Copy{
	AboutInfo: heredoc.Doc(`
					Die VulnCheck CLI ist eine Befehlszeilenschnittstelle für die VulnCheck API
					Weitere Informationen zu unseren Produkten finden Sie unter https://vulncheck.com
					Die API-Dokumentation finden Sie unter https://docs.vulncheck.com
	`),
	InteractiveOnly: "Dieser Befehl ist interaktiv und kann nicht in einer CI-Umgebung ausgeführt werden, verwenden Sie stattdessen %s",
	RootShort:       "VulnCheck CLI.",
	RootLong:        "Nahtlos mit der VulnCheck API arbeiten.",

	CoreCommandsGroup: "Hauptbefehle",
	FlagHelp:          "Hilfe zum Befehl anzeigen",
	FlagJSON:          "Ausgabe als JSON auf stdout; Infos und Fortschritt gehen an stderr",
	FlagQuiet:         "Informationsausgaben unterdrücken (Fehler und Payloads werden weiterhin ausgegeben)",
	FlagNoColor:       "ANSI-Farbausgabe deaktivieren (berücksichtigt auch die Umgebungsvariable NO_COLOR)",
	FlagNoInteractive: "TUI-Eingabeaufforderungen und Bestätigungen deaktivieren; erforderlich für Headless- / CI-Betrieb",

	VersionShort:  "Aktuelle Version, Build-Datum und Changelog-URL anzeigen",
	CommandsShort: "Befehlsbaum als JSON ausgeben, um Funktionen für Agenten / Skills zu ermitteln",

	OfflineShort:          "Offline-Befehle",
	OfflineSyncShort:      "Indizes synchronisieren",
	OfflineSyncLong:       "Indizes für die Offline-Nutzung synchronisieren",
	OfflineSyncFlagChoose: "Zu synchronisierende Indizes auswählen, auch wenn bereits zwischengespeicherte vorhanden sind",
	OfflineSyncFlagAdd:    "Bestimmte Indizes zur Synchronisierung hinzufügen, durch Kommas getrennt",
	OfflineSyncFlagRemove: "Bestimmte Indizes aus der Synchronisierung entfernen",
	OfflineSyncFlagPurge:  "Alle zwischengespeicherten Indizes löschen",
	OfflineSyncFlagForce:  "Synchronisierung erzwingen, auch wenn der Index aktuell ist",
	OfflinePurlShort:      "Offline-PURL-Abfrage",
	OfflinePurlLong:       "Offline-Paketdaten über PURL-Schemata durchsuchen",
	OfflineCpeShort:       "Offline-CPE-Abfrage",
	OfflineCpeLong:        "Offline-Paketdaten über CPE-Schemata durchsuchen",
	OfflineCpeFlagStats:   "Nur Statistiken ausgeben",

	OfflineIpintelShort:      "IP-Intel-Offline-Suche",
	OfflineIpintelLong:       "Offline-IP-Intel-Daten durchsuchen",
	OfflineIpintelAliasShort: "IP-Intel-Offline-Suche für einen Zeitraum von %d Tagen",
	OfflineIpintelAliasLong:  "Offline-IP-Intel-Daten für einen Zeitraum von %d Tagen durchsuchen",
	IpintelFlagCountry:       "Nach Land filtern",
	IpintelFlagASN:           "Nach ASN filtern",
	IpintelFlagCIDR:          "Nach CIDR filtern",
	IpintelFlagCountryCode:   "Nach Ländercode filtern",
	IpintelFlagHostname:      "Nach Hostname filtern",
	IpintelFlagID:            "Nach ID filtern",

	AuthShort:       "vulncheck beim VulnCheck-Portal authentifizieren",
	AuthStatusShort: "Authentifizierungsstatus prüfen",
	AuthStatusLong:  "Prüfen, ob Sie derzeit authentifiziert sind, und falls ja, die Kontoinformationen anzeigen",
	AuthLoginShort:  "Beim VulnCheck-Portal authentifizieren",
	AuthLoginLong: heredoc.Docf(`
			Mit einem VulnCheck-Konto authentifizieren.

			Standardmäßig erfolgt die Authentifizierung über einen browserbasierten Ablauf.

			Alternativ können Sie mit %[1]stoken%[1]s direkt ein ausgestelltes Token angeben.

			Alternativ verwendet vulncheck das Authentifizierungstoken aus der Umgebungsvariable %[1]sVULNCHECK_API_TOKEN%[1]s.
			Diese Methode eignet sich am besten für den „headless“ Einsatz von vulncheck, etwa in der Automatisierung.
		`, "`"),
	AuthLoginExample: heredoc.Doc(`
			# Interaktive Authentifizierung starten
			$ vulncheck auth login

			# Bei vulncheck.com durch Übergabe eines Tokens authentifizieren
			$ vulncheck auth login token vulncheck_******************
	`),
	AuthLoginErrorCI: "Dieser Befehl ist interaktiv und kann nicht in einer CI-Umgebung ausgeführt werden, verwenden Sie stattdessen die Umgebungsvariable VULNCHECK_API_TOKEN",

	AuthLoginToken: "VulnCheck-Konto mit einem Authentifizierungstoken verbinden",
	AuthLoginWeb:   "Mit einem VulnCheck-Konto über einen Webbrowser anmelden",

	AuthLogoutShort:             "Aktuelles Authentifizierungstoken ungültig machen und entfernen",
	AuthLogoutTokenRemoved:      "Token ungültig gemacht und entfernt",
	AuthLogoutErrorFailed:       "Token konnte nicht entfernt werden",
	AuthLogoutErrorInvalidToken: "Token war ungültig, wird aus der Konfiguration entfernt",

	FlagSaveResults:      "Ergebnisse als Datei speichern",
	FlagOutputJson:       "Ergebnisse als JSON ausgeben",
	FlagSpecifyFile:      "Datei angeben, in der die Ergebnisse gespeichert werden",
	FlagSpecifySbomFile:  "Datei angeben, in der Ihr SBOM-Scan gespeichert wird",
	FlagSpecifySbomInput: "Vorhandene SBOM-Datei zum Scannen angeben, statt eine aus einem Ordner zu erstellen",
	FlagSpecifySbomOnly:  "Keinen Scan ausführen, nur eine SBOM-Datei erstellen",
	FlagIncludeCpes:      "CPEs einbeziehen und scannen",
	FlagListView:         "basic (Standard) oder full; full ergänzt die Beschreibung jedes Eintrags. Wird als view an die API übergeben",
	FlagEnrich:           "Generierte SBOM mit zusätzlichen Metadaten aus lokalen und Online-Quellen anreichern (z. B. proxy.golang.org, Maven Central, NPM, PyPI). Durch Kommas getrennte Bereiche; unterstützte Werte: all, golang, java, javascript, python. Mit vorangestelltem '-' ausschließen (z. B. all,-java). Standardmäßig deaktiviert; die Aktivierung verlängert die Laufzeit und erfordert Netzwerkzugriff. Nicht kombinierbar mit --offline oder --sbom-input-file.",
	SavingResultsStart:   "Ergebnisse werden in %s gespeichert",
	SavingResultsEnd:     "Ergebnisse in %s gespeichert",

	TokenShort: "Tokens verwalten",

	ListTokensShort: "Tokens auflisten",
	ListTokensFull:  "%d Tokens werden aufgelistet",
	BrowseTokens:    "%d Tokens werden durchsucht, ESC oder q zum Beenden, c zum Erstellen eines Tokens",

	BrowseTokensShort: "Tokens interaktiv durchsuchen",

	CreateTokenShort:         "Token erstellen",
	CreateTokenSuccess:       "Token %s erfolgreich erstellt: %s",
	CreateTokenLabelRequired: "Token-Bezeichnung fehlt oder ist ungültig",

	RemoveTokenShort:      "Token entfernen",
	RemoveTokenSuccess:    "Token %s erfolgreich entfernt",
	RemoveTokenIDRequired: "Token-ID fehlt oder ist ungültig",

	IndicesShort: "Indizes anzeigen",

	ListIndicesShort:  "Indizes auflisten",
	ListIndicesSearch: "%d Indizes werden aufgelistet, Suche nach \"%s\"",
	ListIndicesFull:   "%d Indizes werden aufgelistet",

	BrowseIndicesShort:  "Indizes durchsuchen",
	BrowseIndicesSearch: "%d Indizes werden aufgelistet, Suche nach \"%s\"",
	BrowseIndicesFull:   "%d Indizes werden aufgelistet",

	IndexShort:            "Einen Index durchsuchen oder auflisten",
	IndexListShort:        "Dokumente eines angegebenen Index auflisten",
	IndexBrowseShort:      "Dokumente eines Index interaktiv durchsuchen",
	IndexErrorRequired:    "Indexname ist erforderlich",
	IndexFlagFullResponse: "Vollständige Antwort ausgeben",

	AdvisoryShort:       "Advisories im CVE Record Format 5.2 abfragen (api /v4)",
	AdvisoryFeedsShort:  "Verfügbare Advisory-Feeds zum Filtern auflisten (GET /v4/advisory/list)",
	AdvisoryFeedsSearch: "%d Advisory-Feeds werden aufgelistet, Suche nach \"%s\"",
	AdvisoryFeedsFull:   "%d Advisory-Feeds werden aufgelistet",
	AdvisoryListShort:   "Advisory-Datensätze auflisten (GET /v4/advisory)",
	AdvisoryBrowseShort: "Advisory-Datensätze interaktiv durchsuchen (GET /v4/advisory)",
	AdvisoryFound:       "%d von %d Advisory-Datensätzen",

	NvdShort:            "NVD-API-2.0-kompatible Endpunkte abfragen (api /rest/json)",
	NvdCvesShort:        "CVEs durchsuchen (GET /rest/json/cves/2.0)",
	NvdCveHistoryShort:  "CVE-Änderungsverlauf durchsuchen (GET /rest/json/cvehistory/2.0)",
	NvdCpesShort:        "CPE-Wörterbuch durchsuchen (GET /rest/json/cpes/2.0)",
	NvdCpeMatchShort:    "CPE-Match-Kriterien durchsuchen (GET /rest/json/cpematch/2.0)",
	NvdSourceShort:      "Datenquellen auflisten (GET /rest/json/source/2.0)",
	NvdFound:            "%d von %d Ergebnissen",
	NvdNextCursor:       "Nächste Seite: --cursor %s",
	NvdFlagFullResponse: "Vollständige NVD-Antwort ausgeben, einschließlich totalResults und nextCursor",

	PackageIntelVulnerabilityPackagesShort: "Von einer CVE betroffene Pakete auflisten",
	PackageIntelVulnerabilityPackagesLong: heredoc.Doc(`
		Listet die Pakete auf, die eine CVE betrifft, über Distributionen und Sprach-Ökosysteme hinweg.

		Eine Zeile pro Paket mit den Angaben der CVE dazu: status, fixed_version,
		affected_range und remediations. Standardmäßig werden nur Zeilen mit affected und
		under_investigation aufgelistet; --status all listet alle Status auf.

		GET /package-intel/v1/vulnerabilities/{id}/packages. Erfordert die Berechtigung
		für Package Intelligence.
	`),
	PackageIntelFound:                   "%d Pakete",
	PackageIntelFoundAll:                "%d Pakete auf %d Seiten",
	PackageIntelNextCursor:              "Nächste Seite: --cursor %s",
	PackageIntelCoverage:                "Abdeckung: %d von %d Ökosystemen abgedeckt",
	PackageIntelNotCovered:              "Nicht abgedeckt: %s",
	PackageIntelFlagEcosystem:           "Nur diese Ökosysteme, nach Katalog-ID oder Alias (wiederholbar oder durch Kommas getrennt), z. B. maven,pypi,debian",
	PackageIntelFlagStatus:              "Aufzulistende Status, durch Kommas getrennt: affected, fixed, not_affected, under_investigation oder all (Standard affected,under_investigation)",
	PackageIntelFlagRelease:             "Distributions-Release, wie von GET /package-intel/v1/ecosystems/{eco} aufgeführt, z. B. 22.04, 9, leap-15.6 (nur Distributionen; passt nie auf eine Sprachzeile)",
	PackageIntelFlagBinary:              "Eine Zeile pro Binärpaket statt pro Quellpaket (nur Distributionen; Sprachzeilen bleiben unverändert)",
	PackageIntelFlagLimit:               "Zeilen pro Seite, 1 bis 1000 (API-Standard 100)",
	PackageIntelFlagCursor:              "Ab einem next_cursor-Wert fortfahren",
	PackageIntelFlagAll:                 "Automatisch über next_cursor paginieren und ein einziges zusammengeführtes data-Array ausgeben",
	PackageIntelFlagFullResponse:        "Vollständigen Antwort-Umschlag ausgeben, einschließlich _meta.coverage und next_cursor",
	PackageIntelHintRoleRequired:        "Ihrem Token fehlt die Berechtigung für Package Intelligence.",
	PackageIntelShort:                   "Package-Intelligence-Abfragen (api /package-intel/v1)",
	PackageIntelVulnerabilitiesShort:    "Package Intelligence nach Schwachstelle (api /package-intel/v1/vulnerabilities)",
	PackageIntelFlagEntitlements:        "Kostenpflichtige Kanäle, aus denen Sie installieren, durch Kommas getrennt, z. B. ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts; deren Korrekturen zählen für fixed_version",
	PackageIntelWalkStopped:             "Vorzeitig beendet: Die API hat einen Cursor wiederholt oder eine leere Seite gesendet; der Rest fehlt möglicherweise (next_cursor %s)",
	PackageIntelEcosystemsShort:         "Package-Intelligence-Katalog (api /package-intel/v1/ecosystems)",
	PackageIntelEcosystemsListShort:     "Die von Package Intelligence abgedeckten Ökosysteme auflisten",
	PackageIntelEcosystemsGetShort:      "Ein Ökosystem nach ID oder Alias anzeigen",
	PackageIntelEcosystemsPackagesShort: "Die gespeicherten Pakete eines Ökosystems seitenweise durchgehen",
	PackageIntelEcosystemsBackupShort:   "Den Datensatz eines Ökosystems herunterladen",
	PackageIntelEcosystemsBackupLong: heredoc.Doc(`
		Den Datensatz eines Ökosystems vollständig, mit allen Teilen, nach --dir
		herunterladen.

		Jeder Teil wird gegen den sha256 geprüft, den die API dafür angibt; ein Teil,
		der nicht übereinstimmt, lässt den Befehl fehlschlagen und eine bereits
		vorhandene Datei unverändert. --urls gibt die signierten Download-URLs aus,
		statt herunterzuladen.

		GET /package-intel/v1/ecosystems/{eco}/backup. Erfordert die Berechtigung für
		Package Intelligence.
	`),
	PackageIntelPackagesShort:    "Package Intelligence nach Paket (api /package-intel/v1/packages)",
	PackageIntelPackagesGetShort: "Eine Paketversion per purl oder Artefakt-Hash nachschlagen",
	PackageIntelPackagesGetLong: heredoc.Doc(`
		Eine Paketversion per purl oder per Prüfsumme eines Artefakts nachschlagen.
		Ein Argument, das mit pkg: beginnt, ist eine purl; alles andere ist ein Hash.

		Ein leeres Ergebnis ist nicht immer ein sauberes: Hat die API keinen Eintrag
		für die Version, meldet sie, dass die Antwort nicht entschieden ist, und
		dieser Befehl warnt. Standardmäßig werden nur Schwachstellen mit affected und
		under_investigation aufgelistet; --status all listet jeden Status auf.

		GET /package-intel/v1/packages. Erfordert die Berechtigung für Package
		Intelligence.
	`),
	PackageIntelPackagesBatchShort: "Viele Paketversionen per purl oder Artefakt-Hash nachschlagen",
	PackageIntelPackagesBatchLong: heredoc.Doc(`
		Viele Paketversionen auf einmal nachschlagen, aus Argumenten, --from-file
		oder stdin, eine pro Zeile. Eine Eingabe, die mit pkg: beginnt, ist eine purl;
		alles andere ist ein Hash. Pro Anfrage werden 100 purls oder 1.000 Hashes
		gesendet.

		Ausgegeben werden die gefundenen Einträge; die Anzahl der nicht gefundenen
		Eingaben geht nach stderr, und --full behält _meta.unmatched bei. Eine purl,
		die die API nicht lesen kann oder die außerhalb der abgedeckten Ökosysteme
		liegt, lässt ihre gesamte Anfrage fehlschlagen.

		POST /package-intel/v1/packages/batch. Erfordert die Berechtigung für Package
		Intelligence.
	`),
	PackageIntelFilesShort:    "Package Intelligence nach Datei (api /package-intel/v1/files)",
	PackageIntelFilesGetShort: "Verwundbare Dateien per Hash, Paket oder CVE nachschlagen",
	PackageIntelFilesGetLong: heredoc.Doc(`
		Verwundbare Dateien auf eine von drei Arten nachschlagen:

		  --hash   die Paketversionen, die diese Datei enthalten
		  --purl   jede verwundbare Datei in dieser Paketversion
		  --cve    jede Datei, die diese CVE belegt, seitenweise

		--cve zusammen mit --hash oder --purl behält nur die Treffer, die die CVE
		nennen. --cursor, --limit und --all gelten nur für --cve.

		GET /package-intel/v1/files. Erfordert die Berechtigung für Package
		Intelligence.
	`),
	PackageIntelFilesBatchShort:   "Viele Datei-Hashes nachschlagen, 1.000 pro Anfrage",
	PackageIntelStatusShort:       "Den Zustand von Package Intelligence und jedes Datensatzes anzeigen",
	PackageIntelOpenAPIShort:      "Das OpenAPI-Dokument von Package Intelligence ausgeben",
	PackageIntelEcosystemsFound:   "%d Ökosysteme",
	PackageIntelVersionsFound:     "%d Paketversionen",
	PackageIntelFilesFound:        "%d Dateien",
	PackageIntelFilesFoundAll:     "%d Dateien auf %d Seiten",
	PackageIntelMatch:             "Treffer: %s",
	PackageIntelUndetermined:      "Unbestimmt, niemals sauber: %s",
	PackageIntelBatchSkipped:      "Nicht gesendet, %d purls, deren Typ kein Ökosystem abdeckt (als nicht gefunden gezählt): %s",
	PackageIntelBatchUndetermined: "%s: unbestimmt, niemals sauber: %s",
	PackageIntelBackupDownloaded:  "%d Dateien nach %s heruntergeladen; ein Teil ohne sha256 wurde nicht geprüft",
	PackageIntelUndecided:         "Nicht entschieden (match: %s): Kein Eintrag gibt für diese Version Auskunft, ein leeres Ergebnis bedeutet also nicht, dass sie sauber ist",
	PackageIntelReputation:        "%[1]s wird von %[3]s als %[2]s eingestuft",
	PackageIntelBatchMatched:      "%d von %d Eingaben gefunden",
	PackageIntelBatchUnmatched:    "%d Eingaben nicht gefunden; --full listet sie in _meta.unmatched auf",
	PackageIntelStatusNotOK:       "Package Intelligence ist %s: %s",
	PackageIntelBackupInfo:        "Backup von %s: %d Dateien, erstellt am %s",
	PackageIntelBackupFile:        "%s wird heruntergeladen",
	PackageIntelBackupNoSHA256:    "%s: Die API hat keinen sha256 angegeben, daher wurde nicht geprüft",
	PackageIntelBackupComplete:    "%d Dateien nach %s heruntergeladen und geprüft",
	PackageIntelFlagKind:          "Nur diese Art: language oder os",
	PackageIntelFlagName:          "Nur Pakete mit diesem Namen",
	PackageIntelFlagNamespace:     "Nur Pakete in diesem Namensraum",
	PackageIntelFlagBrowseCVE:     "Nur Pakete, die von einer CVE betroffen sind, z. B. CVE-2021-44228",
	PackageIntelFlagArch:          "Distro-Architektur, z. B. amd64, x86_64 (nur Distros)",
	PackageIntelFlagUpdatedSince:  "Nur Pakete, die seit diesem RFC-3339-Zeitpunkt aktualisiert wurden, z. B. 2026-12-01T00:00:00Z",
	PackageIntelFlagAlgorithm:     "Hash-Algorithmus, wenn die Länge mehrdeutig ist: md5, sha1, sha256, sha512 oder blake2b-256",
	PackageIntelFlagPackageType:   "source oder binary (nur Distros)",
	PackageIntelFlagFromFile:      "Eingaben aus einer Datei lesen, eine pro Zeile (#-Kommentare und Leerzeilen werden übersprungen)",
	PackageIntelFlagHash:          "SHA-1, Git-Blob-SHA-1 oder SHA-256 einer Datei",
	PackageIntelFlagPurl:          "Die purl einer Paketversion",
	PackageIntelFlagFilesCVE:      "Eine CVE-ID, z. B. CVE-2021-44228",
	PackageIntelFlagFileEcosystem: "Nur Treffer in diesem Ökosystem",
	PackageIntelFlagTier:          "Evidenzstufen, durch Kommas getrennt: fix-commit, distro-patch, version-diff, whole-release oder all (Standard fix-commit,distro-patch)",
	PackageIntelFlagDir:           "Verzeichnis, in das heruntergeladen wird",
	PackageIntelFlagURLs:          "Die signierten Download-URLs ausgeben, statt herunterzuladen",

	BackupShort: "Ein Massenarchiv abrufen oder herunterladen",
	BackupLong: heredoc.Doc(`
		Ein Massenarchiv abrufen oder herunterladen.

		  backup url|download <index>           v3, die nativen Datensätze des Index
		  backup advisory url|download <feed>   v4, CVE-5.2-Datensätze, einer pro CVE
	`),
	BackupListShort:     "Indizes auflisten, für die ein Backup verfügbar ist",
	BackupListFull:      "%d Backups werden aufgelistet",
	BackupUrlShort:      "Temporäre signierte URL des Backups eines Index abrufen",
	BackupDownloadShort: "Backup eines Index herunterladen",

	BackupDownloadInfo:     "Backup von %s wird heruntergeladen, erstellt am %s",
	BackupDownloadProgress: "Backup wird als %s heruntergeladen",
	BackupDownloadComplete: "Backup erfolgreich heruntergeladen",

	BackupAdvisoryShort:         "Backup eines v4-Advisory-Feeds herunterladen",
	BackupAdvisoryOverwrite:     "%s hat keinen Zeitstempel im Namen; ein erneuter Download ersetzt die Datei",
	BackupAdvisoryListShort:     "Advisory-Feeds auflisten, für die ein Backup verfügbar ist (GET /v4/backup)",
	BackupAdvisoryListFull:      "%d Advisory-Feed-Backups werden aufgelistet",
	BackupAdvisoryUrlShort:      "Temporäre signierte URL eines Advisory-Feed-Backups abrufen (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadShort: "Advisory-Feed-Backup herunterladen (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadInfo:  "Advisory-Feed-Backup von %s wird heruntergeladen",
	BackupAdvisoryErrorRequired: "Feed-Name ist erforderlich",
	BackupAdvisoryUnavailable:   "für den Feed '%s' ist derzeit kein Backup verfügbar",

	CpeShort:               "Zugehörige CVEs zu einer angegebenen CPE nachschlagen",
	CpeExample:             "vulncheck cpe \"%s\"",
	CpeNoCves:              "Keine CVEs für CPE %s gefunden",
	CpeCvesFound:           "%d CVEs für CPE %s gefunden",
	CpeErrorSchemeRequired: "CPE-Schema ist erforderlich",

	PurlShort:               "CVEs oder Schwachstellen zu einer angegebenen PURL nachschlagen",
	PurlExample:             "vulncheck purl \"%s\"",
	PurlErrorSchemeRequired: "PURL-Schema ist erforderlich",

	PurlNoVulns:    "Keine Schwachstellen für PURL %s gefunden",
	PurlVulnFound:  "1 Schwachstelle für PURL %s gefunden",
	PurlVulnsFound: "%d Schwachstellen für PURL %s gefunden",
	PurlMalicious:  "PURL %s ist als bösartig markiert (Quelle: %s)",

	RuleShort:                 "Eine angegebene Regel für Initial Access Intelligence nachschlagen",
	RuleErrorRequired:         "Regelname ist erforderlich",
	RuleExample:               "vulncheck rule \"%s\" \nvulncheck rule \"%s\"",
	RuleErrorRuleNameRequired: "Regelname ist erforderlich",

	TagShort:                "IP-Intelligence-Tags auflisten",
	TagExample:              "vulncheck tag \"%s\"",
	TagErrorTagNameRequired: "Tag-Name ist erforderlich",

	PdnsShort:                 "Protective-DNS-Einträge von IP Intelligence auflisten",
	PdnsExample:               "vulncheck pdns \"%s\"",
	PdnsErrorListNameRequired: "Listenname ist erforderlich",

	ScanShort:                   "Ein Verzeichnis auf Schwachstellen scannen",
	ScanExample:                 "vulncheck scan /path/to/directory",
	ScanSbomStart:               "SBOM wird generiert",
	ScanSbomLoad:                "SBOM-Datei %s wird geladen",
	ScanSbomEnd:                 "SBOM erstellt",
	ScanSbomLoaded:              "SBOM-Datei geladen",
	ScanExtractPurlStart:        "PURLs werden extrahiert",
	ScanExtractPurlEnd:          "%d PURLs extrahiert",
	ScanScanPurlStart:           "PURLs werden gescannt",
	ScanScanPurlStartOffline:    "[OFFLINE] PURLs werden gescannt",
	ScanScanPurlProgress:        "PURLs werden gescannt [%d/%d]",
	ScanScanPurlProgressOffline: "[OFFLINE] PURLs werden gescannt [%d/%d]",
	ScanScanPurlEnd:             "PURLs gescannt: %d Schwachstellen in %d Paketen gefunden",
	ScanScanPurlEndPartial:      "PURLs gescannt: %d Schwachstellen in %d von %d Paketen gefunden",
	ScanUnprocessed:             "%d von %d Komponenten konnten nicht bewertet werden und sind oben nicht mitgezählt:",
	ScanUnprocessedMore:         "  ...und %d weitere (die vollständige Liste finden Sie in der Scan-Ausgabedatei)",
	ScanMalicious:               "Als bösartig markierte Komponenten (%d):",
	ScanScanPurlEndOffline:      "[OFFLINE] PURLs gescannt: %d Schwachstellen in %d Paketen gefunden",

	ScanScanCpeStartOffline:    "[OFFLINE] CPEs werden gescannt",
	ScanScanCpeProgressOffline: "[OFFLINE] CPEs werden gescannt [%d/%d]",
	ScanScanCpeEndOffline:      "[OFFLINE] CPEs gescannt: %d Schwachstellen in %d CPEs gefunden",

	ScanExtractCpeStart: "CPEs werden extrahiert",
	ScanExtractCpeEnd:   "%d CPEs extrahiert",

	ScanVulnMetaStart: "Schwachstellen-Metadaten werden abgerufen",
	ScanVulnMetaEnd:   "Schwachstellen-Metadaten abgerufen",

	ScanVulnOfflineMetaStart: "[OFFLINE] Schwachstellen-Metadaten werden abgerufen",
	ScanVulnOfflineMetaEnd:   "[OFFLINE] Schwachstellen-Metadaten abgerufen",

	ScanVulnOfflineMetaUnavailable: "CVSS-Scores, KEV-Status und Beschreibungen sind nicht verfügbar, weil der Index vulncheck-nvd2 nicht zwischengespeichert ist. Führen Sie aus: vulncheck offline sync --add vulncheck-nvd2",

	ScanNoCvesFound:            "Keine Schwachstellen in %d Paketen gefunden",
	ScanBenchmark:              "Scan in %s abgeschlossen",
	ScanErrorDirectoryRequired: "Fehler: Verzeichnis ist erforderlich",

	UpgradeShort: "vulncheck CLI auf die neueste Version aktualisieren",
	UpgradeLong: heredoc.Doc(`
			vulncheck CLI auf die neueste Version aktualisieren, indem die passende Binärdatei
			für Ihre Plattform aus den GitHub-Releases heruntergeladen und installiert wird.
		`),

	UpgradeLatestShort: "Auf die neueste Version aktualisieren",
	UpgradeLatestLong:  "Auf die neueste Version der CLI aktualisieren.",

	UpgradeStatusShort: "Aktualisierungsstatus prüfen",
	UpgradeStatusLong:  "Prüfen, ob eine neue Version der CLI verfügbar ist.",

	ErrorUnauthorized: "Fehler: Nicht autorisiert. Versuchen Sie, sich zu authentifizieren mit: vulncheck auth login",
	ErrorNoToken:      "Kein Token gefunden. Führen Sie `vulncheck auth login` aus, um sich zu authentifizieren, oder setzen Sie die Umgebungsvariable `VULNCHECK_API_TOKEN`.",

	OfflineStatusShort: "Status der Offline-Datenbank prüfen",
	OfflineStatusLong:  "Status der Offline-Datenbank prüfen",

	HelpUsage:                    "Verwendung:",
	HelpAliases:                  "Aliase:",
	HelpExamples:                 "Beispiele:",
	HelpAvailableCommands:        "Verfügbare Befehle:",
	HelpAdditionalCommands:       "Weitere Befehle:",
	HelpFlags:                    "Flags:",
	HelpGlobalFlags:              "Globale Flags:",
	HelpAdditionalTopics:         "Weitere Hilfethemen:",
	HelpMoreInfo:                 "Verwenden Sie \"%s\", um mehr über einen Befehl zu erfahren.",
	HelpCommandShort:             "Hilfe zu einem beliebigen Befehl",
	HelpCommandLong:              "Help zeigt die Hilfe zu jedem Befehl der Anwendung an.\nGeben Sie %[1]s help [path to command] ein, um alle Details zu sehen.",
	CompletionShort:              "Skript zur automatischen Vervollständigung für die angegebene Shell erzeugen",
	CompletionLong:               "Erzeugt das Skript zur automatischen Vervollständigung von %[1]s für die angegebene Shell.\nWie Sie das erzeugte Skript verwenden, steht in der Hilfe des jeweiligen Unterbefehls.\n",
	CompletionShellShort:         "Skript zur automatischen Vervollständigung für %s erzeugen",
	CompletionFlagNoDescriptions: "Beschreibungen in der Vervollständigung deaktivieren",
	CompletionBashLong:           "Erzeugt das Skript zur automatischen Vervollständigung für die Bash.\n\nDas Skript benötigt das Paket 'bash-completion'.\nFalls es noch nicht installiert ist, installieren Sie es über den Paketmanager Ihres Betriebssystems.\n\nSo laden Sie die Vervollständigung in der aktuellen Shell-Sitzung:\n\n\tsource <(%[1]s completion bash)\n\nSo laden Sie die Vervollständigung in jeder neuen Sitzung (einmalig ausführen):\n\n#### Linux:\n\n\t%[1]s completion bash > /etc/bash_completion.d/%[1]s\n\n#### macOS:\n\n\t%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s\n\nStarten Sie eine neue Shell, damit die Einrichtung wirksam wird.\n",
	CompletionZshLong:            "Erzeugt das Skript zur automatischen Vervollständigung für die zsh.\n\nFalls die Shell-Vervollständigung in Ihrer Umgebung noch nicht aktiviert ist,\nmüssen Sie sie aktivieren. Führen Sie dazu einmalig Folgendes aus:\n\n\techo \"autoload -U compinit; compinit\" >> ~/.zshrc\n\nSo laden Sie die Vervollständigung in der aktuellen Shell-Sitzung:\n\n\tsource <(%[1]s completion zsh)\n\nSo laden Sie die Vervollständigung in jeder neuen Sitzung (einmalig ausführen):\n\n#### Linux:\n\n\t%[1]s completion zsh > \"${fpath[1]}/_%[1]s\"\n\n#### macOS:\n\n\t%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s\n\nStarten Sie eine neue Shell, damit die Einrichtung wirksam wird.\n",
	CompletionFishLong:           "Erzeugt das Skript zur automatischen Vervollständigung für die fish-Shell.\n\nSo laden Sie die Vervollständigung in der aktuellen Shell-Sitzung:\n\n\t%[1]s completion fish | source\n\nSo laden Sie die Vervollständigung in jeder neuen Sitzung (einmalig ausführen):\n\n\t%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish\n\nStarten Sie eine neue Shell, damit die Einrichtung wirksam wird.\n",
	CompletionPowershellLong:     "Erzeugt das Skript zur automatischen Vervollständigung für PowerShell.\n\nSo laden Sie die Vervollständigung in der aktuellen Shell-Sitzung:\n\n\t%[1]s completion powershell | Out-String | Invoke-Expression\n\nUm die Vervollständigung in jeder neuen Sitzung zu laden, fügen Sie die Ausgabe des obigen\nBefehls Ihrem PowerShell-Profil hinzu.\n",

	// Advisory query flags and validation.
	AdvisoryFlagFeed:            "Nach Name des Advisory-Feeds filtern (siehe 'vulncheck advisory feeds')",
	AdvisoryFlagCve:             "Nach CVE-ID filtern, z. B. CVE-2019-12255",
	AdvisoryFlagVendor:          "Nach Herstellername filtern",
	AdvisoryFlagProduct:         "Nach Produktname filtern",
	AdvisoryFlagPlatform:        "Nach Betriebssystem oder Plattform filtern",
	AdvisoryFlagVersion:         "Nach Produktversion filtern (semver-fähig)",
	AdvisoryFlagCpe:             "Nach CPE filtern",
	AdvisoryFlagPurl:            "Nach Paket-URL filtern",
	AdvisoryFlagPackageName:     "Nach Paketname filtern",
	AdvisoryFlagReferenceURL:    "Nach Referenz-URL filtern",
	AdvisoryFlagReferenceTag:    "Nach Referenz-Tag filtern",
	AdvisoryFlagDescriptionLang: "Nach Sprache der Beschreibung filtern",
	AdvisoryFlagUpdatedAfter:    "Aktualisiert nach einem RFC3339-Datum oder Datumsausdruck, z. B. now-30d",
	AdvisoryFlagUpdatedBefore:   "Aktualisiert vor einem RFC3339-Datum oder Datumsausdruck",
	AdvisoryFlagLimit:           "Datensätze pro Seite (max. %d, Standard %d); wird bei --all ignoriert",
	AdvisoryFlagPage:            "Seitennummer; Seite x Limit darf 10000 nicht überschreiten",
	AdvisoryFlagCursor:          "An einem von --full ausgegebenen next_cursor-Wert fortsetzen; ohne --all der einzige Weg über das Ergebnisfenster hinaus",
	AdvisoryFlagStartCursor:     "Cursor-Paginierung beginnen, damit --full einen next_cursor zum Fortsetzen meldet",
	AdvisoryFlagAll:             "Per Cursor mit maximaler Seitengröße (%d) automatisch paginieren und alle passenden Datensätze ausgeben; nicht mit --page kombinierbar",
	AdvisoryFlagFull:            "Den vollständigen Antwort-Umschlag einschließlich _meta ausgeben",
	AdvisoryAllWithPage:         "--all kann nicht mit --page kombiniert werden; --all durchläuft per Cursor alle Seiten",
	AdvisoryAllWithCursor:       "--all kann nicht mit --cursor oder --start-cursor kombiniert werden; es steuert die Cursor-Paginierung selbst",
	AdvisoryAllWithLimit:        "--all kann nicht mit --limit %d kombiniert werden; es arbeitet immer mit der maximalen Seitengröße von %d",
	FeedNotFound:                "Advisory-Feed '%s' existiert nicht",
	FeedNotFoundSuggest:         "Advisory-Feed '%s' existiert nicht; meinten Sie: %s",
	FeedNotFoundPrompt:          "Advisory-Feed '%s' existiert nicht. Meinten Sie einen der folgenden?",
	IndexNotFound:               "Index '%s' existiert nicht",
	IndexNotFoundSuggest:        "Index '%s' existiert nicht; meinten Sie: %s",
	IndexNotFoundPrompt:         "Index '%s' existiert nicht. Meinten Sie einen der folgenden?",
	IndexNameRequired:           "Indexname ist erforderlich",
	IndexInvalidFlagValue:       "ungültiger Wert für --%s: %v",
	IndexFlagAll:                "Per next_cursor automatisch paginieren und ein einziges zusammengeführtes data-Array ausgeben",

	// Labels for key/value output (r.Stat).
	StatPagesWalked:     "Durchlaufene Seiten",
	StatPageSize:        "Seitengröße",
	StatPage:            "Seite",
	StatPageOf:          "%d von %d",
	StatLimit:           "Limit",
	StatNextCursor:      "Nächster Cursor",
	StatResultsFound:    "Gefundene Ergebnisse",
	StatResultsFiltered: "Gefunden/gefiltert",
	StatSearchDuration:  "Suchdauer",
	StatSeconds:         "%.2f Sekunden",
	StatVulnsFound:      "Gefundene Schwachstellen",
	StatTokenSource:     "Token-Quelle",
	StatFeed:            "Feed",
	StatCorpus:          "Korpus",
	StatFormat:          "Format",
	StatExpires:         "Läuft ab",
	StatFilename:        "Dateiname",
	StatDateAdded:       "Hinzugefügt am",

	// Batch lookups and lookup flags.
	BatchRequiresJSON: "Stapelabfragen für %s erfordern die Ausgabe mit --json",
	FlagFromFileCPE:   "CPEs aus einer Datei lesen, eine pro Zeile (#-Kommentare und Leerzeilen werden übersprungen)",
	FlagFromFilePURL:  "PURLs aus einer Datei lesen, eine pro Zeile (#-Kommentare und Leerzeilen werden übersprungen)",
	FlagFromFileList:  "Listennamen aus einer Datei lesen, einen pro Zeile",
	FlagFromFileTag:   "Tag-Namen aus einer Datei lesen, einen pro Zeile",
	RuleResults:       "Ergebnisse",
	RuleFlagTable:     "Als Tabelle ausgeben",

	// NVD flags.
	NvdFlagResultsPerPage:    "Ergebnisse pro Seite (das Maximum des Endpunkts ist auch sein Standardwert)",
	NvdFlagStartIndex:        "Nullbasierter Offset des ersten Ergebnisses",
	NvdFlagCursor:            "Cursor-Paginierung: \"\" für die erste Seite übergeben, danach jeweils den nextCursor der Antwort (siehe --full)",
	NvdFlagLastModStart:      "Zuletzt geändert am oder nach, ISO-8601. Erfordert --last-mod-end-date",
	NvdFlagLastModEnd:        "Zuletzt geändert am oder vor, ISO-8601. Erfordert --last-mod-start-date",
	NvdFlagCveID:             "Eine einzelne CVE-ID, z. B. CVE-2021-44228",
	NvdFlagCveIDs:            "Kommagetrennte CVE-IDs",
	NvdFlagCpeName:           "Ein vollständiger CPE-2.3-Name; CVEs, deren Konfigurationen darauf passen",
	NvdFlagIsVulnerable:      "Nur CVEs, bei denen --cpe-name als verwundbar markiert ist",
	NvdFlagVirtualMatch:      "Ein CPE-2.3-Name oder -Präfix, der mit Konfigurationskriterien abgeglichen wird",
	NvdFlagVersionStart:      "Untere Versionsgrenze; erfordert --virtual-match-string und --version-start-type",
	NvdFlagVersionEnd:        "Obere Versionsgrenze; erfordert --virtual-match-string und --version-end-type",
	NvdFlagBoundType:         "including oder excluding",
	NvdFlagVulnStatuses:      "Kommagetrennte vulnStatus-Werte, z. B. Analyzed,Modified",
	NvdFlagCveTag:            "disputed, unsupported-when-assigned oder exclusively-hosted-service",
	NvdFlagNoRejected:        "Abgelehnte CVEs ausschließen",
	NvdFlagHasKev:            "Nur CVEs im CISA-KEV-Katalog",
	NvdFlagVcVulnerableCPEs:  "Die flache vcVulnerableCPEs-Liste von VulnCheck in jeden Datensatz aufnehmen",
	NvdFlagPubStart:          "Veröffentlicht am oder nach, ISO-8601. Erfordert --pub-end-date",
	NvdFlagPubEnd:            "Veröffentlicht am oder vor, ISO-8601. Erfordert --pub-start-date",
	NvdFlagSourceIdentifier:  "Nur CVEs aus dieser Quelle, z. B. cve@mitre.org",
	NvdFlagHistoryCveID:      "Nur Änderungen an dieser CVE",
	NvdFlagEventName:         "Nur Änderungen dieses Typs, z. B. \"CVE Modified\"",
	NvdFlagChangeStart:       "Geändert am oder nach, ISO-8601. Erfordert --change-end-date",
	NvdFlagChangeEnd:         "Geändert am oder vor, ISO-8601. Erfordert --change-start-date",
	NvdFlagCpeNameID:         "Ein einzelner Wörterbucheintrag anhand seiner NVD-UUID",
	NvdFlagCpeMatchString:    "Ein CPE-2.3-Name oder -Präfix, z. B. cpe:2.3:a:apache:log4j",
	NvdFlagMatchCriteriaCpes: "Die CPE-Namen, zu denen diese Match-Criteria-UUID aufgelöst wird",
	NvdFlagCpeMatchCveID:     "Die Match-Criteria in den Konfigurationen dieser CVE",
	NvdFlagMatchCriteriaID:   "Ein einzelnes Match-Criteria anhand seiner NVD-UUID",
	NvdFlagSourceOnly:        "Nur die Quelle mit dieser Kennung, z. B. cve@mitre.org",

	// Offline lookups and sync.
	OfflineIndexRequired:     "Index %s wird benötigt, um fortzufahren",
	OfflineSearching:         "Index %s wird durchsucht, zuletzt aktualisiert am %s",
	OfflinePurlUnsupportedOS: "Offline-PURL-Abfragen werden für dieses Betriebssystem noch nicht unterstützt – bitte wenden Sie sich an support@vulncheck.com",
	IpintelTimeframeRequired: "erfordert ein Zeitraum-Argument: den Zeitraum (3d, 10d oder 30d)",
	IpintelTimeframeInvalid:  "ungültiger Zeitraum: %s. Erlaubt ist einer von %v",
	IpintelFilterRequired:    "erfordert mindestens ein Filter-Flag",
	IpintelNotCached:         "Index ipintel-%s wird für diesen Befehl benötigt und ist nicht im Cache",
	IpintelResultLine:        "%2d. IP: %-15s Land: %-15s ASN: %-10s ID: %s",
	SyncUnexpectedArg:        "unerwartetes Argument %q; verwenden Sie --add %s, um diesen Index zu synchronisieren",
	SyncPurged:               "Alle zwischengespeicherten Indizes wurden gelöscht.",
	SyncNothing:              "keine Indizes zum Synchronisieren; übergeben Sie --add <name> (wiederholbar), --remove <name> oder --purge",
	SyncSelect:               "Zu synchronisierende Indizes auswählen",
	SyncCompleted:            "Synchronisierung abgeschlossen in: %s",
	SyncNotCached:            "Index %s wird benötigt und ist noch nicht im Cache; führen Sie zuerst `vulncheck offline sync --add %s` aus",
	SyncPrompt:               "Index %s wird benötigt und ist noch nicht im Cache. Möchten Sie ihn herunterladen?",
	PackagesExpectOneCVE:     "eine CVE-ID erwartet, %d erhalten",

	// Authentication.
	LoginInvalidChoice:       "Ungültige Auswahl",
	LoginTokenPrompt:         "Geben Sie Ihr Authentifizierungstoken ein",
	LoginTokenVerifyFailed:   "Token-Überprüfung fehlgeschlagen: %v",
	LoginTokenInvalid:        "Ungültiges Token angegeben",
	LoginWebUnavailable:      "diese Methode ist nicht verfügbar, versuchen Sie vulncheck auth login token",
	LoginWebLaunching:        "console.vulncheck.com wird in Ihrem Browser geöffnet...",
	LoginWebAwaiting:         " Warten auf Bestätigung...",
	LoginWebDenied:           "Anfrage abgelehnt",
	LoginEnvSet:              "%s ist gesetzt, daher authentifiziert sich die CLI bereits damit und `auth login` hätte keine Wirkung",
	LoginEnvSetShadowedHint:  "in Ihrer Konfigurationsdatei ist bereits ein anderes Token gespeichert. Um es zu verwenden, %s, oder verwenden Sie das Umgebungstoken weiterhin unverändert.",
	LoginEnvSetHint:          "nichts zu tun, wenn das das gewünschte Token ist. Um stattdessen andere Anmeldedaten in der Konfigurationsdatei zu speichern, %s – und zwar zuerst.",
	LoginSelectMethod:        "Authentifizierungsmethode auswählen",
	LoginMethodWeb:           "Mit einem Webbrowser anmelden (funktioniert nicht mit Safari)",
	LoginMethodToken:         "Ein Authentifizierungstoken einfügen",
	LoginSelectFailed:        "Authentifizierungsmethode konnte nicht ausgewählt werden: %v",
	LoginExistingToken:       "Sie haben derzeit ein Token gespeichert. Möchten Sie es zuerst ungültig machen?",
	Yes:                      "Ja",
	No:                       "Nein",
	LoginRemoveFailed:        "Token konnte nicht aus der Konfiguration entfernt werden",
	LoginTokenRemovedInvalid: "Token war ungültig, wird aus der Konfiguration entfernt",
	LoginTokenInvalidated:    "Token erfolgreich ungültig gemacht",
	LoginVerifying:           " Token wird überprüft...",
	LoginVerifiedEnv:         "Verifiziert als %s (%s) mit dem Token aus %s; Konfigurationsdatei nicht geändert",
	LoginSaveFailed:          "Token konnte nicht gespeichert werden: %v",
	LoginAuthenticated:       "Authentifiziert als %s (%s)",
	LogoutEnvSet:             "%s ist gesetzt; `auth logout` kann keine Umgebungsvariable zurücksetzen",
	LogoutEnvSetShadowedHint: "um das in Ihrer Konfigurationsdatei gespeicherte Token zu widerrufen und zu entfernen, %s und führen Sie dann `vulncheck auth logout` erneut aus.",
	LogoutEnvSetHint:         "um es nicht mehr zu verwenden, %s; widerrufen Sie es mit `vulncheck token remove <id>`, wenn es nicht mehr funktionieren soll.",
	AuthStatusEnvVar:         "Umgebungsvariable %s",
	AuthStatusConfigFile:     "Konfigurationsdatei",
	AuthStatusTokenRejected:  "Token vom Server abgelehnt",
	AuthStatusOverriding:     "%s überschreibt ein anderes Token, das in Ihrer Konfigurationsdatei gespeichert ist.",
	UnsetHintOne:             "entfernen Sie %s aus Ihrer Umgebung",
	UnsetHintMany:            "entfernen Sie %s und %s aus Ihrer Umgebung",
	AuthHintShadowed:         "das verwendete Token stammt aus %s und überschreibt das andere Token in Ihrer Konfigurationsdatei. Um das gespeicherte zu verwenden, %s.",
	AuthHintEnvNotConfig:     "das verwendete Token stammt aus %s, nicht aus Ihrer Konfigurationsdatei.",
	AuthHintEnv:              "das verwendete Token stammt aus %s.",
	HintLabel:                "Hinweis: %s\n",
	AuthHelpGitHubActions:    "vulncheck: Um die VulnCheck CLI in einem GitHub-Actions-Workflow zu verwenden, setzen Sie die Umgebungsvariable VULNCHECK_API_TOKEN. Beispiel:\n  env:\n    VULNCHECK_API_TOKEN: ${{ secrets.VULNCHECK_API_TOKEN }}\nSetzen Sie den Namen Ihres eigenen Secrets ein; vulncheck-oss/action verwendet VC_TOKEN, was ebenfalls weiterhin akzeptiert wird.\nBeachten Sie, dass ein nicht vorhandenes Secret zu einer leeren Zeichenfolge expandiert, die hier als gar kein Token gilt.\n",
	AuthHelpCI:               "vulncheck: Um die VulnCheck CLI in der Automatisierung zu verwenden, setzen Sie die Umgebungsvariable VULNCHECK_API_TOKEN.\n",
	AuthHelpDefault:          "Um mit der VulnCheck CLI zu beginnen, führen Sie bitte aus: vulncheck auth login\nAlternativ können Sie die Umgebungsvariable VULNCHECK_API_TOKEN mit einem VulnCheck-Token belegen, das Sie im VulnCheck-Portal unter https://console.vulncheck.com/token erhalten.\n",

	// Error messages the classifier gives API and network failures.
	ErrCancelled:         "abgebrochen",
	ErrUnauthorizedToken: "nicht autorisiert: Token fehlt oder ist ungültig",
	ErrPaymentRequired:   "Zahlung erforderlich: dieser Endpunkt ist nicht in Ihrem Abonnement enthalten",
	ErrForbidden:         "verboten: dem Token fehlt die Berechtigung für diese Ressource",
	ErrNotFound:          "nicht gefunden",
	ErrRateLimited:       "Ratenlimit überschritten; bitte versuchen Sie es später erneut",
	ErrNetwork:           "Netzwerkfehler: %s",
	ErrRequestFailed:     "Anfrage fehlgeschlagen: %s",
	ErrDNS:               "DNS-Auflösung fehlgeschlagen: %s",

	// Scan.
	ScanEnrichWithInput: "--enrich hat keine Wirkung, wenn ein fertiges SBOM über --sbom-input-file gelesen wird",
	ScanEnrichOffline:   "--enrich erfordert Netzwerkzugriff und kann nicht mit --offline kombiniert werden",
	ScanLoadingSbom:     "SBOM wird aus %s geladen",
	ScanLoadedSbom:      "SBOM aus %s geladen",
	ScanCpeOnlineSoon:   "CPE-Extraktion/-Scan im Online-Modus folgt in Kürze",
	ScanSavingSbom:      "SBOM wird in %s gespeichert",
	ScanSbomSaved:       "SBOM in %s gespeichert",
	ScanSavingResults:   "Ergebnisse werden in %s gespeichert",
	ScanResultsSaved:    "Ergebnisse in %s gespeichert",
	ScanSbomOnlyDone:    "SBOM-Erstellung erfolgreich abgeschlossen",
	ScanFlagOffline:     "Offline-Modus zum Finden von CVEs verwenden – erfordert zwischengespeicherte Indizes",
	ScanFlagOfflineMeta: "Mit dem Offline-Modus verwenden, um CVE-Metadaten zu ergänzen – erfordert den zwischengespeicherten Index vulncheck-nvd2",
	ScanFlagWarnOnIndex: "Wenn ein Index lokal nicht vorhanden ist, eine Warnung anzeigen statt abzubrechen",
	ScanFlagDisableUI:   "Interaktive UI-Elemente deaktivieren (Fortschrittsbalken, Spinner)",

	// Tokens.
	TokenFlagAllowStdout:    "Das neu erstellte Token in die JSON-Ausgabe auf stdout aufnehmen. Standardmäßig aus: Das Token wird in einer eigenen Zeile auf stderr ausgegeben, sodass eine Umleitung mit `> file.json` das Geheimnis nie enthält.",
	TokenFlagLimit:          "Seitengröße; 0 verwendet den Serverstandard",
	TokenFlagPage:           "Seitennummer ab 1; 0 beginnt bei der ersten Seite",
	TokenFlagAll:            "Automatisch durch alle Seiten paginieren und eine zusammengeführte Liste ausgeben",
	TokenBrowseNeedsTTY:     "token browse erfordert ein interaktives Terminal; verwenden Sie stattdessen `vulncheck token list --json`",
	TokenNotFound:           "ausgewähltes Token nicht gefunden",
	TokenLabelPrompt:        "Geben Sie eine Bezeichnung für das neue Token ein",
	TokenCreated:            "Token erstellt",
	TokenCopyNow:            "Ihr neues Token (kopieren Sie es jetzt, es wird nicht erneut angezeigt):",
	PressEnter:              "Drücken Sie die Eingabetaste, um fortzufahren...",
	TokenDetails:            "Token-Details",
	LabelSource:             "Quelle:",
	LabelLocation:           "Standort:",
	LabelLastActivity:       "Letzte Aktivität:",
	TokenChooseAction:       "Aktion auswählen",
	TokenActionBack:         "Zurück zur Token-Liste",
	TokenActionDelete:       "Token löschen",
	TokenActionQuit:         "Beenden",
	TokenInvalidAction:      "ungültige Aktion",
	TokenDeleteConfirm:      "Möchten Sie das Token %s wirklich löschen?",
	TokenDeleteIrreversible: "Diese Aktion kann nicht rückgängig gemacht werden.",

	// Upgrade.
	UpgradeFlagForce:              "Upgrade erzwingen, auch wenn bereits die neueste Version installiert ist",
	UpgradeFlagVersion:            "Auf eine bestimmte Version upgraden (z. B. 1.0.0)",
	UpgradeFetchLatestFailed:      "neuestes Release konnte nicht abgerufen werden: %v",
	UpgradeFetchVersionFailed:     "Release für Version %s konnte nicht abgerufen werden: %v",
	UpgradeInvalidCurrent:         "ungültige aktuelle Version: %v",
	UpgradeInvalidLatest:          "ungültige neueste Version: %v",
	UpgradePlatformAssetFailed:    "Plattform-Asset konnte nicht bestimmt werden: %v",
	UpgradeAssetNotFound:          "Asset %s in Release %s nicht gefunden",
	UpgradeInstallFailed:          "Herunterladen und Installieren fehlgeschlagen: %v",
	UpgradeFromDev:                "🔄 Upgrade vom Entwicklungs-Build auf %s...\n",
	UpgradeFromTo:                 "🔄 Upgrade von %s auf %s...\n",
	UpgradeForceFromDev:           "🔄 Erzwungenes Upgrade vom Entwicklungs-Build auf %s...\n",
	UpgradeForceFromTo:            "🔄 Erzwungenes Upgrade von %s auf %s...\n",
	UpgradeAlreadyLatest:          "✅ Bereits auf der neuesten Version (%s)\n",
	UpgradeSuccess:                "✅ Erfolgreich auf Version %s aktualisiert!\n",
	UpgradeChangelog:              "🔗 Änderungsprotokoll: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeDownloading:            "📥 %s wird heruntergeladen...\n",
	UpgradeChecksumVerified:       "🔒 SHA-256-Prüfsumme verifiziert\n",
	UpgradeExtracting:             "📦 %s wird entpackt...\n",
	UpgradeBackupCreated:          "💾 Sicherung erstellt unter %s\n",
	UpgradeInstalling:             "🔧 Neue Binärdatei wird installiert...\n",
	UpgradeInitiated:              "✅ Upgrade-Vorgang gestartet. Die Binärdatei wird in Kürze ersetzt.\n",
	UpgradeCheckingCurrent:        "Aktuelle Version wird geprüft",
	UpgradeCurrentDev:             "Aktuelle Version: %s (Entwicklungs-Build)",
	UpgradeCurrent:                "Aktuelle Version: %s",
	UpgradeFetchingLatest:         "Neuestes Release wird von GitHub abgerufen",
	UpgradeLatestAvailable:        "Neueste verfügbare Version: %s",
	UpgradeCheckingPlatform:       "Plattformkompatibilität wird geprüft",
	UpgradePlatformUnavailable:    "Plattformspezifisches Release (%s) nicht verfügbar",
	UpgradePlatformFound:          "Plattform-Asset gefunden: %s",
	UpgradePlatformUnavailableFor: "⚠️  Plattformspezifisches Release (%s) für Version %s nicht verfügbar\n",
	UpgradeLatestStable:           "💡 Neuestes stabiles Release ist %s\n",
	UpgradeReleaseNotes:           "🔗 Versionshinweise: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeRunLatestInstall:       "💡 Führen Sie 'vulncheck upgrade latest' aus, um die neueste stabile Version zu installieren",
	UpgradeAvailable:              "⬆️  Update verfügbar! Sie können von %s auf %s upgraden\n",
	UpgradeRunLatestUpdate:        "💡 Führen Sie 'vulncheck upgrade latest' aus, um auf die neueste Version zu aktualisieren",
	UpgradeRunningLatest:          "✅ Sie verwenden die neueste Version (%s)\n",
	UpgradeRunningNewer:           "🚧 Sie verwenden eine neuere Version (%s) als das neueste Release (%s)\n",

	// Table column headers and other terminal UI text.
	ColName:             "Name",
	ColTitle:            "Titel",
	ColDescription:      "Beschreibung",
	ColBackup:           "Backup",
	ColWritten:          "Geschrieben",
	ColFeed:             "Feed",
	ColAffected:         "Betroffen",
	ColRefs:             "Refs",
	ColUpdated:          "Aktualisiert",
	ColAvailable:        "Verfügbar",
	ColSource:           "Quelle",
	ColLocation:         "Standort",
	ColLastActivity:     "Letzte Aktivität",
	ColPart:             "Teil",
	ColVendor:           "Hersteller",
	ColProduct:          "Produkt",
	ColVersion:          "Version",
	ColUpdate:           "Update",
	ColEdition:          "Edition",
	ColType:             "Typ",
	ColNamespace:        "Namespace",
	ColQualifiers:       "Qualifier",
	ColSubpath:          "Unterpfad",
	ColDetection:        "Erkennung",
	ColFixedVersion:     "Behobene Version",
	ColFixed:            "Behoben",
	ColCVSSBase:         "CVSS Basis",
	ColCVSSTemporal:     "CVSS Temporal",
	ColIndex:            "Index",
	ColLastSync:         "Letzte Synchronisierung",
	ColSize:             "Größe",
	CellYes:             "ja",
	CellNo:              "nein",
	DownloadError:       "Fehler beim Herunterladen: %s\n",
	DownloadProgressOf:  "%s wird heruntergeladen: %d/%d Bytes\n",
	DownloadProgress:    "%s wird heruntergeladen: %d Bytes\n",
	PressAnyKey:         "Beliebige Taste zum Beenden drücken",
	ProgressStartFailed: "Fortschrittsanzeige konnte nicht gestartet werden: %v",
	Initializing:        "Initialisierung...",
	BrowsingIndex:       "Index wird durchsucht: %s",
}
