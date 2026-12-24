package i18n

import "github.com/MakeNowJust/heredoc/v2"

// It is the Italian copy. Empty fields fall back to En.
var It = Copy{
	AboutInfo: heredoc.Doc(`
					La VulnCheck CLI è un'interfaccia a riga di comando per la VulnCheck API
					Per maggiori informazioni sui nostri prodotti, visitare https://vulncheck.com
					Per la documentazione dell'API, visitare https://docs.vulncheck.com
	`),
	InteractiveOnly: "Questo comando è interattivo e non può essere eseguito in un ambiente CI; provare invece %s",
	RootShort:       "VulnCheck CLI.",
	RootLong:        "Lavorare senza interruzioni con la VulnCheck API.",

	CoreCommandsGroup: "Comandi principali",
	FlagHelp:          "Mostra la guida del comando",
	FlagJSON:          "Emette l'output come JSON sullo stdout; informazioni e avanzamento vengono inviati allo stderr",
	FlagQuiet:         "Sopprime l'output informativo (errori e payload vengono comunque mostrati)",
	FlagNoColor:       "Disattiva l'output a colori ANSI (rispetta anche la variabile NO_COLOR)",
	FlagNoInteractive: "Disattiva prompt e conferme della TUI; necessario per l'uso headless / in CI",

	VersionShort:  "Mostra la versione corrente, la data di build e l'URL del changelog",
	CommandsShort: "Stampa l'albero dei comandi in JSON per individuare le funzionalità da agenti / skill",

	OfflineShort:          "Comandi offline",
	OfflineSyncShort:      "Sincronizza gli indici",
	OfflineSyncLong:       "Sincronizza gli indici per l'uso offline",
	OfflineSyncFlagChoose: "Chiede di scegliere gli indici da sincronizzare, anche se ne esistono in cache",
	OfflineSyncFlagAdd:    "Aggiunge indici specifici alla sincronizzazione, separati da virgole",
	OfflineSyncFlagRemove: "Rimuove indici specifici dalla sincronizzazione",
	OfflineSyncFlagPurge:  "Elimina tutti gli indici in cache",
	OfflineSyncFlagForce:  "Forza la sincronizzazione anche se l'indice è aggiornato",
	OfflinePurlShort:      "Ricerca PURL offline",
	OfflinePurlLong:       "Cerca nei dati dei pacchetti offline tramite schemi PURL",
	OfflineCpeShort:       "Ricerca CPE offline",
	OfflineCpeLong:        "Cerca nei dati dei pacchetti offline tramite schemi CPE",
	OfflineCpeFlagStats:   "Mostra solo le statistiche",

	OfflineIpintelShort:      "Ricerca offline di IP Intel",
	OfflineIpintelLong:       "Cerca nei dati di IP Intel offline",
	OfflineIpintelAliasShort: "Ricerca offline di IP Intel su un intervallo di %d giorni",
	OfflineIpintelAliasLong:  "Cerca nei dati di IP Intel offline su un intervallo di %d giorni",
	IpintelFlagCountry:       "Filtra per paese",
	IpintelFlagASN:           "Filtra per ASN",
	IpintelFlagCIDR:          "Filtra per CIDR",
	IpintelFlagCountryCode:   "Filtra per codice paese",
	IpintelFlagHostname:      "Filtra per hostname",
	IpintelFlagID:            "Filtra per ID",

	AuthShort:       "Autentica vulncheck con il portale VulnCheck",
	AuthStatusShort: "Verifica lo stato dell'autenticazione",
	AuthStatusLong:  "Verifica se si è attualmente autenticati e, in tal caso, mostra le informazioni dell'account",
	AuthLoginShort:  "Esegue l'autenticazione con il portale VulnCheck",
	AuthLoginLong: heredoc.Docf(`
			Esegue l'autenticazione con un account VulnCheck.

			La modalità di autenticazione predefinita è un flusso basato sul browser web.

			In alternativa, utilizzare %[1]stoken%[1]s per specificare direttamente un token emesso.

			In alternativa, vulncheck utilizzerà il token di autenticazione presente nella variabile d'ambiente %[1]sVULNCHECK_API_TOKEN%[1]s.
			Questo metodo è il più adatto all'uso "headless" di vulncheck, ad esempio nell'automazione.
		`, "`"),
	AuthLoginExample: heredoc.Doc(`
			# Avviare l'autenticazione interattiva
			$ vulncheck auth login

			# Autenticarsi con vulncheck.com passando un token
			$ vulncheck auth login token vulncheck_******************
	`),
	AuthLoginErrorCI: "Questo comando è interattivo e non può essere eseguito in un ambiente CI; utilizzare invece la variabile d'ambiente VULNCHECK_API_TOKEN",

	AuthLoginToken: "Collega un account VulnCheck tramite un token di autenticazione",
	AuthLoginWeb:   "Accede con un account VulnCheck tramite un browser web",

	AuthLogoutShort:             "Invalida e rimuove il token di autenticazione corrente",
	AuthLogoutTokenRemoved:      "Token invalidato e rimosso",
	AuthLogoutErrorFailed:       "Impossibile rimuovere il token",
	AuthLogoutErrorInvalidToken: "Il token non era valido, rimozione dalla configurazione",

	FlagSaveResults:      "Salva i risultati in un file",
	FlagOutputJson:       "Mostra i risultati in JSON",
	FlagSpecifyFile:      "Specifica il file in cui salvare i risultati",
	FlagSpecifySbomFile:  "Specifica il file in cui salvare la scansione SBOM",
	FlagSpecifySbomInput: "Specifica un file SBOM esistente da analizzare invece di crearne uno da una cartella",
	FlagSpecifySbomOnly:  "Non esegue la scansione e crea solo un file SBOM",
	FlagIncludeCpes:      "Include e analizza i CPE",
	FlagListView:         "basic (predefinito) o full; full aggiunge la descrizione di ogni voce. Passato all'API come view",
	FlagEnrich:           "Arricchisce l'SBOM generato con metadati aggiuntivi da fonti locali e online (ad es. proxy.golang.org, Maven Central, NPM, PyPI). Ambiti separati da virgole; valori supportati: all, golang, java, javascript, python. Aggiungere il prefisso '-' per escludere (ad es. all,-java). Disattivato per impostazione predefinita; se attivato aumenta il tempo di esecuzione e richiede l'accesso alla rete. Non può essere combinato con --offline o --sbom-input-file.",
	SavingResultsStart:   "Salvataggio dei risultati in %s",
	SavingResultsEnd:     "Risultati salvati in %s",

	TokenShort: "Gestisce i token",

	ListTokensShort: "Elenca i token",
	ListTokensFull:  "Elenco di %d token",
	BrowseTokens:    "Consultazione di %d token, ESC o q per uscire, c per creare un token",

	BrowseTokensShort: "Consulta i token in modo interattivo",

	CreateTokenShort:         "Crea un token",
	CreateTokenSuccess:       "Token %s creato correttamente: %s",
	CreateTokenLabelRequired: "Etichetta del token mancante o non valida",

	RemoveTokenShort:      "Rimuove un token",
	RemoveTokenSuccess:    "Token %s rimosso correttamente",
	RemoveTokenIDRequired: "ID del token mancante o non valido",

	IndicesShort: "Visualizza gli indici",

	ListIndicesShort:  "Elenca gli indici",
	ListIndicesSearch: "Elenco di %d indici per la ricerca \"%s\"",
	ListIndicesFull:   "Elenco di %d indici",

	BrowseIndicesShort:  "Consulta gli indici",
	BrowseIndicesSearch: "Elenco di %d indici per la ricerca \"%s\"",
	BrowseIndicesFull:   "Elenco di %d indici",

	IndexShort:            "Consulta o elenca un indice",
	IndexListShort:        "Elenca i documenti di un indice specificato",
	IndexBrowseShort:      "Consulta i documenti di un indice in modo interattivo",
	IndexErrorRequired:    "il nome dell'indice è obbligatorio",
	IndexFlagFullResponse: "Mostra la risposta completa",

	AdvisoryShort:       "Interroga gli advisory in CVE Record Format 5.2 (api /v4)",
	AdvisoryFeedsShort:  "Elenca i feed di advisory disponibili come filtro (GET /v4/advisory/list)",
	AdvisoryFeedsSearch: "Elenco di %d feed di advisory per la ricerca \"%s\"",
	AdvisoryFeedsFull:   "Elenco di %d feed di advisory",
	AdvisoryListShort:   "Elenca i record di advisory (GET /v4/advisory)",
	AdvisoryBrowseShort: "Consulta i record di advisory in modo interattivo (GET /v4/advisory)",
	AdvisoryFound:       "%d di %d record di advisory",

	NvdShort:            "Interroga gli endpoint compatibili con NVD API 2.0 (api /rest/json)",
	NvdCvesShort:        "Cerca le CVE (GET /rest/json/cves/2.0)",
	NvdCveHistoryShort:  "Cerca nella cronologia delle modifiche delle CVE (GET /rest/json/cvehistory/2.0)",
	NvdCpesShort:        "Cerca nel dizionario CPE (GET /rest/json/cpes/2.0)",
	NvdCpeMatchShort:    "Cerca nei criteri di corrispondenza CPE (GET /rest/json/cpematch/2.0)",
	NvdSourceShort:      "Elenca le fonti di dati (GET /rest/json/source/2.0)",
	NvdFound:            "%d di %d risultati",
	NvdNextCursor:       "Pagina successiva: --cursor %s",
	NvdFlagFullResponse: "Mostra la risposta NVD completa, inclusi totalResults e nextCursor",

	PackageIntelVulnerabilityPackagesShort: "Elenca i pacchetti interessati da una CVE",
	PackageIntelVulnerabilityPackagesLong: heredoc.Doc(`
		Elenca i pacchetti interessati da una CVE, tra distribuzioni ed ecosistemi dei linguaggi.

		Una riga per pacchetto con ciò che la CVE indica per esso: status, fixed_version,
		affected_range e remediations. Per impostazione predefinita sono elencate solo le righe
		affected e under_investigation; --status all elenca tutti gli stati.

		GET /package-intel/v1/vulnerabilities/{id}/packages. Richiede l'abilitazione
		Package Intelligence.
	`),
	PackageIntelFound:                   "%d pacchetti",
	PackageIntelFoundAll:                "%d pacchetti su %d pagine",
	PackageIntelNextCursor:              "Pagina successiva: --cursor %s",
	PackageIntelCoverage:                "Copertura: %d di %d ecosistemi coperti",
	PackageIntelNotCovered:              "Non coperti: %s",
	PackageIntelFlagEcosystem:           "Solo questi ecosistemi, per id del catalogo o alias (ripetibile o separato da virgole), ad es. maven,pypi,debian",
	PackageIntelFlagStatus:              "Stati da elencare, separati da virgole: affected, fixed, not_affected, under_investigation o all (predefinito affected,under_investigation)",
	PackageIntelFlagRelease:             "Release della distribuzione come la elenca GET /package-intel/v1/ecosystems/{eco}, ad es. 22.04, 9, leap-15.6 (solo distribuzioni; non corrisponde mai a una riga di linguaggio)",
	PackageIntelFlagBinary:              "Una riga per pacchetto binario invece che per pacchetto sorgente (solo distribuzioni; le righe dei linguaggi non cambiano)",
	PackageIntelFlagLimit:               "Righe per pagina, da 1 a 1000 (predefinito dell'API: 100)",
	PackageIntelFlagCursor:              "Continua da un valore di next_cursor",
	PackageIntelFlagAll:                 "Pagina automaticamente tramite next_cursor ed emette un unico array data combinato",
	PackageIntelFlagFullResponse:        "Mostra l'intera busta della risposta, inclusi _meta.coverage e next_cursor",
	PackageIntelHintRoleRequired:        "il token non dispone dell'abilitazione Package Intelligence.",
	PackageIntelShort:                   "Ricerche Package Intelligence (api /package-intel/v1)",
	PackageIntelVulnerabilitiesShort:    "Package Intelligence per vulnerabilità (api /package-intel/v1/vulnerabilities)",
	PackageIntelFlagEntitlements:        "Canali a pagamento da cui si installa, separati da virgole, ad es. ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts; le loro correzioni contano per fixed_version",
	PackageIntelWalkStopped:             "Interrotto in anticipo: l'API ha ripetuto un cursore o inviato una pagina vuota; il resto potrebbe mancare (next_cursor %s)",
	PackageIntelEcosystemsShort:         "Catalogo Package Intelligence (api /package-intel/v1/ecosystems)",
	PackageIntelEcosystemsListShort:     "Elenca gli ecosistemi coperti da Package Intelligence",
	PackageIntelEcosystemsGetShort:      "Mostra un ecosistema per id o alias",
	PackageIntelEcosystemsPackagesShort: "Scorri a pagine i pacchetti memorizzati di un ecosistema",
	PackageIntelEcosystemsBackupShort:   "Scarica il dataset di un ecosistema",
	PackageIntelEcosystemsBackupLong: heredoc.Doc(`
		Scarica il dataset di un ecosistema, in tutte le sue parti, in --dir.

		Ogni parte viene verificata con lo sha256 che l'API indica per essa; una parte
		che non corrisponde fa fallire il comando e lascia invariato qualsiasi file
		già presente. --urls stampa gli URL di download firmati invece di scaricare.

		GET /package-intel/v1/ecosystems/{eco}/backup. Richiede l'abilitazione
		Package Intelligence.
	`),
	PackageIntelPackagesShort:    "Package Intelligence per pacchetto (api /package-intel/v1/packages)",
	PackageIntelPackagesGetShort: "Cerca una versione di pacchetto per purl o hash dell'artefatto",
	PackageIntelPackagesGetLong: heredoc.Doc(`
		Cerca una versione di pacchetto per purl o per il checksum di un artefatto.
		Un argomento che inizia con pkg: è un purl; tutto il resto è un hash.

		Un risultato vuoto non è sempre un risultato pulito: quando l'API non ha alcun
		record per la versione, indica che la risposta non è decisa e questo comando
		avvisa. Per impostazione predefinita vengono elencate solo le vulnerabilità
		affected e under_investigation; --status all elenca ogni stato.

		GET /package-intel/v1/packages. Richiede l'abilitazione Package
		Intelligence.
	`),
	PackageIntelPackagesBatchShort: "Cerca molte versioni di pacchetto per purl o hash dell'artefatto",
	PackageIntelPackagesBatchLong: heredoc.Doc(`
		Cerca molte versioni di pacchetto in una volta, da argomenti, da --from-file
		o da stdin, una per riga. Un input che inizia con pkg: è un purl; tutto il
		resto è un hash. Gli input vengono inviati a gruppi di 100 purl o 1.000 hash
		per richiesta.

		L'output contiene i record trovati; il numero di input senza corrispondenza
		va su stderr, e --full conserva _meta.unmatched. Un purl che l'API non riesce
		a leggere, o esterno agli ecosistemi coperti, fa fallire l'intera richiesta.

		POST /package-intel/v1/packages/batch. Richiede l'abilitazione Package
		Intelligence.
	`),
	PackageIntelFilesShort:    "Package Intelligence per file (api /package-intel/v1/files)",
	PackageIntelFilesGetShort: "Cerca i file vulnerabili per hash, per pacchetto o per CVE",
	PackageIntelFilesGetLong: heredoc.Doc(`
		Cerca i file vulnerabili in uno di questi tre modi:

		  --hash   le versioni di pacchetto che includono questo file
		  --purl   ogni file vulnerabile in questa versione di pacchetto
		  --cve    ogni file che comprova questa CVE, una pagina alla volta

		--cve insieme a --hash o --purl conserva solo le corrispondenze che nominano
		la CVE. --cursor, --limit e --all si applicano solo a --cve.

		GET /package-intel/v1/files. Richiede l'abilitazione Package
		Intelligence.
	`),
	PackageIntelFilesBatchShort:   "Cerca molti hash di file, 1.000 per richiesta",
	PackageIntelStatusShort:       "Mostra lo stato di Package Intelligence e di ciascun dataset",
	PackageIntelOpenAPIShort:      "Stampa il documento OpenAPI di Package Intelligence",
	PackageIntelEcosystemsFound:   "%d ecosistemi",
	PackageIntelVersionsFound:     "%d versioni di pacchetto",
	PackageIntelFilesFound:        "%d file",
	PackageIntelFilesFoundAll:     "%d file su %d pagine",
	PackageIntelMatch:             "Corrispondenza: %s",
	PackageIntelUndetermined:      "Indeterminato, mai pulito: %s",
	PackageIntelBatchSkipped:      "Non inviati, %d purl il cui tipo non è coperto da alcun ecosistema (contati come senza corrispondenza): %s",
	PackageIntelBatchUndetermined: "%s: indeterminato, mai pulito: %s",
	PackageIntelBackupDownloaded:  "Scaricati %d file in %s; una parte senza sha256 non è stata verificata",
	PackageIntelUndecided:         "Non deciso (match: %s): nessun record risponde per questa versione, quindi un risultato vuoto non significa che sia pulita",
	PackageIntelReputation:        "%[1]s è segnalato come %[2]s da %[3]s",
	PackageIntelBatchMatched:      "%d input su %d con corrispondenza",
	PackageIntelBatchUnmatched:    "%d input senza corrispondenza; --full li elenca in _meta.unmatched",
	PackageIntelStatusNotOK:       "Package Intelligence è %s: %s",
	PackageIntelBackupInfo:        "Backup di %s: %d file, generato il %s",
	PackageIntelBackupFile:        "Download di %s",
	PackageIntelBackupNoSHA256:    "%s: l'API non ha fornito alcuno sha256, quindi non è stato verificato",
	PackageIntelBackupComplete:    "Scaricati e verificati %d file in %s",
	PackageIntelFlagKind:          "Solo questo tipo: language oppure os",
	PackageIntelFlagName:          "Solo i pacchetti con questo nome",
	PackageIntelFlagNamespace:     "Solo i pacchetti in questo namespace",
	PackageIntelFlagBrowseCVE:     "Solo i pacchetti interessati da una CVE, ad es. CVE-2021-44228",
	PackageIntelFlagArch:          "Architettura della distribuzione, ad es. amd64, x86_64 (solo distribuzioni)",
	PackageIntelFlagUpdatedSince:  "Solo i pacchetti aggiornati a partire da questo istante RFC 3339, ad es. 2026-12-01T00:00:00Z",
	PackageIntelFlagAlgorithm:     "Algoritmo di hash quando la lunghezza è ambigua: md5, sha1, sha256, sha512 o blake2b-256",
	PackageIntelFlagPackageType:   "source oppure binary (solo distribuzioni)",
	PackageIntelFlagFromFile:      "Leggi gli input da un file, uno per riga (commenti # e righe vuote ignorati)",
	PackageIntelFlagHash:          "Lo SHA-1, lo SHA-1 del blob Git o lo SHA-256 di un file",
	PackageIntelFlagPurl:          "Il purl di una versione di pacchetto",
	PackageIntelFlagFilesCVE:      "Un id CVE, ad es. CVE-2021-44228",
	PackageIntelFlagFileEcosystem: "Solo le corrispondenze in questo ecosistema",
	PackageIntelFlagTier:          "Livelli di evidenza, separati da virgole: fix-commit, distro-patch, version-diff, whole-release oppure all (predefinito fix-commit,distro-patch)",
	PackageIntelFlagDir:           "Directory in cui scaricare",
	PackageIntelFlagURLs:          "Stampa gli URL di download firmati invece di scaricare",

	BackupShort: "Recupera o scarica un archivio completo",
	BackupLong: heredoc.Doc(`
		Recupera o scarica un archivio completo.

		  backup url|download <index>           v3, i record nativi dell'indice
		  backup advisory url|download <feed>   v4, record CVE 5.2, uno per CVE
	`),
	BackupListShort:     "Elenca gli indici con un backup disponibile",
	BackupListFull:      "Elenco di %d backup",
	BackupUrlShort:      "Ottiene l'URL firmato temporaneo del backup di un indice",
	BackupDownloadShort: "Scarica il backup di un indice",

	BackupDownloadInfo:     "Download del backup di %s, creato il %s",
	BackupDownloadProgress: "Download del backup come %s",
	BackupDownloadComplete: "Backup scaricato correttamente",

	BackupAdvisoryShort:         "Scarica il backup di un feed di advisory v4",
	BackupAdvisoryOverwrite:     "%s non ha un timestamp nel nome; un nuovo download lo sostituisce",
	BackupAdvisoryListShort:     "Elenca i feed di advisory con un backup disponibile (GET /v4/backup)",
	BackupAdvisoryListFull:      "Elenco di %d backup di feed di advisory",
	BackupAdvisoryUrlShort:      "Ottiene l'URL firmato temporaneo del backup di un feed di advisory (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadShort: "Scarica il backup di un feed di advisory (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadInfo:  "Download del backup del feed di advisory %s",
	BackupAdvisoryErrorRequired: "il nome del feed è obbligatorio",
	BackupAdvisoryUnavailable:   "nessun backup attualmente disponibile per il feed '%s'",

	CpeShort:               "Cerca le CVE correlate a un CPE specificato",
	CpeExample:             "vulncheck cpe \"%s\"",
	CpeNoCves:              "Nessuna CVE trovata per il CPE %s",
	CpeCvesFound:           "%d CVE trovate per il CPE %s",
	CpeErrorSchemeRequired: "lo schema CPE è obbligatorio",

	PurlShort:               "Cerca CVE o vulnerabilità relative a un PURL specificato",
	PurlExample:             "vulncheck purl \"%s\"",
	PurlErrorSchemeRequired: "lo schema PURL è obbligatorio",

	PurlNoVulns:    "Nessuna vulnerabilità trovata per il PURL %s",
	PurlVulnFound:  "1 vulnerabilità trovata per il PURL %s",
	PurlVulnsFound: "%d vulnerabilità trovate per il PURL %s",
	PurlMalicious:  "il PURL %s è segnalato come dannoso (fonte: %s)",

	RuleShort:                 "Cerca una regola specificata di Initial Access Intelligence",
	RuleErrorRequired:         "il nome della regola è obbligatorio",
	RuleExample:               "vulncheck rule \"%s\" \nvulncheck rule \"%s\"",
	RuleErrorRuleNameRequired: "il nome della regola è obbligatorio",

	TagShort:                "Elenca i tag di IP Intelligence",
	TagExample:              "vulncheck tag \"%s\"",
	TagErrorTagNameRequired: "il nome del tag è obbligatorio",

	PdnsShort:                 "Elenca i record Protective DNS di IP Intelligence",
	PdnsExample:               "vulncheck pdns \"%s\"",
	PdnsErrorListNameRequired: "il nome dell'elenco è obbligatorio",

	ScanShort:                   "Analizza una directory alla ricerca di vulnerabilità",
	ScanExample:                 "vulncheck scan /path/to/directory",
	ScanSbomStart:               "Generazione dell'SBOM",
	ScanSbomLoad:                "Caricamento del file SBOM %s",
	ScanSbomEnd:                 "SBOM creato",
	ScanSbomLoaded:              "File SBOM caricato",
	ScanExtractPurlStart:        "Estrazione dei PURL",
	ScanExtractPurlEnd:          "%d PURL estratti",
	ScanScanPurlStart:           "Scansione dei PURL",
	ScanScanPurlStartOffline:    "[OFFLINE] Scansione dei PURL",
	ScanScanPurlProgress:        "Scansione dei PURL [%d/%d]",
	ScanScanPurlProgressOffline: "[OFFLINE] Scansione dei PURL [%d/%d]",
	ScanScanPurlEnd:             "Scansione dei PURL: %d vulnerabilità trovate in %d pacchetti",
	ScanScanPurlEndPartial:      "Scansione dei PURL: %d vulnerabilità trovate in %d di %d pacchetti",
	ScanUnprocessed:             "%d di %d componenti non sono stati valutati e non sono conteggiati sopra:",
	ScanUnprocessedMore:         "  ...e altri %d (l'elenco completo è nel file di output della scansione)",
	ScanMalicious:               "Componenti segnalati come dannosi (%d):",
	ScanScanPurlEndOffline:      "[OFFLINE] Scansione dei PURL: %d vulnerabilità trovate in %d pacchetti",

	ScanScanCpeStartOffline:    "[OFFLINE] Scansione dei CPE",
	ScanScanCpeProgressOffline: "[OFFLINE] Scansione dei CPE [%d/%d]",
	ScanScanCpeEndOffline:      "[OFFLINE] Scansione dei CPE: %d vulnerabilità trovate in %d",

	ScanExtractCpeStart: "Estrazione dei CPE",
	ScanExtractCpeEnd:   "%d CPE estratti",

	ScanVulnMetaStart: "Recupero dei metadati delle vulnerabilità",
	ScanVulnMetaEnd:   "Metadati delle vulnerabilità recuperati",

	ScanVulnOfflineMetaStart: "[OFFLINE] Recupero dei metadati delle vulnerabilità",
	ScanVulnOfflineMetaEnd:   "[OFFLINE] Metadati delle vulnerabilità recuperati",

	ScanVulnOfflineMetaUnavailable: "Punteggi CVSS, stato KEV e descrizioni non sono disponibili perché l'indice vulncheck-nvd2 non è in cache. Eseguire: vulncheck offline sync --add vulncheck-nvd2",

	ScanNoCvesFound:            "Nessuna vulnerabilità trovata in %d pacchetti",
	ScanBenchmark:              "Scansione completata in %s",
	ScanErrorDirectoryRequired: "Errore: la directory è obbligatoria",

	UpgradeShort: "Aggiorna la vulncheck CLI all'ultima versione",
	UpgradeLong: heredoc.Doc(`
			Aggiorna la vulncheck CLI all'ultima versione scaricando
			e installando il binario adatto alla propria piattaforma dalle release di GitHub.
		`),

	UpgradeLatestShort: "Aggiorna all'ultima versione",
	UpgradeLatestLong:  "Aggiorna la CLI all'ultima versione.",

	UpgradeStatusShort: "Verifica lo stato dell'aggiornamento",
	UpgradeStatusLong:  "Verifica se è disponibile una nuova versione della CLI.",

	ErrorUnauthorized: "Errore: non autorizzato. Provare ad autenticarsi con: vulncheck auth login",
	ErrorNoToken:      "Nessun token trovato. Eseguire `vulncheck auth login` per autenticarsi oppure impostare la variabile d'ambiente `VULNCHECK_API_TOKEN`.",

	OfflineStatusShort: "Verifica lo stato del database offline",
	OfflineStatusLong:  "Verifica lo stato del database offline",

	HelpUsage:                    "Utilizzo:",
	HelpAliases:                  "Alias:",
	HelpExamples:                 "Esempi:",
	HelpAvailableCommands:        "Comandi disponibili:",
	HelpAdditionalCommands:       "Comandi aggiuntivi:",
	HelpFlags:                    "Flag:",
	HelpGlobalFlags:              "Flag globali:",
	HelpAdditionalTopics:         "Altri argomenti della guida:",
	HelpMoreInfo:                 "Usare \"%s\" per ulteriori informazioni su un comando.",
	HelpCommandShort:             "Guida su qualsiasi comando",
	HelpCommandLong:              "Help mostra la guida di qualsiasi comando dell'applicazione.\nDigitare %[1]s help [path to command] per tutti i dettagli.",
	CompletionShort:              "Genera lo script di completamento automatico per la shell specificata",
	CompletionLong:               "Genera lo script di completamento automatico di %[1]s per la shell specificata.\nConsultare la guida di ciascun sottocomando per sapere come usare lo script generato.\n",
	CompletionShellShort:         "Genera lo script di completamento automatico per %s",
	CompletionFlagNoDescriptions: "disattiva le descrizioni del completamento",
	CompletionBashLong:           "Genera lo script di completamento automatico per la shell bash.\n\nLo script richiede il pacchetto 'bash-completion'.\nSe non è già installato, è possibile installarlo con il gestore di pacchetti del sistema operativo.\n\nPer caricare il completamento nella sessione di shell corrente:\n\n\tsource <(%[1]s completion bash)\n\nPer caricare il completamento in ogni nuova sessione, eseguire una volta:\n\n#### Linux:\n\n\t%[1]s completion bash > /etc/bash_completion.d/%[1]s\n\n#### macOS:\n\n\t%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s\n\nPer rendere effettiva questa configurazione è necessario avviare una nuova shell.\n",
	CompletionZshLong:            "Genera lo script di completamento automatico per la shell zsh.\n\nSe il completamento della shell non è già abilitato nell'ambiente, è necessario\nabilitarlo. È possibile eseguire una volta quanto segue:\n\n\techo \"autoload -U compinit; compinit\" >> ~/.zshrc\n\nPer caricare il completamento nella sessione di shell corrente:\n\n\tsource <(%[1]s completion zsh)\n\nPer caricare il completamento in ogni nuova sessione, eseguire una volta:\n\n#### Linux:\n\n\t%[1]s completion zsh > \"${fpath[1]}/_%[1]s\"\n\n#### macOS:\n\n\t%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s\n\nPer rendere effettiva questa configurazione è necessario avviare una nuova shell.\n",
	CompletionFishLong:           "Genera lo script di completamento automatico per la shell fish.\n\nPer caricare il completamento nella sessione di shell corrente:\n\n\t%[1]s completion fish | source\n\nPer caricare il completamento in ogni nuova sessione, eseguire una volta:\n\n\t%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish\n\nPer rendere effettiva questa configurazione è necessario avviare una nuova shell.\n",
	CompletionPowershellLong:     "Genera lo script di completamento automatico per PowerShell.\n\nPer caricare il completamento nella sessione di shell corrente:\n\n\t%[1]s completion powershell | Out-String | Invoke-Expression\n\nPer caricare il completamento in ogni nuova sessione, aggiungere l'output del comando precedente\nal profilo di PowerShell.\n",

	// Advisory query flags and validation.
	AdvisoryFlagFeed:            "Filtra per nome del feed di advisory (vedere 'vulncheck advisory feeds')",
	AdvisoryFlagCve:             "Filtra per ID CVE, ad es. CVE-2019-12255",
	AdvisoryFlagVendor:          "Filtra per nome del vendor",
	AdvisoryFlagProduct:         "Filtra per nome del prodotto",
	AdvisoryFlagPlatform:        "Filtra per sistema operativo o piattaforma",
	AdvisoryFlagVersion:         "Filtra per versione del prodotto (compatibile con semver)",
	AdvisoryFlagCpe:             "Filtra per CPE",
	AdvisoryFlagPurl:            "Filtra per URL del pacchetto",
	AdvisoryFlagPackageName:     "Filtra per nome del pacchetto",
	AdvisoryFlagReferenceURL:    "Filtra per URL di riferimento",
	AdvisoryFlagReferenceTag:    "Filtra per tag di riferimento",
	AdvisoryFlagDescriptionLang: "Filtra per lingua della descrizione",
	AdvisoryFlagUpdatedAfter:    "Aggiornato dopo una data RFC3339 o un'espressione di data, ad es. now-30d",
	AdvisoryFlagUpdatedBefore:   "Aggiornato prima di una data RFC3339 o di un'espressione di data",
	AdvisoryFlagLimit:           "Record per pagina (max %d, predefinito %d); ignorato con --all",
	AdvisoryFlagPage:            "Numero di pagina; pagina x limite non può superare 10000",
	AdvisoryFlagCursor:          "Riprende da un valore next_cursor emesso da --full; l'unico modo per andare oltre la finestra dei risultati senza --all",
	AdvisoryFlagStartCursor:     "Avvia la paginazione a cursore, così --full riporta un next_cursor da cui riprendere",
	AdvisoryFlagAll:             "Pagina automaticamente tramite cursore alla dimensione massima di pagina (%d) ed emette tutti i record corrispondenti; non combinabile con --page",
	AdvisoryFlagFull:            "Mostra l'intera busta della risposta, incluso _meta",
	AdvisoryAllWithPage:         "--all non può essere combinato con --page; --all scorre tutte le pagine tramite cursore",
	AdvisoryAllWithCursor:       "--all non può essere combinato con --cursor o --start-cursor; gestisce da sé la paginazione a cursore",
	AdvisoryAllWithLimit:        "--all non può essere combinato con --limit %d; scorre sempre alla dimensione massima di pagina di %d",
	FeedNotFound:                "il feed di advisory '%s' non esiste",
	FeedNotFoundSuggest:         "il feed di advisory '%s' non esiste; forse si intendeva: %s",
	FeedNotFoundPrompt:          "Il feed di advisory '%s' non esiste. Si intendeva uno di questi?",
	IndexNotFound:               "l'indice '%s' non esiste",
	IndexNotFoundSuggest:        "l'indice '%s' non esiste; forse si intendeva: %s",
	IndexNotFoundPrompt:         "L'indice '%s' non esiste. Si intendeva uno di questi?",
	IndexNameRequired:           "il nome dell'indice è obbligatorio",
	IndexInvalidFlagValue:       "valore non valido per --%s: %v",
	IndexFlagAll:                "Pagina automaticamente tramite next_cursor ed emette un unico array data combinato",

	// Labels for key/value output (r.Stat).
	StatPagesWalked:     "Pagine percorse",
	StatPageSize:        "Dimensione pagina",
	StatPage:            "Pagina",
	StatPageOf:          "%d di %d",
	StatLimit:           "Limite",
	StatNextCursor:      "Cursore successivo",
	StatResultsFound:    "Risultati trovati",
	StatResultsFiltered: "Risultati trovati/filtrati",
	StatSearchDuration:  "Durata della ricerca",
	StatSeconds:         "%.2f secondi",
	StatVulnsFound:      "Vulnerabilità trovate",
	StatTokenSource:     "Origine del token",
	StatFeed:            "Feed",
	StatCorpus:          "Corpus",
	StatFormat:          "Formato",
	StatExpires:         "Scade",
	StatFilename:        "Nome file",
	StatDateAdded:       "Data di aggiunta",

	// Batch lookups and lookup flags.
	BatchRequiresJSON: "le ricerche %s in batch richiedono l'output --json",
	FlagFromFileCPE:   "Legge i CPE da un file, uno per riga (i commenti # e le righe vuote vengono ignorati)",
	FlagFromFilePURL:  "Legge i PURL da un file, uno per riga (i commenti # e le righe vuote vengono ignorati)",
	FlagFromFileList:  "Legge i nomi delle liste da un file, uno per riga",
	FlagFromFileTag:   "Legge i nomi dei tag da un file, uno per riga",
	RuleResults:       "Risultati",
	RuleFlagTable:     "Mostra come tabella",

	// NVD flags.
	NvdFlagResultsPerPage:    "Risultati per pagina (il massimo dell'endpoint è anche il suo valore predefinito)",
	NvdFlagStartIndex:        "Offset, a partire da zero, del primo risultato",
	NvdFlagCursor:            "Paginazione a cursore: passare \"\" per la prima pagina, poi il nextCursor di ogni risposta (vedere --full)",
	NvdFlagLastModStart:      "Ultima modifica in data o dopo, ISO-8601. Richiede --last-mod-end-date",
	NvdFlagLastModEnd:        "Ultima modifica in data o prima, ISO-8601. Richiede --last-mod-start-date",
	NvdFlagCveID:             "Un singolo ID CVE, ad es. CVE-2021-44228",
	NvdFlagCveIDs:            "ID CVE separati da virgole",
	NvdFlagCpeName:           "Un nome CPE 2.3 completo; le CVE le cui configurazioni vi corrispondono",
	NvdFlagIsVulnerable:      "Solo le CVE in cui --cpe-name è contrassegnato come vulnerabile",
	NvdFlagVirtualMatch:      "Un nome o prefisso CPE 2.3 confrontato con i criteri di configurazione",
	NvdFlagVersionStart:      "Limite inferiore di versione; richiede --virtual-match-string e --version-start-type",
	NvdFlagVersionEnd:        "Limite superiore di versione; richiede --virtual-match-string e --version-end-type",
	NvdFlagBoundType:         "including o excluding",
	NvdFlagVulnStatuses:      "Valori vulnStatus separati da virgole, ad es. Analyzed,Modified",
	NvdFlagCveTag:            "disputed, unsupported-when-assigned o exclusively-hosted-service",
	NvdFlagNoRejected:        "Esclude le CVE rifiutate",
	NvdFlagHasKev:            "Solo le CVE presenti nel catalogo KEV della CISA",
	NvdFlagVcVulnerableCPEs:  "Include in ogni record l'elenco piatto vcVulnerableCPEs di VulnCheck",
	NvdFlagPubStart:          "Pubblicato in data o dopo, ISO-8601. Richiede --pub-end-date",
	NvdFlagPubEnd:            "Pubblicato in data o prima, ISO-8601. Richiede --pub-start-date",
	NvdFlagSourceIdentifier:  "Solo le CVE di questa fonte, ad es. cve@mitre.org",
	NvdFlagHistoryCveID:      "Solo le modifiche a questa CVE",
	NvdFlagEventName:         "Solo le modifiche di questo tipo, ad es. \"CVE Modified\"",
	NvdFlagChangeStart:       "Modificato in data o dopo, ISO-8601. Richiede --change-end-date",
	NvdFlagChangeEnd:         "Modificato in data o prima, ISO-8601. Richiede --change-start-date",
	NvdFlagCpeNameID:         "Una singola voce del dizionario tramite il suo UUID NVD",
	NvdFlagCpeMatchString:    "Un nome o prefisso CPE 2.3, ad es. cpe:2.3:a:apache:log4j",
	NvdFlagMatchCriteriaCpes: "I nomi CPE in cui si risolve questo UUID dei criteri di corrispondenza",
	NvdFlagCpeMatchCveID:     "I criteri di corrispondenza nelle configurazioni di questa CVE",
	NvdFlagMatchCriteriaID:   "Un singolo criterio di corrispondenza tramite il suo UUID NVD",
	NvdFlagSourceOnly:        "Solo la fonte con questo identificatore, ad es. cve@mitre.org",

	// Offline lookups and sync.
	OfflineIndexRequired:     "l'indice %s è necessario per procedere",
	OfflineSearching:         "Ricerca nell'indice %s, ultimo aggiornamento il %s",
	OfflinePurlUnsupportedOS: "le ricerche PURL offline per questo sistema operativo non sono ancora supportate; contattare support@vulncheck.com",
	IpintelTimeframeRequired: "richiede un argomento intervallo: l'intervallo (3d, 10d o 30d)",
	IpintelTimeframeInvalid:  "intervallo non valido: %s. Deve essere uno tra %v",
	IpintelFilterRequired:    "richiede almeno un flag di filtro",
	IpintelNotCached:         "l'indice ipintel-%s è necessario per questo comando e non è in cache",
	IpintelResultLine:        "%2d. IP: %-15s Paese: %-15s ASN: %-10s ID: %s",
	SyncUnexpectedArg:        "argomento inatteso %q; usare --add %s per sincronizzare quell'indice",
	SyncPurged:               "Tutti gli indici in cache sono stati eliminati.",
	SyncNothing:              "nessun indice da sincronizzare; passare --add <name> (ripetibile), --remove <name> o --purge",
	SyncSelect:               "Selezionare gli indici da sincronizzare",
	SyncCompleted:            "Sincronizzazione completata in: %s",
	SyncNotCached:            "l'indice %s è necessario e non è ancora in cache; eseguire prima `vulncheck offline sync --add %s`",
	SyncPrompt:               "L'indice %s è necessario e non è ancora in cache. Scaricarlo?",
	PackagesExpectOneCVE:     "previsto un ID CVE, ricevuti %d",

	// Authentication.
	LoginInvalidChoice:       "Scelta non valida",
	LoginTokenPrompt:         "Inserire il token di autenticazione",
	LoginTokenVerifyFailed:   "Verifica del token non riuscita: %v",
	LoginTokenInvalid:        "Il token specificato non è valido",
	LoginWebUnavailable:      "questo metodo non è disponibile, provare vulncheck auth login token",
	LoginWebLaunching:        "Apertura di console.vulncheck.com nel browser in corso...",
	LoginWebAwaiting:         " In attesa di verifica...",
	LoginWebDenied:           "richiesta negata",
	LoginEnvSet:              "%s è impostata, quindi la CLI si autentica già con essa e `auth login` non avrebbe effetto",
	LoginEnvSetShadowedHint:  "nel file di configurazione è già salvato un token diverso. Per usarlo, %s, oppure continuare a usare il token dell'ambiente così com'è.",
	LoginEnvSetHint:          "nulla da fare se è il token desiderato. Per salvare invece una credenziale diversa nel file di configurazione, prima %s.",
	LoginSelectMethod:        "Selezionare un metodo di autenticazione",
	LoginMethodWeb:           "Accedi con un browser web (non funziona con Safari)",
	LoginMethodToken:         "Incolla un token di autenticazione",
	LoginSelectFailed:        "Impossibile selezionare il metodo di autenticazione: %v",
	LoginExistingToken:       "È già presente un token salvato. Invalidarlo prima?",
	Yes:                      "Sì",
	No:                       "No",
	LoginRemoveFailed:        "Impossibile rimuovere il token dalla configurazione",
	LoginTokenRemovedInvalid: "Il token non era valido, rimozione dalla configurazione",
	LoginTokenInvalidated:    "Token invalidato correttamente",
	LoginVerifying:           " Verifica del token in corso...",
	LoginVerifiedEnv:         "Verificato come %s (%s) con il token di %s; file di configurazione non modificato",
	LoginSaveFailed:          "Impossibile salvare il token: %v",
	LoginAuthenticated:       "Autenticato come %s (%s)",
	LogoutEnvSet:             "%s è impostata; `auth logout` non può rimuovere una variabile d'ambiente",
	LogoutEnvSetShadowedHint: "per revocare e rimuovere il token salvato nel file di configurazione, %s, quindi eseguire di nuovo `vulncheck auth logout`.",
	LogoutEnvSetHint:         "per smettere di usarlo, %s; revocarlo con `vulncheck token remove <id>` se non deve più funzionare.",
	AuthStatusEnvVar:         "variabile d'ambiente %s",
	AuthStatusConfigFile:     "file di configurazione",
	AuthStatusTokenRejected:  "token rifiutato dal server",
	AuthStatusOverriding:     "%s ha la precedenza su un token diverso salvato nel file di configurazione.",
	UnsetHintOne:             "rimuovere %s dall'ambiente",
	UnsetHintMany:            "rimuovere %s e %s dall'ambiente",
	AuthHintShadowed:         "il token in uso proviene da %s, che ha la precedenza sul token diverso salvato nel file di configurazione. Per usare quello salvato, %s.",
	AuthHintEnvNotConfig:     "il token in uso proviene da %s, non dal file di configurazione.",
	AuthHintEnv:              "il token in uso proviene da %s.",
	HintLabel:                "suggerimento: %s\n",
	AuthHelpGitHubActions:    "vulncheck: Per usare la CLI di VulnCheck in un workflow di GitHub Actions, impostare la variabile d'ambiente VULNCHECK_API_TOKEN. Esempio:\n  env:\n    VULNCHECK_API_TOKEN: ${{ secrets.VULNCHECK_API_TOKEN }}\nSostituire con il nome del proprio secret; vulncheck-oss/action usa VC_TOKEN, che è ancora accettato.\nUn secret inesistente si espande in una stringa vuota, che qui equivale a nessun token.\n",
	AuthHelpCI:               "vulncheck: Per usare la CLI di VulnCheck nell'automazione, impostare la variabile d'ambiente VULNCHECK_API_TOKEN.\n",
	AuthHelpDefault:          "Per iniziare a usare la CLI di VulnCheck, eseguire: vulncheck auth login\nIn alternativa, impostare la variabile d'ambiente VULNCHECK_API_TOKEN con un token VulnCheck ottenuto dal portale VulnCheck all'indirizzo https://console.vulncheck.com/token.\n",

	// Error messages the classifier gives API and network failures.
	ErrCancelled:         "annullato",
	ErrUnauthorizedToken: "non autorizzato: token mancante o non valido",
	ErrPaymentRequired:   "pagamento richiesto: questo endpoint non è incluso nell'abbonamento",
	ErrForbidden:         "vietato: il token non ha l'autorizzazione per questa risorsa",
	ErrNotFound:          "non trovato",
	ErrRateLimited:       "limite di richieste superato; riprovare più tardi",
	ErrNetwork:           "errore di rete: %s",
	ErrRequestFailed:     "richiesta non riuscita: %s",
	ErrDNS:               "risoluzione DNS non riuscita: %s",

	// Scan.
	ScanEnrichWithInput: "--enrich non ha effetto quando si legge un SBOM già generato tramite --sbom-input-file",
	ScanEnrichOffline:   "--enrich richiede l'accesso alla rete e non può essere combinato con --offline",
	ScanLoadingSbom:     "Caricamento dello SBOM da %s",
	ScanLoadedSbom:      "SBOM caricato da %s",
	ScanCpeOnlineSoon:   "L'estrazione e la scansione dei CPE in modalità online arriveranno presto",
	ScanSavingSbom:      "Salvataggio dello SBOM in %s",
	ScanSbomSaved:       "SBOM salvato in %s",
	ScanSavingResults:   "Salvataggio dei risultati in %s",
	ScanResultsSaved:    "Risultati salvati in %s",
	ScanSbomOnlyDone:    "Generazione dello SBOM completata correttamente",
	ScanFlagOffline:     "Usa la modalità offline per trovare le CVE; richiede indici in cache",
	ScanFlagOfflineMeta: "Da usare con la modalità offline per popolare i metadati CVE; richiede l'indice vulncheck-nvd2 in cache",
	ScanFlagWarnOnIndex: "Se un indice non è presente in locale, mostra un avviso invece di interrompere",
	ScanFlagDisableUI:   "Disattiva gli elementi interattivi dell'interfaccia (barre di avanzamento, indicatori di attività)",

	// Tokens.
	TokenFlagAllowStdout:    "Include il token appena creato nel JSON su stdout. Disattivato per impostazione predefinita: il token viene scritto su stderr su una riga a sé, così una cattura con `> file.json` non contiene mai il segreto.",
	TokenFlagLimit:          "Dimensione pagina; 0 usa il valore predefinito del server",
	TokenFlagPage:           "Numero di pagina a partire da 1; 0 parte dalla prima pagina",
	TokenFlagAll:            "Pagina automaticamente tutte le pagine ed emette un unico elenco combinato",
	TokenBrowseNeedsTTY:     "token browse richiede un terminale interattivo; usare invece `vulncheck token list --json`",
	TokenNotFound:           "token selezionato non trovato",
	TokenLabelPrompt:        "Inserire un'etichetta per il nuovo token",
	TokenCreated:            "Token creato",
	TokenCopyNow:            "Il nuovo token (copiarlo ora, non verrà più mostrato):",
	PressEnter:              "Premere Invio per continuare...",
	TokenDetails:            "Dettagli del token",
	LabelSource:             "Origine:",
	LabelLocation:           "Posizione:",
	LabelLastActivity:       "Ultima attività:",
	TokenChooseAction:       "Scegliere un'azione",
	TokenActionBack:         "Torna all'elenco dei token",
	TokenActionDelete:       "Elimina token",
	TokenActionQuit:         "Esci",
	TokenInvalidAction:      "azione non valida",
	TokenDeleteConfirm:      "Eliminare davvero il token %s?",
	TokenDeleteIrreversible: "Questa azione non può essere annullata.",

	// Upgrade.
	UpgradeFlagForce:              "Forza l'aggiornamento anche se è già installata l'ultima versione",
	UpgradeFlagVersion:            "Aggiorna a una versione specifica (ad es. 1.0.0)",
	UpgradeFetchLatestFailed:      "impossibile recuperare l'ultima release: %v",
	UpgradeFetchVersionFailed:     "impossibile recuperare la release per la versione %s: %v",
	UpgradeInvalidCurrent:         "versione attuale non valida: %v",
	UpgradeInvalidLatest:          "ultima versione non valida: %v",
	UpgradePlatformAssetFailed:    "impossibile determinare l'asset della piattaforma: %v",
	UpgradeAssetNotFound:          "asset %s non trovato nella release %s",
	UpgradeInstallFailed:          "download e installazione non riusciti: %v",
	UpgradeFromDev:                "🔄 Aggiornamento dalla build di sviluppo a %s...\n",
	UpgradeFromTo:                 "🔄 Aggiornamento da %s a %s...\n",
	UpgradeForceFromDev:           "🔄 Aggiornamento forzato dalla build di sviluppo a %s...\n",
	UpgradeForceFromTo:            "🔄 Aggiornamento forzato da %s a %s...\n",
	UpgradeAlreadyLatest:          "✅ Già all'ultima versione (%s)\n",
	UpgradeSuccess:                "✅ Aggiornamento alla versione %s completato!\n",
	UpgradeChangelog:              "🔗 Changelog: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeDownloading:            "📥 Download di %s...\n",
	UpgradeChecksumVerified:       "🔒 Checksum SHA-256 verificato\n",
	UpgradeExtracting:             "📦 Estrazione di %s...\n",
	UpgradeBackupCreated:          "💾 Backup creato in %s\n",
	UpgradeInstalling:             "🔧 Installazione del nuovo binario...\n",
	UpgradeInitiated:              "✅ Aggiornamento avviato. Il binario verrà sostituito a breve.\n",
	UpgradeCheckingCurrent:        "Controllo della versione attuale",
	UpgradeCurrentDev:             "Versione attuale: %s (build di sviluppo)",
	UpgradeCurrent:                "Versione attuale: %s",
	UpgradeFetchingLatest:         "Recupero dell'ultima release da GitHub",
	UpgradeLatestAvailable:        "Ultima versione disponibile: %s",
	UpgradeCheckingPlatform:       "Controllo della compatibilità della piattaforma",
	UpgradePlatformUnavailable:    "Release specifica per la piattaforma (%s) non disponibile",
	UpgradePlatformFound:          "Asset della piattaforma trovato: %s",
	UpgradePlatformUnavailableFor: "⚠️  Release specifica per la piattaforma (%s) non disponibile per la versione %s\n",
	UpgradeLatestStable:           "💡 L'ultima release stabile è %s\n",
	UpgradeReleaseNotes:           "🔗 Note di rilascio: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeRunLatestInstall:       "💡 Eseguire 'vulncheck upgrade latest' per installare l'ultima versione stabile",
	UpgradeAvailable:              "⬆️  Aggiornamento disponibile! È possibile passare da %s a %s\n",
	UpgradeRunLatestUpdate:        "💡 Eseguire 'vulncheck upgrade latest' per aggiornare all'ultima versione",
	UpgradeRunningLatest:          "✅ È in uso l'ultima versione (%s)\n",
	UpgradeRunningNewer:           "🚧 È in uso una versione (%s) più recente dell'ultima release (%s)\n",

	// Table column headers and other terminal UI text.
	ColName:             "Nome",
	ColTitle:            "Titolo",
	ColDescription:      "Descrizione",
	ColBackup:           "Backup",
	ColWritten:          "Scritto",
	ColFeed:             "Feed",
	ColAffected:         "Interessati",
	ColRefs:             "Rif.",
	ColUpdated:          "Aggiornato",
	ColAvailable:        "Disponibile",
	ColSource:           "Origine",
	ColLocation:         "Posizione",
	ColLastActivity:     "Ultima attività",
	ColPart:             "Parte",
	ColVendor:           "Vendor",
	ColProduct:          "Prodotto",
	ColVersion:          "Versione",
	ColUpdate:           "Update",
	ColEdition:          "Edizione",
	ColType:             "Tipo",
	ColNamespace:        "Namespace",
	ColQualifiers:       "Qualificatori",
	ColSubpath:          "Sottopercorso",
	ColDetection:        "Rilevamento",
	ColFixedVersion:     "Versione corretta",
	ColFixed:            "Corretto",
	ColCVSSBase:         "CVSS base",
	ColCVSSTemporal:     "CVSS temporale",
	ColIndex:            "Indice",
	ColLastSync:         "Ultima sincronizzazione",
	ColSize:             "Dimensione",
	CellYes:             "sì",
	CellNo:              "no",
	DownloadError:       "Errore durante il download: %s\n",
	DownloadProgressOf:  "download di %s: %d/%d byte\n",
	DownloadProgress:    "download di %s: %d byte\n",
	PressAnyKey:         "Premere un tasto qualsiasi per uscire",
	ProgressStartFailed: "Impossibile avviare l'avanzamento: %v",
	Initializing:        "Inizializzazione...",
	BrowsingIndex:       "Esplorazione dell'indice: %s",
}
