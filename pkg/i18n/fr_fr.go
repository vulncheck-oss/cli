package i18n

import "github.com/MakeNowJust/heredoc/v2"

// Fr is the French copy. Empty fields fall back to En.
var Fr = Copy{
	AboutInfo: heredoc.Doc(`
					La VulnCheck CLI est une interface en ligne de commande pour la VulnCheck API
					Pour en savoir plus sur nos produits, rendez-vous sur https://vulncheck.com
					Pour la documentation de l'API, rendez-vous sur https://docs.vulncheck.com
	`),
	InteractiveOnly: "Cette commande est interactive et ne peut pas s'exécuter dans un environnement CI, essayez plutôt %s",
	RootShort:       "VulnCheck CLI.",
	RootLong:        "Travaillez en toute simplicité avec la VulnCheck API.",

	CoreCommandsGroup: "Commandes principales",
	FlagHelp:          "Afficher l'aide de la commande",
	FlagJSON:          "Émettre la sortie en JSON sur stdout ; les informations et la progression sont envoyées sur stderr",
	FlagQuiet:         "Masquer les messages d'information (les erreurs et les payloads restent affichés)",
	FlagNoColor:       "Désactiver les couleurs ANSI (respecte aussi la variable d'environnement NO_COLOR)",
	FlagNoInteractive: "Désactiver les invites et confirmations de la TUI ; requis pour un usage sans interface / en CI",

	VersionShort:  "Afficher la version actuelle, la date de build et l'URL du journal des modifications",
	CommandsShort: "Afficher l'arborescence des commandes en JSON pour la découverte des fonctionnalités par les agents / skills",

	OfflineShort:          "Commandes hors ligne",
	OfflineSyncShort:      "Synchroniser les index",
	OfflineSyncLong:       "Synchroniser les index pour une utilisation hors ligne",
	OfflineSyncFlagChoose: "Demander quels index synchroniser, même si des index sont déjà en cache",
	OfflineSyncFlagAdd:    "Ajouter des index précis à synchroniser, séparés par des virgules",
	OfflineSyncFlagRemove: "Retirer des index précis de la synchronisation",
	OfflineSyncFlagPurge:  "Supprimer tous les index en cache",
	OfflineSyncFlagForce:  "Forcer la synchronisation même si l'index est à jour",
	OfflinePurlShort:      "Recherche de PURL hors ligne",
	OfflinePurlLong:       "Rechercher des données de paquets hors ligne à partir de schémas PURL",
	OfflineCpeShort:       "Recherche de CPE hors ligne",
	OfflineCpeLong:        "Rechercher des données de paquets hors ligne à partir de schémas CPE",
	OfflineCpeFlagStats:   "Afficher uniquement les statistiques",

	OfflineIpintelShort:      "Recherche IP Intel hors ligne",
	OfflineIpintelLong:       "Rechercher dans les données IP Intel hors ligne",
	OfflineIpintelAliasShort: "Recherche IP Intel hors ligne sur une période de %d jours",
	OfflineIpintelAliasLong:  "Rechercher dans les données IP Intel hors ligne sur une période de %d jours",
	IpintelFlagCountry:       "Filtrer par pays",
	IpintelFlagASN:           "Filtrer par ASN",
	IpintelFlagCIDR:          "Filtrer par CIDR",
	IpintelFlagCountryCode:   "Filtrer par code pays",
	IpintelFlagHostname:      "Filtrer par nom d'hôte",
	IpintelFlagID:            "Filtrer par identifiant",

	AuthShort:       "Authentifier vulncheck auprès du portail VulnCheck",
	AuthStatusShort: "Vérifier l'état de l'authentification",
	AuthStatusLong:  "Vérifier si vous êtes authentifié et, le cas échéant, afficher les informations du compte",
	AuthLoginShort:  "S'authentifier auprès du portail VulnCheck",
	AuthLoginLong: heredoc.Docf(`
			S'authentifier avec un compte VulnCheck.

			Le mode d'authentification par défaut passe par le navigateur web.

			Vous pouvez aussi utiliser %[1]stoken%[1]s pour indiquer directement un token émis.

			Sinon, vulncheck utilise le token d'authentification présent dans la variable d'environnement %[1]sVULNCHECK_API_TOKEN%[1]s.
			Cette méthode convient le mieux à un usage « sans interface » de vulncheck, par exemple en automatisation.
		`, "`"),
	AuthLoginExample: heredoc.Doc(`
			# Lancer l'authentification interactive
			$ vulncheck auth login

			# S'authentifier auprès de vulncheck.com en fournissant un token
			$ vulncheck auth login token vulncheck_******************
	`),
	AuthLoginErrorCI: "Cette commande est interactive et ne peut pas être exécutée dans un environnement CI, utilisez plutôt la variable d'environnement VULNCHECK_API_TOKEN",

	AuthLoginToken: "Connecter un compte VulnCheck à l'aide d'un token d'authentification",
	AuthLoginWeb:   "Se connecter à un compte VulnCheck via un navigateur web",

	AuthLogoutShort:             "Invalider et supprimer votre token d'authentification actuel",
	AuthLogoutTokenRemoved:      "Token invalidé et supprimé",
	AuthLogoutErrorFailed:       "Impossible de supprimer le token",
	AuthLogoutErrorInvalidToken: "Le token n'était pas valide, suppression de la configuration",

	FlagSaveResults:      "Enregistrer les résultats dans un fichier",
	FlagOutputJson:       "Afficher les résultats en JSON",
	FlagSpecifyFile:      "Indiquer le fichier dans lequel enregistrer les résultats",
	FlagSpecifySbomFile:  "Indiquer le fichier dans lequel enregistrer l'analyse SBOM",
	FlagSpecifySbomInput: "Indiquer un fichier SBOM existant à analyser au lieu d'en créer un à partir d'un dossier",
	FlagSpecifySbomOnly:  "Ne pas lancer d'analyse et créer uniquement un fichier SBOM",
	FlagIncludeCpes:      "Inclure et analyser les CPE",
	FlagListView:         "basic (par défaut) ou full ; full ajoute la description de chaque entrée. Transmis à l'API en tant que view",
	FlagEnrich:           "Enrichir le SBOM généré avec des métadonnées supplémentaires issues de sources locales et en ligne (par ex. proxy.golang.org, Maven Central, NPM, PyPI). Portées séparées par des virgules ; valeurs prises en charge : all, golang, java, javascript, python. Préfixez par '-' pour exclure (par ex. all,-java). Désactivé par défaut ; l'activer allonge l'exécution et nécessite un accès réseau. Ne peut pas être combiné avec --offline ni --sbom-input-file.",
	SavingResultsStart:   "Enregistrement des résultats dans %s",
	SavingResultsEnd:     "Résultats enregistrés dans %s",

	TokenShort: "Gérer les tokens",

	ListTokensShort: "Lister les tokens",
	ListTokensFull:  "Liste de %d tokens",
	BrowseTokens:    "Parcours de %d tokens, ESC ou q pour quitter, c pour créer un token",

	BrowseTokensShort: "Parcourir les tokens de manière interactive",

	CreateTokenShort:         "Créer un token",
	CreateTokenSuccess:       "Token %s créé avec succès : %s",
	CreateTokenLabelRequired: "Libellé du token manquant ou non valide",

	RemoveTokenShort:      "Supprimer un token",
	RemoveTokenSuccess:    "Token %s supprimé avec succès",
	RemoveTokenIDRequired: "ID du token manquant ou non valide",

	IndicesShort: "Afficher les index",

	ListIndicesShort:  "Lister les index",
	ListIndicesSearch: "Liste de %d index correspondant à \"%s\"",
	ListIndicesFull:   "Liste de %d index",

	BrowseIndicesShort:  "Parcourir les index",
	BrowseIndicesSearch: "Liste de %d index correspondant à \"%s\"",
	BrowseIndicesFull:   "Liste de %d index",

	IndexShort:            "Parcourir ou lister un index",
	IndexListShort:        "Lister les documents d'un index donné",
	IndexBrowseShort:      "Parcourir les documents d'un index de manière interactive",
	IndexErrorRequired:    "le nom de l'index est requis",
	IndexFlagFullResponse: "Afficher la réponse complète",

	AdvisoryShort:       "Interroger les avis au format CVE Record Format 5.2 (api /v4)",
	AdvisoryFeedsShort:  "Lister les flux d'avis disponibles pour le filtrage (GET /v4/advisory/list)",
	AdvisoryFeedsSearch: "Liste de %d flux d'avis correspondant à \"%s\"",
	AdvisoryFeedsFull:   "Liste de %d flux d'avis",
	AdvisoryListShort:   "Lister les enregistrements d'avis (GET /v4/advisory)",
	AdvisoryBrowseShort: "Parcourir les enregistrements d'avis de manière interactive (GET /v4/advisory)",
	AdvisoryFound:       "%d enregistrements d'avis sur %d",

	NvdShort:            "Interroger les endpoints compatibles avec la NVD API 2.0 (api /rest/json)",
	NvdCvesShort:        "Rechercher des CVE (GET /rest/json/cves/2.0)",
	NvdCveHistoryShort:  "Rechercher l'historique des modifications des CVE (GET /rest/json/cvehistory/2.0)",
	NvdCpesShort:        "Rechercher dans le dictionnaire CPE (GET /rest/json/cpes/2.0)",
	NvdCpeMatchShort:    "Rechercher des critères de correspondance CPE (GET /rest/json/cpematch/2.0)",
	NvdSourceShort:      "Lister les sources de données (GET /rest/json/source/2.0)",
	NvdFound:            "%d résultats sur %d",
	NvdNextCursor:       "Page suivante : --cursor %s",
	NvdFlagFullResponse: "Afficher la réponse NVD complète, y compris totalResults et nextCursor",

	PackageIntelVulnerabilityPackagesShort: "Lister les paquets affectés par une CVE",
	PackageIntelVulnerabilityPackagesLong: heredoc.Doc(`
		Lister les paquets affectés par une CVE, toutes distributions et tous écosystèmes de langages confondus.

		Une ligne par paquet, avec ce que la CVE indique pour lui : status, fixed_version,
		affected_range et remediations. Par défaut, seules les lignes affected et
		under_investigation sont listées ; --status all liste tous les statuts.

		GET /package-intel/v1/vulnerabilities/{id}/packages. Nécessite le droit d'accès
		Package Intelligence.
	`),
	PackageIntelFound:                   "%d paquets",
	PackageIntelFoundAll:                "%d paquets sur %d pages",
	PackageIntelNextCursor:              "Page suivante : --cursor %s",
	PackageIntelCoverage:                "Couverture : %d écosystèmes couverts sur %d",
	PackageIntelNotCovered:              "Non couverts : %s",
	PackageIntelFlagEcosystem:           "Uniquement ces écosystèmes, par identifiant de catalogue ou alias (option répétable ou valeurs séparées par des virgules), par ex. maven,pypi,debian",
	PackageIntelFlagStatus:              "Statuts à lister, séparés par des virgules : affected, fixed, not_affected, under_investigation, ou all (par défaut affected,under_investigation)",
	PackageIntelFlagRelease:             "Version de la distribution telle que listée par GET /package-intel/v1/ecosystems/{eco}, par ex. 22.04, 9, leap-15.6 (distributions uniquement ; ne correspond jamais à une ligne de langage)",
	PackageIntelFlagBinary:              "Une ligne par paquet binaire au lieu d'une par paquet source (distributions uniquement ; les lignes de langage ne changent pas)",
	PackageIntelFlagLimit:               "Lignes par page, de 1 à 1000 (100 par défaut dans l'API)",
	PackageIntelFlagCursor:              "Reprendre à partir d'une valeur next_cursor",
	PackageIntelFlagAll:                 "Paginer automatiquement via next_cursor et émettre un seul tableau data combiné",
	PackageIntelFlagFullResponse:        "Afficher l'enveloppe de réponse complète, y compris _meta.coverage et next_cursor",
	PackageIntelHintRoleRequired:        "votre token ne dispose pas du droit d'accès Package Intelligence.",
	PackageIntelShort:                   "Recherches Package Intelligence (api /package-intel/v1)",
	PackageIntelVulnerabilitiesShort:    "Package Intelligence par vulnérabilité (api /package-intel/v1/vulnerabilities)",
	PackageIntelFlagEntitlements:        "Canaux payants depuis lesquels vous installez, séparés par des virgules, par ex. ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts ; leurs correctifs comptent pour fixed_version",
	PackageIntelWalkStopped:             "Arrêt anticipé : l'API a répété un curseur ou envoyé une page vide ; le reste peut manquer (next_cursor %s)",
	PackageIntelEcosystemsShort:         "Catalogue Package Intelligence (api /package-intel/v1/ecosystems)",
	PackageIntelEcosystemsListShort:     "Lister les écosystèmes couverts par Package Intelligence",
	PackageIntelEcosystemsGetShort:      "Afficher un écosystème par identifiant ou alias",
	PackageIntelEcosystemsPackagesShort: "Parcourir page par page les paquets stockés d'un écosystème",
	PackageIntelEcosystemsBackupShort:   "Télécharger le jeu de données d'un écosystème",
	PackageIntelEcosystemsBackupLong: heredoc.Doc(`
		Télécharge le jeu de données d'un écosystème, dans toutes ses parties, dans
		--dir.

		Chaque partie est vérifiée avec le sha256 que l'API fournit pour elle ; une
		partie qui ne correspond pas fait échouer la commande et laisse inchangé tout
		fichier déjà présent. --urls affiche les URL de téléchargement signées au lieu
		de télécharger.

		GET /package-intel/v1/ecosystems/{eco}/backup. Nécessite le droit d'accès
		Package Intelligence.
	`),
	PackageIntelPackagesShort:    "Package Intelligence par paquet (api /package-intel/v1/packages)",
	PackageIntelPackagesGetShort: "Rechercher une version de paquet par purl ou par hash d'artefact",
	PackageIntelPackagesGetLong: heredoc.Doc(`
		Recherche une version de paquet par purl ou par la somme de contrôle d'un
		artefact. Un argument qui commence par pkg: est un purl ; tout le reste est un
		hash.

		Un résultat vide n'est pas toujours un résultat sain : lorsque l'API n'a aucun
		enregistrement pour la version, elle indique que la réponse n'est pas tranchée,
		et cette commande avertit. Par défaut, seules les vulnérabilités affected et
		under_investigation sont listées ; --status all liste tous les statuts.

		GET /package-intel/v1/packages. Nécessite le droit d'accès Package
		Intelligence.
	`),
	PackageIntelPackagesBatchShort: "Rechercher de nombreuses versions de paquets par purl ou par hash d'artefact",
	PackageIntelPackagesBatchLong: heredoc.Doc(`
		Recherche de nombreuses versions de paquets en une fois, à partir des
		arguments, de --from-file ou de stdin, une par ligne. Une entrée qui commence
		par pkg: est un purl ; tout le reste est un hash. Les entrées sont envoyées
		par lots de 100 purls ou de 1 000 hashes par requête.

		La sortie contient les enregistrements trouvés ; le nombre d'entrées sans
		correspondance va sur stderr, et --full conserve _meta.unmatched. Un purl que
		l'API ne peut pas lire, ou situé hors des écosystèmes couverts, fait échouer
		toute sa requête.

		POST /package-intel/v1/packages/batch. Nécessite le droit d'accès Package
		Intelligence.
	`),
	PackageIntelFilesShort:    "Package Intelligence par fichier (api /package-intel/v1/files)",
	PackageIntelFilesGetShort: "Rechercher des fichiers vulnérables par hash, par paquet ou par CVE",
	PackageIntelFilesGetLong: heredoc.Doc(`
		Recherche des fichiers vulnérables de l'une de ces trois façons :

		  --hash   les versions de paquets qui livrent ce fichier
		  --purl   tous les fichiers vulnérables de cette version de paquet
		  --cve    tous les fichiers qui attestent cette CVE, page par page

		--cve avec --hash ou --purl ne conserve que les correspondances qui nomment
		la CVE. --cursor, --limit et --all ne s'appliquent qu'à --cve.

		GET /package-intel/v1/files. Nécessite le droit d'accès Package
		Intelligence.
	`),
	PackageIntelFilesBatchShort:   "Rechercher de nombreux hashes de fichiers, 1 000 par requête",
	PackageIntelStatusShort:       "Afficher l'état de Package Intelligence et de chaque jeu de données",
	PackageIntelOpenAPIShort:      "Afficher le document OpenAPI de Package Intelligence",
	PackageIntelEcosystemsFound:   "%d écosystèmes",
	PackageIntelVersionsFound:     "%d versions de paquets",
	PackageIntelFilesFound:        "%d fichiers",
	PackageIntelFilesFoundAll:     "%d fichiers sur %d pages",
	PackageIntelMatch:             "Correspondance : %s",
	PackageIntelUndetermined:      "Indéterminé, jamais sain : %s",
	PackageIntelBatchSkipped:      "Non envoyés, %d purls dont le type n'est couvert par aucun écosystème (comptés sans correspondance) : %s",
	PackageIntelBatchUndetermined: "%s : indéterminé, jamais sain : %s",
	PackageIntelBackupDownloaded:  "%d fichiers téléchargés dans %s ; une partie sans sha256 n'a pas été vérifiée",
	PackageIntelUndecided:         "Non tranché (match : %s) : aucun enregistrement ne répond pour cette version, un résultat vide ne signifie donc pas qu'elle est saine",
	PackageIntelReputation:        "%[1]s est signalé comme %[2]s par %[3]s",
	PackageIntelBatchMatched:      "%d entrées trouvées sur %d",
	PackageIntelBatchUnmatched:    "%d entrées sans correspondance ; --full les liste dans _meta.unmatched",
	PackageIntelStatusNotOK:       "Package Intelligence est %s : %s",
	PackageIntelBackupInfo:        "Sauvegarde de %s : %d fichiers, générée le %s",
	PackageIntelBackupFile:        "Téléchargement de %s",
	PackageIntelBackupNoSHA256:    "%s : l'API n'a fourni aucun sha256, il n'a donc pas été vérifié",
	PackageIntelBackupComplete:    "%d fichiers téléchargés et vérifiés dans %s",
	PackageIntelFlagKind:          "Uniquement ce type : language ou os",
	PackageIntelFlagName:          "Uniquement les paquets portant ce nom",
	PackageIntelFlagNamespace:     "Uniquement les paquets de cet espace de noms",
	PackageIntelFlagBrowseCVE:     "Uniquement les paquets affectés par une CVE, par ex. CVE-2021-44228",
	PackageIntelFlagArch:          "Architecture de la distribution, par ex. amd64, x86_64 (distributions uniquement)",
	PackageIntelFlagUpdatedSince:  "Uniquement les paquets mis à jour depuis cet instant RFC 3339, par ex. 2026-12-01T00:00:00Z",
	PackageIntelFlagAlgorithm:     "Algorithme de hachage lorsque la longueur est ambiguë : md5, sha1, sha256, sha512 ou blake2b-256",
	PackageIntelFlagPackageType:   "source ou binary (distributions uniquement)",
	PackageIntelFlagFromFile:      "Lire les entrées depuis un fichier, une par ligne (commentaires # et lignes vides ignorés)",
	PackageIntelFlagHash:          "Le SHA-1, le SHA-1 de blob Git ou le SHA-256 d'un fichier",
	PackageIntelFlagPurl:          "Le purl d'une version de paquet",
	PackageIntelFlagFilesCVE:      "Un identifiant CVE, par ex. CVE-2021-44228",
	PackageIntelFlagFileEcosystem: "Uniquement les correspondances dans cet écosystème",
	PackageIntelFlagTier:          "Niveaux de preuve, séparés par des virgules : fix-commit, distro-patch, version-diff, whole-release ou all (par défaut fix-commit,distro-patch)",
	PackageIntelFlagDir:           "Répertoire de téléchargement",
	PackageIntelFlagURLs:          "Afficher les URL de téléchargement signées au lieu de télécharger",

	BackupShort: "Récupérer ou télécharger une archive complète",
	BackupLong: heredoc.Doc(`
		Récupérer ou télécharger une archive complète.

		  backup url|download <index>           v3, les enregistrements natifs de l'index
		  backup advisory url|download <feed>   v4, enregistrements CVE 5.2, un par CVE
	`),
	BackupListShort:     "Lister les index pour lesquels une sauvegarde est disponible",
	BackupListFull:      "Liste de %d sauvegardes",
	BackupUrlShort:      "Obtenir l'URL signée temporaire de la sauvegarde d'un index",
	BackupDownloadShort: "Télécharger la sauvegarde d'un index",

	BackupDownloadInfo:     "Téléchargement de la sauvegarde de %s, créée le %s",
	BackupDownloadProgress: "Téléchargement de la sauvegarde sous %s",
	BackupDownloadComplete: "Sauvegarde téléchargée avec succès",

	BackupAdvisoryShort:         "Télécharger la sauvegarde d'un flux d'avis v4",
	BackupAdvisoryOverwrite:     "%s ne comporte pas d'horodatage dans son nom ; un nouveau téléchargement le remplace",
	BackupAdvisoryListShort:     "Lister les flux d'avis pour lesquels une sauvegarde est disponible (GET /v4/backup)",
	BackupAdvisoryListFull:      "Liste de %d sauvegardes de flux d'avis",
	BackupAdvisoryUrlShort:      "Obtenir l'URL signée temporaire de la sauvegarde d'un flux d'avis (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadShort: "Télécharger la sauvegarde d'un flux d'avis (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadInfo:  "Téléchargement de la sauvegarde du flux d'avis %s",
	BackupAdvisoryErrorRequired: "le nom du flux est requis",
	BackupAdvisoryUnavailable:   "aucune sauvegarde n'est actuellement disponible pour le flux '%s'",

	CpeShort:               "Rechercher les CVE associées à un CPE donné",
	CpeExample:             "vulncheck cpe \"%s\"",
	CpeNoCves:              "Aucune CVE trouvée pour le CPE %s",
	CpeCvesFound:           "%d CVE trouvées pour le CPE %s",
	CpeErrorSchemeRequired: "le schéma CPE est requis",

	PurlShort:               "Rechercher les CVE ou vulnérabilités associées à un PURL donné",
	PurlExample:             "vulncheck purl \"%s\"",
	PurlErrorSchemeRequired: "le schéma PURL est requis",

	PurlNoVulns:    "Aucune vulnérabilité trouvée pour le PURL %s",
	PurlVulnFound:  "1 vulnérabilité trouvée pour le PURL %s",
	PurlVulnsFound: "%d vulnérabilités trouvées pour le PURL %s",
	PurlMalicious:  "le PURL %s est signalé comme malveillant (source : %s)",

	RuleShort:                 "Rechercher une règle Initial Access Intelligence donnée",
	RuleErrorRequired:         "le nom de la règle est requis",
	RuleExample:               "vulncheck rule \"%s\" \nvulncheck rule \"%s\"",
	RuleErrorRuleNameRequired: "le nom de la règle est requis",

	TagShort:                "Lister les tags IP Intelligence",
	TagExample:              "vulncheck tag \"%s\"",
	TagErrorTagNameRequired: "le nom du tag est requis",

	PdnsShort:                 "Lister les enregistrements Protective DNS d'IP Intelligence",
	PdnsExample:               "vulncheck pdns \"%s\"",
	PdnsErrorListNameRequired: "le nom de la liste est requis",

	ScanShort:                   "Analyser un répertoire à la recherche de vulnérabilités",
	ScanExample:                 "vulncheck scan /path/to/directory",
	ScanSbomStart:               "Génération du SBOM",
	ScanSbomLoad:                "Chargement du fichier SBOM %s",
	ScanSbomEnd:                 "SBOM créé",
	ScanSbomLoaded:              "Fichier SBOM chargé",
	ScanExtractPurlStart:        "Extraction des PURL",
	ScanExtractPurlEnd:          "%d PURL extraits",
	ScanScanPurlStart:           "Analyse des PURL",
	ScanScanPurlStartOffline:    "[OFFLINE] Analyse des PURL",
	ScanScanPurlProgress:        "Analyse des PURL [%d/%d]",
	ScanScanPurlProgressOffline: "[OFFLINE] Analyse des PURL [%d/%d]",
	ScanScanPurlEnd:             "Analyse des PURL : %d vulnérabilités trouvées dans %d paquets",
	ScanScanPurlEndPartial:      "Analyse des PURL : %d vulnérabilités trouvées dans %d paquets sur %d",
	ScanUnprocessed:             "%d composants sur %d n'ont pas pu être évalués et ne sont pas comptés ci-dessus :",
	ScanUnprocessedMore:         "  ...et %d de plus (voir le fichier de sortie de l'analyse pour la liste complète)",
	ScanMalicious:               "Composants signalés comme malveillants (%d) :",
	ScanScanPurlEndOffline:      "[OFFLINE] Analyse des PURL : %d vulnérabilités trouvées dans %d paquets",

	ScanScanCpeStartOffline:    "[OFFLINE] Analyse des CPE",
	ScanScanCpeProgressOffline: "[OFFLINE] Analyse des CPE [%d/%d]",
	ScanScanCpeEndOffline:      "[OFFLINE] Analyse des CPE : %d vulnérabilités trouvées dans %d",

	ScanExtractCpeStart: "Extraction des CPE",
	ScanExtractCpeEnd:   "%d CPE extraits",

	ScanVulnMetaStart: "Récupération des métadonnées des vulnérabilités",
	ScanVulnMetaEnd:   "Métadonnées des vulnérabilités récupérées",

	ScanVulnOfflineMetaStart: "[OFFLINE] Récupération des métadonnées des vulnérabilités",
	ScanVulnOfflineMetaEnd:   "[OFFLINE] Métadonnées des vulnérabilités récupérées",

	ScanVulnOfflineMetaUnavailable: "Les scores CVSS, le statut KEV et les descriptions ne sont pas disponibles, car l'index vulncheck-nvd2 n'est pas en cache. Exécutez : vulncheck offline sync --add vulncheck-nvd2",

	ScanNoCvesFound:            "Aucune vulnérabilité trouvée dans %d paquets",
	ScanBenchmark:              "Analyse terminée en %s",
	ScanErrorDirectoryRequired: "Erreur : le répertoire est requis",

	UpgradeShort: "Mettre à jour la CLI vulncheck vers la dernière version",
	UpgradeLong: heredoc.Doc(`
			Mettre à jour la CLI vulncheck vers la dernière version en téléchargeant
			et en installant le binaire adapté à votre plateforme depuis les releases GitHub.
		`),

	UpgradeLatestShort: "Mettre à jour vers la dernière version",
	UpgradeLatestLong:  "Mettre à jour la CLI vers la dernière version.",

	UpgradeStatusShort: "Vérifier l'état de la mise à jour",
	UpgradeStatusLong:  "Vérifier si une nouvelle version de la CLI est disponible.",

	ErrorUnauthorized: "Erreur : non autorisé, essayez de vous authentifier avec : vulncheck auth login",
	ErrorNoToken:      "Aucun token trouvé. Exécutez `vulncheck auth login` pour vous authentifier ou définissez la variable d'environnement `VULNCHECK_API_TOKEN`.",

	OfflineStatusShort: "Vérifier l'état de la base de données hors ligne",
	OfflineStatusLong:  "Vérifier l'état de la base de données hors ligne",

	HelpUsage:                    "Utilisation :",
	HelpAliases:                  "Alias :",
	HelpExamples:                 "Exemples :",
	HelpAvailableCommands:        "Commandes disponibles :",
	HelpAdditionalCommands:       "Commandes supplémentaires :",
	HelpFlags:                    "Options :",
	HelpGlobalFlags:              "Options globales :",
	HelpAdditionalTopics:         "Rubriques d'aide supplémentaires :",
	HelpMoreInfo:                 "Utilisez « %s » pour en savoir plus sur une commande.",
	HelpCommandShort:             "Aide sur n'importe quelle commande",
	HelpCommandLong:              "Help affiche l'aide de n'importe quelle commande de l'application.\nTapez %[1]s help [path to command] pour obtenir tous les détails.",
	CompletionShort:              "Générer le script d'autocomplétion pour le shell indiqué",
	CompletionLong:               "Génère le script d'autocomplétion de %[1]s pour le shell indiqué.\nConsultez l'aide de chaque sous-commande pour savoir comment utiliser le script généré.\n",
	CompletionShellShort:         "Générer le script d'autocomplétion pour %s",
	CompletionFlagNoDescriptions: "désactiver les descriptions de l'autocomplétion",
	CompletionBashLong:           "Génère le script d'autocomplétion pour le shell bash.\n\nCe script nécessite le paquet 'bash-completion'.\nS'il n'est pas déjà installé, vous pouvez l'installer avec le gestionnaire de paquets de votre système.\n\nPour charger l'autocomplétion dans la session shell en cours :\n\n\tsource <(%[1]s completion bash)\n\nPour charger l'autocomplétion dans chaque nouvelle session, exécutez une fois :\n\n#### Linux:\n\n\t%[1]s completion bash > /etc/bash_completion.d/%[1]s\n\n#### macOS:\n\n\t%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s\n\nVous devez ouvrir un nouveau shell pour que cette configuration prenne effet.\n",
	CompletionZshLong:            "Génère le script d'autocomplétion pour le shell zsh.\n\nSi l'autocomplétion du shell n'est pas encore activée dans votre environnement, vous devez\nl'activer. Vous pouvez exécuter une fois la commande suivante :\n\n\techo \"autoload -U compinit; compinit\" >> ~/.zshrc\n\nPour charger l'autocomplétion dans la session shell en cours :\n\n\tsource <(%[1]s completion zsh)\n\nPour charger l'autocomplétion dans chaque nouvelle session, exécutez une fois :\n\n#### Linux:\n\n\t%[1]s completion zsh > \"${fpath[1]}/_%[1]s\"\n\n#### macOS:\n\n\t%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s\n\nVous devez ouvrir un nouveau shell pour que cette configuration prenne effet.\n",
	CompletionFishLong:           "Génère le script d'autocomplétion pour le shell fish.\n\nPour charger l'autocomplétion dans la session shell en cours :\n\n\t%[1]s completion fish | source\n\nPour charger l'autocomplétion dans chaque nouvelle session, exécutez une fois :\n\n\t%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish\n\nVous devez ouvrir un nouveau shell pour que cette configuration prenne effet.\n",
	CompletionPowershellLong:     "Génère le script d'autocomplétion pour PowerShell.\n\nPour charger l'autocomplétion dans la session shell en cours :\n\n\t%[1]s completion powershell | Out-String | Invoke-Expression\n\nPour charger l'autocomplétion dans chaque nouvelle session, ajoutez la sortie de la commande\nci-dessus à votre profil PowerShell.\n",

	// Advisory query flags and validation.
	AdvisoryFlagFeed:            "Filtrer par nom de flux d'avis (voir 'vulncheck advisory feeds')",
	AdvisoryFlagCve:             "Filtrer par identifiant CVE, par ex. CVE-2019-12255",
	AdvisoryFlagVendor:          "Filtrer par nom d'éditeur",
	AdvisoryFlagProduct:         "Filtrer par nom de produit",
	AdvisoryFlagPlatform:        "Filtrer par système d'exploitation ou plateforme",
	AdvisoryFlagVersion:         "Filtrer par version du produit (compatible semver)",
	AdvisoryFlagCpe:             "Filtrer par CPE",
	AdvisoryFlagPurl:            "Filtrer par URL de paquet",
	AdvisoryFlagPackageName:     "Filtrer par nom de paquet",
	AdvisoryFlagReferenceURL:    "Filtrer par URL de référence",
	AdvisoryFlagReferenceTag:    "Filtrer par tag de référence",
	AdvisoryFlagDescriptionLang: "Filtrer par langue de la description",
	AdvisoryFlagUpdatedAfter:    "Mis à jour après une date RFC3339 ou une expression de date, par ex. now-30d",
	AdvisoryFlagUpdatedBefore:   "Mis à jour avant une date RFC3339 ou une expression de date",
	AdvisoryFlagLimit:           "Enregistrements par page (max. %d, par défaut %d) ; ignoré avec --all",
	AdvisoryFlagPage:            "Numéro de page ; page x limite ne peut pas dépasser 10000",
	AdvisoryFlagCursor:          "Reprendre à partir d'une valeur next_cursor émise par --full ; le seul moyen de dépasser la fenêtre de résultats sans --all",
	AdvisoryFlagStartCursor:     "Démarrer la pagination par curseur, pour que --full indique un next_cursor à partir duquel reprendre",
	AdvisoryFlagAll:             "Paginer automatiquement par curseur avec la taille de page maximale (%d) et émettre tous les enregistrements correspondants ; incompatible avec --page",
	AdvisoryFlagFull:            "Afficher l'enveloppe de réponse complète, y compris _meta",
	AdvisoryAllWithPage:         "--all ne peut pas être combiné avec --page ; --all parcourt toutes les pages par curseur",
	AdvisoryAllWithCursor:       "--all ne peut pas être combiné avec --cursor ou --start-cursor ; il gère lui-même la pagination par curseur",
	AdvisoryAllWithLimit:        "--all ne peut pas être combiné avec --limit %d ; il parcourt toujours avec la taille de page maximale de %d",
	FeedNotFound:                "le flux d'avis '%s' n'existe pas",
	FeedNotFoundSuggest:         "le flux d'avis '%s' n'existe pas ; vouliez-vous dire : %s",
	FeedNotFoundPrompt:          "Le flux d'avis '%s' n'existe pas. Vouliez-vous dire l'un de ceux-ci ?",
	IndexNotFound:               "l'index '%s' n'existe pas",
	IndexNotFoundSuggest:        "l'index '%s' n'existe pas ; vouliez-vous dire : %s",
	IndexNotFoundPrompt:         "L'index '%s' n'existe pas. Vouliez-vous dire l'un de ceux-ci ?",
	IndexNameRequired:           "le nom de l'index est requis",
	IndexInvalidFlagValue:       "valeur non valide pour --%s : %v",
	IndexFlagAll:                "Paginer automatiquement via next_cursor et émettre un seul tableau data combiné",

	// Labels for key/value output (r.Stat).
	StatPagesWalked:     "Pages parcourues",
	StatPageSize:        "Taille de page",
	StatPage:            "Page",
	StatPageOf:          "%d sur %d",
	StatLimit:           "Limite",
	StatNextCursor:      "Curseur suivant",
	StatResultsFound:    "Résultats trouvés",
	StatResultsFiltered: "Résultats trouvés/filtrés",
	StatSearchDuration:  "Durée de la recherche",
	StatSeconds:         "%.2f secondes",
	StatVulnsFound:      "Vulnérabilités trouvées",
	StatTokenSource:     "Source du token",
	StatFeed:            "Flux",
	StatCorpus:          "Corpus",
	StatFormat:          "Format",
	StatExpires:         "Expire",
	StatFilename:        "Nom du fichier",
	StatDateAdded:       "Date d'ajout",

	// Batch lookups and lookup flags.
	BatchRequiresJSON: "les recherches %s par lot nécessitent la sortie --json",
	FlagFromFileCPE:   "Lire les CPE depuis un fichier, un par ligne (les commentaires # et les lignes vides sont ignorés)",
	FlagFromFilePURL:  "Lire les PURL depuis un fichier, un par ligne (les commentaires # et les lignes vides sont ignorés)",
	FlagFromFileList:  "Lire les noms de listes depuis un fichier, un par ligne",
	FlagFromFileTag:   "Lire les noms de tags depuis un fichier, un par ligne",
	RuleResults:       "Résultats",
	RuleFlagTable:     "Afficher sous forme de tableau",

	// NVD flags.
	NvdFlagResultsPerPage:    "Résultats par page (le maximum du point de terminaison est aussi sa valeur par défaut)",
	NvdFlagStartIndex:        "Décalage, à partir de zéro, du premier résultat",
	NvdFlagCursor:            "Pagination par curseur : passez \"\" pour la première page, puis le nextCursor de chaque réponse (voir --full)",
	NvdFlagLastModStart:      "Dernière modification à partir de cette date, ISO-8601. Nécessite --last-mod-end-date",
	NvdFlagLastModEnd:        "Dernière modification jusqu'à cette date, ISO-8601. Nécessite --last-mod-start-date",
	NvdFlagCveID:             "Un seul identifiant CVE, par ex. CVE-2021-44228",
	NvdFlagCveIDs:            "Identifiants CVE séparés par des virgules",
	NvdFlagCpeName:           "Un nom CPE 2.3 complet ; les CVE dont les configurations y correspondent",
	NvdFlagIsVulnerable:      "Uniquement les CVE où --cpe-name est marqué vulnérable",
	NvdFlagVirtualMatch:      "Un nom ou préfixe CPE 2.3 comparé aux critères de configuration",
	NvdFlagVersionStart:      "Borne inférieure de version ; nécessite --virtual-match-string et --version-start-type",
	NvdFlagVersionEnd:        "Borne supérieure de version ; nécessite --virtual-match-string et --version-end-type",
	NvdFlagBoundType:         "including ou excluding",
	NvdFlagVulnStatuses:      "Valeurs vulnStatus séparées par des virgules, par ex. Analyzed,Modified",
	NvdFlagCveTag:            "disputed, unsupported-when-assigned ou exclusively-hosted-service",
	NvdFlagNoRejected:        "Exclure les CVE rejetées",
	NvdFlagHasKev:            "Uniquement les CVE du catalogue KEV de la CISA",
	NvdFlagVcVulnerableCPEs:  "Inclure dans chaque enregistrement la liste plate vcVulnerableCPEs de VulnCheck",
	NvdFlagPubStart:          "Publié à partir de cette date, ISO-8601. Nécessite --pub-end-date",
	NvdFlagPubEnd:            "Publié jusqu'à cette date, ISO-8601. Nécessite --pub-start-date",
	NvdFlagSourceIdentifier:  "Uniquement les CVE de cette source, par ex. cve@mitre.org",
	NvdFlagHistoryCveID:      "Uniquement les modifications de cette CVE",
	NvdFlagEventName:         "Uniquement les modifications de ce type, par ex. \"CVE Modified\"",
	NvdFlagChangeStart:       "Modifié à partir de cette date, ISO-8601. Nécessite --change-end-date",
	NvdFlagChangeEnd:         "Modifié jusqu'à cette date, ISO-8601. Nécessite --change-start-date",
	NvdFlagCpeNameID:         "Une seule entrée du dictionnaire, par son UUID NVD",
	NvdFlagCpeMatchString:    "Un nom ou préfixe CPE 2.3, par ex. cpe:2.3:a:apache:log4j",
	NvdFlagMatchCriteriaCpes: "Les noms CPE vers lesquels ce UUID de critères de correspondance se résout",
	NvdFlagCpeMatchCveID:     "Les critères de correspondance des configurations de cette CVE",
	NvdFlagMatchCriteriaID:   "Un seul critère de correspondance, par son UUID NVD",
	NvdFlagSourceOnly:        "Uniquement la source portant cet identifiant, par ex. cve@mitre.org",

	// Offline lookups and sync.
	OfflineIndexRequired:     "l'index %s est nécessaire pour continuer",
	OfflineSearching:         "Recherche dans l'index %s, mis à jour le %s",
	OfflinePurlUnsupportedOS: "les recherches PURL hors ligne ne sont pas encore prises en charge pour ce système d'exploitation ; veuillez contacter support@vulncheck.com",
	IpintelTimeframeRequired: "nécessite un argument de période : la période (3d, 10d ou 30d)",
	IpintelTimeframeInvalid:  "période non valide : %s. Valeurs possibles : %v",
	IpintelFilterRequired:    "nécessite au moins une option de filtre",
	IpintelNotCached:         "l'index ipintel-%s est nécessaire pour cette commande et n'est pas en cache",
	IpintelResultLine:        "%2d. IP : %-15s Pays : %-15s ASN : %-10s ID : %s",
	SyncUnexpectedArg:        "argument inattendu %q ; utilisez --add %s pour synchroniser cet index",
	SyncPurged:               "Tous les index en cache ont été supprimés.",
	SyncNothing:              "aucun index à synchroniser ; passez --add <name> (répétable), --remove <name> ou --purge",
	SyncSelect:               "Sélectionnez les index à synchroniser",
	SyncCompleted:            "Synchronisation terminée en : %s",
	SyncNotCached:            "l'index %s est nécessaire et n'est pas encore en cache ; exécutez d'abord `vulncheck offline sync --add %s`",
	SyncPrompt:               "L'index %s est nécessaire et n'est pas encore en cache. Voulez-vous le télécharger ?",
	PackagesExpectOneCVE:     "un identifiant CVE attendu, %d reçus",

	// Authentication.
	LoginInvalidChoice:       "Choix non valide",
	LoginTokenPrompt:         "Saisissez votre token d'authentification",
	LoginTokenVerifyFailed:   "Échec de la vérification du token : %v",
	LoginTokenInvalid:        "Le token indiqué n'est pas valide",
	LoginWebUnavailable:      "cette méthode n'est pas disponible, essayez vulncheck auth login token",
	LoginWebLaunching:        "Tentative d'ouverture de console.vulncheck.com dans votre navigateur...",
	LoginWebAwaiting:         " En attente de vérification...",
	LoginWebDenied:           "demande refusée",
	LoginEnvSet:              "%s est définie : la CLI s'authentifie déjà avec elle et `auth login` serait sans effet",
	LoginEnvSetShadowedHint:  "un autre token est déjà enregistré dans votre fichier de configuration. Pour l'utiliser, %s, ou continuez à utiliser le token de l'environnement tel quel.",
	LoginEnvSetHint:          "rien à faire si c'est le token que vous voulez. Pour enregistrer plutôt un autre identifiant dans le fichier de configuration, %s d'abord.",
	LoginSelectMethod:        "Sélectionnez une méthode d'authentification",
	LoginMethodWeb:           "Se connecter avec un navigateur web (ne fonctionne pas avec Safari)",
	LoginMethodToken:         "Coller un token d'authentification",
	LoginSelectFailed:        "Impossible de sélectionner la méthode d'authentification : %v",
	LoginExistingToken:       "Vous avez déjà un token enregistré. Voulez-vous d'abord l'invalider ?",
	Yes:                      "Oui",
	No:                       "Non",
	LoginRemoveFailed:        "Impossible de supprimer le token de la configuration",
	LoginTokenRemovedInvalid: "Le token n'était pas valide, suppression de la configuration",
	LoginTokenInvalidated:    "Token invalidé avec succès",
	LoginVerifying:           " Vérification du token...",
	LoginVerifiedEnv:         "Vérifié en tant que %s (%s) avec le token de %s ; fichier de configuration non modifié",
	LoginSaveFailed:          "Impossible d'enregistrer le token : %v",
	LoginAuthenticated:       "Authentifié en tant que %s (%s)",
	LogoutEnvSet:             "%s est définie ; `auth logout` ne peut pas supprimer une variable d'environnement",
	LogoutEnvSetShadowedHint: "pour révoquer et supprimer le token enregistré dans votre fichier de configuration, %s, puis exécutez de nouveau `vulncheck auth logout`.",
	LogoutEnvSetHint:         "pour ne plus l'utiliser, %s ; révoquez-le avec `vulncheck token remove <id>` s'il ne doit plus fonctionner.",
	AuthStatusEnvVar:         "variable d'environnement %s",
	AuthStatusConfigFile:     "fichier de configuration",
	AuthStatusTokenRejected:  "token rejeté par le serveur",
	AuthStatusOverriding:     "%s remplace un autre token enregistré dans votre fichier de configuration.",
	UnsetHintOne:             "retirez %s de votre environnement",
	UnsetHintMany:            "retirez %s et %s de votre environnement",
	AuthHintShadowed:         "le token utilisé provient de %s, qui remplace l'autre token enregistré dans votre fichier de configuration. Pour utiliser celui enregistré, %s.",
	AuthHintEnvNotConfig:     "le token utilisé provient de %s, et non de votre fichier de configuration.",
	AuthHintEnv:              "le token utilisé provient de %s.",
	HintLabel:                "astuce : %s\n",
	AuthHelpGitHubActions:    "vulncheck : Pour utiliser la CLI VulnCheck dans un workflow GitHub Actions, définissez la variable d'environnement VULNCHECK_API_TOKEN. Exemple :\n  env:\n    VULNCHECK_API_TOKEN: ${{ secrets.VULNCHECK_API_TOKEN }}\nRemplacez par le nom de votre propre secret ; vulncheck-oss/action utilise VC_TOKEN, qui est toujours accepté.\nNotez qu'un secret inexistant est remplacé par une chaîne vide, ce qui équivaut ici à l'absence de token.\n",
	AuthHelpCI:               "vulncheck : Pour utiliser la CLI VulnCheck dans une automatisation, définissez la variable d'environnement VULNCHECK_API_TOKEN.\n",
	AuthHelpDefault:          "Pour commencer avec la CLI VulnCheck, exécutez : vulncheck auth login\nVous pouvez aussi renseigner la variable d'environnement VULNCHECK_API_TOKEN avec un token VulnCheck obtenu sur le portail VulnCheck, à l'adresse https://console.vulncheck.com/token.\n",

	// Error messages the classifier gives API and network failures.
	ErrCancelled:         "annulé",
	ErrUnauthorizedToken: "non autorisé : token manquant ou non valide",
	ErrPaymentRequired:   "paiement requis : ce point de terminaison n'est pas inclus dans votre abonnement",
	ErrForbidden:         "interdit : le token n'a pas l'autorisation pour cette ressource",
	ErrNotFound:          "introuvable",
	ErrRateLimited:       "limite de requêtes dépassée ; veuillez réessayer plus tard",
	ErrNetwork:           "erreur réseau : %s",
	ErrRequestFailed:     "échec de la requête : %s",
	ErrDNS:               "échec de la résolution DNS : %s",

	// Scan.
	ScanEnrichWithInput: "--enrich est sans effet lors de la lecture d'un SBOM existant via --sbom-input-file",
	ScanEnrichOffline:   "--enrich nécessite un accès réseau et ne peut pas être combiné avec --offline",
	ScanLoadingSbom:     "Chargement du SBOM depuis %s",
	ScanLoadedSbom:      "SBOM chargé depuis %s",
	ScanCpeOnlineSoon:   "L'extraction et l'analyse des CPE en mode en ligne arrivent bientôt",
	ScanSavingSbom:      "Enregistrement du SBOM dans %s",
	ScanSbomSaved:       "SBOM enregistré dans %s",
	ScanSavingResults:   "Enregistrement des résultats dans %s",
	ScanResultsSaved:    "Résultats enregistrés dans %s",
	ScanSbomOnlyDone:    "Génération du SBOM terminée avec succès",
	ScanFlagOffline:     "Utiliser le mode hors ligne pour trouver les CVE ; nécessite des index en cache",
	ScanFlagOfflineMeta: "À utiliser avec le mode hors ligne pour renseigner les métadonnées CVE ; nécessite l'index vulncheck-nvd2 en cache",
	ScanFlagWarnOnIndex: "Lorsqu'un index n'est pas présent localement, afficher un avertissement au lieu de s'arrêter",
	ScanFlagDisableUI:   "Désactiver les éléments d'interface interactifs (barres de progression, indicateurs d'activité)",

	// Tokens.
	TokenFlagAllowStdout:    "Inclure le token nouvellement créé dans le JSON de stdout. Désactivé par défaut : le token est écrit sur stderr sur sa propre ligne, pour qu'une capture `> file.json` ne contienne jamais le secret.",
	TokenFlagLimit:          "Taille de page ; 0 utilise la valeur par défaut du serveur",
	TokenFlagPage:           "Numéro de page à partir de 1 ; 0 commence à la première page",
	TokenFlagAll:            "Paginer automatiquement sur toutes les pages et émettre une liste combinée",
	TokenBrowseNeedsTTY:     "token browse nécessite un terminal interactif ; utilisez plutôt `vulncheck token list --json`",
	TokenNotFound:           "token sélectionné introuvable",
	TokenLabelPrompt:        "Saisissez un libellé pour le nouveau token",
	TokenCreated:            "Token créé",
	TokenCopyNow:            "Votre nouveau token (copiez-le maintenant, il ne sera plus affiché) :",
	PressEnter:              "Appuyez sur Entrée pour continuer...",
	TokenDetails:            "Détails du token",
	LabelSource:             "Source :",
	LabelLocation:           "Emplacement :",
	LabelLastActivity:       "Dernière activité :",
	TokenChooseAction:       "Choisissez une action",
	TokenActionBack:         "Revenir à la liste des tokens",
	TokenActionDelete:       "Supprimer le token",
	TokenActionQuit:         "Quitter",
	TokenInvalidAction:      "action non valide",
	TokenDeleteConfirm:      "Voulez-vous vraiment supprimer le token %s ?",
	TokenDeleteIrreversible: "Cette action est irréversible.",

	// Upgrade.
	UpgradeFlagForce:              "Forcer la mise à niveau même si la dernière version est déjà installée",
	UpgradeFlagVersion:            "Mettre à niveau vers une version précise (par ex. 1.0.0)",
	UpgradeFetchLatestFailed:      "impossible de récupérer la dernière version publiée : %v",
	UpgradeFetchVersionFailed:     "impossible de récupérer la version publiée %s : %v",
	UpgradeInvalidCurrent:         "version actuelle non valide : %v",
	UpgradeInvalidLatest:          "dernière version non valide : %v",
	UpgradePlatformAssetFailed:    "impossible de déterminer l'asset de la plateforme : %v",
	UpgradeAssetNotFound:          "asset %s introuvable dans la version publiée %s",
	UpgradeInstallFailed:          "échec du téléchargement et de l'installation : %v",
	UpgradeFromDev:                "🔄 Mise à niveau d'un build de développement vers %s...\n",
	UpgradeFromTo:                 "🔄 Mise à niveau de %s vers %s...\n",
	UpgradeForceFromDev:           "🔄 Mise à niveau forcée d'un build de développement vers %s...\n",
	UpgradeForceFromTo:            "🔄 Mise à niveau forcée de %s vers %s...\n",
	UpgradeAlreadyLatest:          "✅ Déjà à la dernière version (%s)\n",
	UpgradeSuccess:                "✅ Mise à niveau vers la version %s réussie !\n",
	UpgradeChangelog:              "🔗 Journal des modifications : https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeDownloading:            "📥 Téléchargement de %s...\n",
	UpgradeChecksumVerified:       "🔒 Somme de contrôle SHA-256 vérifiée\n",
	UpgradeExtracting:             "📦 Extraction de %s...\n",
	UpgradeBackupCreated:          "💾 Sauvegarde créée dans %s\n",
	UpgradeInstalling:             "🔧 Installation du nouveau binaire...\n",
	UpgradeInitiated:              "✅ Mise à niveau lancée. Le binaire sera remplacé dans un instant.\n",
	UpgradeCheckingCurrent:        "Vérification de la version actuelle",
	UpgradeCurrentDev:             "Version actuelle : %s (build de développement)",
	UpgradeCurrent:                "Version actuelle : %s",
	UpgradeFetchingLatest:         "Récupération de la dernière version publiée sur GitHub",
	UpgradeLatestAvailable:        "Dernière version disponible : %s",
	UpgradeCheckingPlatform:       "Vérification de la compatibilité de la plateforme",
	UpgradePlatformUnavailable:    "Version spécifique à la plateforme (%s) non disponible",
	UpgradePlatformFound:          "Asset de la plateforme trouvé : %s",
	UpgradePlatformUnavailableFor: "⚠️  Version spécifique à la plateforme (%s) non disponible pour la version %s\n",
	UpgradeLatestStable:           "💡 La dernière version stable est %s\n",
	UpgradeReleaseNotes:           "🔗 Notes de version : https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeRunLatestInstall:       "💡 Exécutez 'vulncheck upgrade latest' pour installer la dernière version stable",
	UpgradeAvailable:              "⬆️  Mise à jour disponible ! Vous pouvez passer de %s à %s\n",
	UpgradeRunLatestUpdate:        "💡 Exécutez 'vulncheck upgrade latest' pour passer à la dernière version",
	UpgradeRunningLatest:          "✅ Vous utilisez la dernière version (%s)\n",
	UpgradeRunningNewer:           "🚧 Vous utilisez une version (%s) plus récente que la dernière publiée (%s)\n",

	// Table column headers and other terminal UI text.
	ColName:             "Nom",
	ColTitle:            "Titre",
	ColDescription:      "Description",
	ColBackup:           "Sauvegarde",
	ColWritten:          "Écrit",
	ColFeed:             "Flux",
	ColAffected:         "Concernés",
	ColRefs:             "Réf.",
	ColUpdated:          "Mis à jour",
	ColAvailable:        "Disponible",
	ColSource:           "Source",
	ColLocation:         "Emplacement",
	ColLastActivity:     "Dernière activité",
	ColPart:             "Partie",
	ColVendor:           "Éditeur",
	ColProduct:          "Produit",
	ColVersion:          "Version",
	ColUpdate:           "Mise à jour",
	ColEdition:          "Édition",
	ColType:             "Type",
	ColNamespace:        "Espace de noms",
	ColQualifiers:       "Qualificateurs",
	ColSubpath:          "Sous-chemin",
	ColDetection:        "Détection",
	ColFixedVersion:     "Version corrigée",
	ColFixed:            "Corrigé",
	ColCVSSBase:         "CVSS de base",
	ColCVSSTemporal:     "CVSS temporel",
	ColIndex:            "Index",
	ColLastSync:         "Dernière synchro",
	ColSize:             "Taille",
	CellYes:             "oui",
	CellNo:              "non",
	DownloadError:       "Erreur de téléchargement : %s\n",
	DownloadProgressOf:  "téléchargement de %s : %d/%d octets\n",
	DownloadProgress:    "téléchargement de %s : %d octets\n",
	PressAnyKey:         "Appuyez sur une touche pour quitter",
	ProgressStartFailed: "Impossible de démarrer la progression : %v",
	Initializing:        "Initialisation...",
	BrowsingIndex:       "Parcours de l'index : %s",
}
