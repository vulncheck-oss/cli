package i18n

import "github.com/MakeNowJust/heredoc/v2"

// Es is the Spanish (Spain) copy. Empty fields fall back to En.
var Es = Copy{
	AboutInfo: heredoc.Doc(`
					La VulnCheck CLI es una interfaz de línea de comandos para la VulnCheck API
					Para obtener más información sobre nuestros productos, visite https://vulncheck.com
					Para consultar la documentación de la API, visite https://docs.vulncheck.com
	`),
	InteractiveOnly: "Este comando es interactivo y no se puede ejecutar en un entorno de CI; pruebe %s en su lugar",
	RootShort:       "VulnCheck CLI.",
	RootLong:        "Trabaje sin complicaciones con la VulnCheck API.",

	CoreCommandsGroup: "Comandos principales",
	FlagHelp:          "Mostrar la ayuda del comando",
	FlagJSON:          "Emitir la salida como JSON en stdout; la información y el progreso se envían a stderr",
	FlagQuiet:         "Suprimir la salida informativa (los errores y las cargas se siguen mostrando)",
	FlagNoColor:       "Desactivar la salida en color ANSI (también respeta la variable de entorno NO_COLOR)",
	FlagNoInteractive: "Desactivar las solicitudes y confirmaciones de la TUI; obligatorio para el uso sin interfaz o en CI",

	VersionShort:  "Mostrar la versión actual, la fecha de compilación y la URL del registro de cambios",
	CommandsShort: "Imprimir el árbol de comandos como JSON para que agentes y skills descubran las capacidades",

	OfflineShort:          "Comandos offline",
	OfflineSyncShort:      "Sincronizar índices",
	OfflineSyncLong:       "Sincronizar índices para su uso offline",
	OfflineSyncFlagChoose: "Preguntar qué índices sincronizar, aunque ya haya índices en caché",
	OfflineSyncFlagAdd:    "Añadir índices concretos a la sincronización, separados por comas",
	OfflineSyncFlagRemove: "Quitar índices concretos de la sincronización",
	OfflineSyncFlagPurge:  "Eliminar todos los índices en caché",
	OfflineSyncFlagForce:  "Forzar la sincronización aunque el índice esté actualizado",
	OfflinePurlShort:      "Consulta de PURL offline",
	OfflinePurlLong:       "Buscar datos de paquetes offline mediante esquemas PURL",
	OfflineCpeShort:       "Consulta de CPE offline",
	OfflineCpeLong:        "Buscar datos de paquetes offline mediante esquemas CPE",
	OfflineCpeFlagStats:   "Mostrar solo estadísticas",

	OfflineIpintelShort:      "Búsqueda offline de IP Intel",
	OfflineIpintelLong:       "Buscar datos de IP Intel offline",
	OfflineIpintelAliasShort: "Búsqueda offline de IP Intel para un periodo de %d días",
	OfflineIpintelAliasLong:  "Buscar datos de IP Intel offline para un periodo de %d días",
	IpintelFlagCountry:       "Filtrar por país",
	IpintelFlagASN:           "Filtrar por ASN",
	IpintelFlagCIDR:          "Filtrar por CIDR",
	IpintelFlagCountryCode:   "Filtrar por código de país",
	IpintelFlagHostname:      "Filtrar por nombre de host",
	IpintelFlagID:            "Filtrar por ID",

	AuthShort:       "Autenticar vulncheck en el portal de VulnCheck",
	AuthStatusShort: "Comprobar el estado de la autenticación",
	AuthStatusLong:  "Comprobar si está autenticado y, en ese caso, mostrar la información de la cuenta",
	AuthLoginShort:  "Autenticarse en el portal de VulnCheck",
	AuthLoginLong: heredoc.Docf(`
			Autenticarse con una cuenta de VulnCheck.

			El modo de autenticación predeterminado es un flujo basado en el navegador web.

			Como alternativa, utilice %[1]stoken%[1]s para especificar directamente un token emitido.

			Como alternativa, vulncheck utilizará el token de autenticación de la variable de entorno %[1]sVULNCHECK_API_TOKEN%[1]s.
			Este método es el más adecuado para el uso de vulncheck sin interfaz (headless), como en la automatización.
		`, "`"),
	AuthLoginExample: heredoc.Doc(`
			# Iniciar la autenticación interactiva
			$ vulncheck auth login

			# Autenticarse en vulncheck.com pasando un token
			$ vulncheck auth login token vulncheck_******************
	`),
	AuthLoginErrorCI: "Este comando es interactivo y no se puede ejecutar en un entorno de CI; utilice en su lugar la variable de entorno VULNCHECK_API_TOKEN",

	AuthLoginToken: "Conectar una cuenta de VulnCheck mediante un token de autenticación",
	AuthLoginWeb:   "Iniciar sesión con una cuenta de VulnCheck mediante un navegador web",

	AuthLogoutShort:             "Invalidar y eliminar su token de autenticación actual",
	AuthLogoutTokenRemoved:      "Token invalidado y eliminado",
	AuthLogoutErrorFailed:       "No se pudo eliminar el token",
	AuthLogoutErrorInvalidToken: "El token no era válido; se eliminará de la configuración",

	FlagSaveResults:      "Guardar los resultados en un archivo",
	FlagOutputJson:       "Mostrar los resultados en JSON",
	FlagSpecifyFile:      "Especificar el archivo en el que guardar los resultados",
	FlagSpecifySbomFile:  "Especificar el archivo en el que guardar el SBOM del análisis",
	FlagSpecifySbomInput: "Especificar un archivo SBOM existente para analizarlo en lugar de crear uno a partir de una carpeta",
	FlagSpecifySbomOnly:  "No ejecutar el análisis y crear solo un archivo SBOM",
	FlagIncludeCpes:      "Incluir y analizar CPE",
	FlagListView:         "basic (el valor predeterminado) o full; full añade la descripción de cada entrada. Se pasa a la API como view",
	FlagEnrich:           "Enriquecer el SBOM generado con metadatos adicionales de fuentes locales y en línea (p. ej., proxy.golang.org, Maven Central, NPM, PyPI). Ámbitos separados por comas; valores admitidos: all, golang, java, javascript, python. Añada el prefijo '-' para excluir uno (p. ej., all,-java). Desactivado de forma predeterminada; activarlo aumenta el tiempo de ejecución y requiere acceso a la red. No se puede combinar con --offline ni con --sbom-input-file.",
	SavingResultsStart:   "Guardando los resultados en %s",
	SavingResultsEnd:     "Resultados guardados en %s",

	TokenShort: "Gestionar tokens",

	ListTokensShort: "Enumerar tokens",
	ListTokensFull:  "Mostrando %d tokens",
	BrowseTokens:    "Explorando %d tokens; ESC o q para salir, c para crear un token",

	BrowseTokensShort: "Explorar tokens de forma interactiva",

	CreateTokenShort:         "Crear un token",
	CreateTokenSuccess:       "Token %s creado correctamente: %s",
	CreateTokenLabelRequired: "Falta la etiqueta del token o no es válida",

	RemoveTokenShort:      "Eliminar un token",
	RemoveTokenSuccess:    "Token %s eliminado correctamente",
	RemoveTokenIDRequired: "Falta el ID del token o no es válido",

	IndicesShort: "Ver índices",

	ListIndicesShort:  "Enumerar índices",
	ListIndicesSearch: "Mostrando %d índices para la búsqueda \"%s\"",
	ListIndicesFull:   "Mostrando %d índices",

	BrowseIndicesShort:  "Explorar índices",
	BrowseIndicesSearch: "Mostrando %d índices para la búsqueda \"%s\"",
	BrowseIndicesFull:   "Mostrando %d índices",

	IndexShort:            "Explorar o enumerar un índice",
	IndexListShort:        "Enumerar los documentos de un índice especificado",
	IndexBrowseShort:      "Explorar los documentos de un índice de forma interactiva",
	IndexErrorRequired:    "el nombre del índice es obligatorio",
	IndexFlagFullResponse: "Mostrar la respuesta completa",

	AdvisoryShort:       "Consultar avisos en CVE Record Format 5.2 (api /v4)",
	AdvisoryFeedsShort:  "Enumerar los feeds de avisos disponibles para filtrar (GET /v4/advisory/list)",
	AdvisoryFeedsSearch: "Mostrando %d feeds de avisos para la búsqueda \"%s\"",
	AdvisoryFeedsFull:   "Mostrando %d feeds de avisos",
	AdvisoryListShort:   "Enumerar registros de avisos (GET /v4/advisory)",
	AdvisoryBrowseShort: "Explorar registros de avisos de forma interactiva (GET /v4/advisory)",
	AdvisoryFound:       "%d de %d registros de avisos",

	NvdShort:            "Consultar los endpoints compatibles con la API 2.0 de NVD (api /rest/json)",
	NvdCvesShort:        "Buscar CVE (GET /rest/json/cves/2.0)",
	NvdCveHistoryShort:  "Buscar en el historial de cambios de CVE (GET /rest/json/cvehistory/2.0)",
	NvdCpesShort:        "Buscar en el diccionario de CPE (GET /rest/json/cpes/2.0)",
	NvdCpeMatchShort:    "Buscar criterios de coincidencia de CPE (GET /rest/json/cpematch/2.0)",
	NvdSourceShort:      "Enumerar fuentes de datos (GET /rest/json/source/2.0)",
	NvdFound:            "%d de %d resultados",
	NvdNextCursor:       "Página siguiente: --cursor %s",
	NvdFlagFullResponse: "Mostrar la respuesta completa de NVD, incluidos totalResults y nextCursor",

	PackageIntelVulnerabilityPackagesShort: "Enumerar los paquetes afectados por un CVE",
	PackageIntelVulnerabilityPackagesLong: heredoc.Doc(`
		Enumerar los paquetes a los que afecta un CVE, en distribuciones y ecosistemas de lenguajes.

		Una fila por paquete con lo que el CVE indica para él: status, fixed_version,
		affected_range y remediations. De forma predeterminada solo se muestran las filas
		affected y under_investigation; --status all muestra todos los estados.

		GET /package-intel/v1/vulnerabilities/{id}/packages. Requiere el derecho de
		acceso a Package Intelligence.
	`),
	PackageIntelFound:                   "%d paquetes",
	PackageIntelFoundAll:                "%d paquetes en %d páginas",
	PackageIntelNextCursor:              "Página siguiente: --cursor %s",
	PackageIntelCoverage:                "Cobertura: %d de %d ecosistemas cubiertos",
	PackageIntelNotCovered:              "Sin cobertura: %s",
	PackageIntelFlagEcosystem:           "Solo estos ecosistemas, por id de catálogo o alias (repetible o separados por comas), p. ej. maven,pypi,debian",
	PackageIntelFlagStatus:              "Estados que mostrar, separados por comas: affected, fixed, not_affected, under_investigation o all (predeterminado: affected,under_investigation)",
	PackageIntelFlagRelease:             "Versión de la distribución tal como la enumera GET /package-intel/v1/ecosystems/{eco}, p. ej. 22.04, 9, leap-15.6 (solo distribuciones; nunca coincide con una fila de lenguaje)",
	PackageIntelFlagBinary:              "Una fila por paquete binario en lugar de por paquete fuente (solo distribuciones; las filas de lenguajes no cambian)",
	PackageIntelFlagLimit:               "Filas por página, de 1 a 1000 (100 de forma predeterminada en la API)",
	PackageIntelFlagCursor:              "Continuar desde un valor de next_cursor",
	PackageIntelFlagAll:                 "Paginar automáticamente mediante next_cursor y emitir un único array data combinado",
	PackageIntelFlagFullResponse:        "Mostrar la respuesta completa con su envoltorio, incluidos _meta.coverage y next_cursor",
	PackageIntelHintRoleRequired:        "su token no tiene el derecho de acceso a Package Intelligence.",
	PackageIntelShort:                   "Consultas de Package Intelligence (api /package-intel/v1)",
	PackageIntelVulnerabilitiesShort:    "Package Intelligence por vulnerabilidad (api /package-intel/v1/vulnerabilities)",
	PackageIntelFlagEntitlements:        "Canales de pago desde los que instala, separados por comas, p. ej. ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts; sus correcciones cuentan para fixed_version",
	PackageIntelWalkStopped:             "Detenido antes de tiempo: la API repitió un cursor o envió una página vacía; puede faltar el resto (next_cursor %s)",
	PackageIntelEcosystemsShort:         "Catálogo de Package Intelligence (api /package-intel/v1/ecosystems)",
	PackageIntelEcosystemsListShort:     "Listar los ecosistemas que cubre Package Intelligence",
	PackageIntelEcosystemsGetShort:      "Mostrar un ecosistema por id o alias",
	PackageIntelEcosystemsPackagesShort: "Recorrer por páginas los paquetes almacenados de un ecosistema",
	PackageIntelEcosystemsBackupShort:   "Descargar el conjunto de datos de un ecosistema",
	PackageIntelEcosystemsBackupLong: heredoc.Doc(`
		Descarga el conjunto de datos de un ecosistema, con todas sus partes, en
		--dir.

		Cada parte se comprueba con el sha256 que la API indica para ella; una parte
		que no coincide hace fallar el comando y deja intacto cualquier archivo que ya
		exista. --urls muestra las URL de descarga firmadas en lugar de descargar.

		GET /package-intel/v1/ecosystems/{eco}/backup. Requiere el derecho de acceso
		a Package Intelligence.
	`),
	PackageIntelPackagesShort:    "Package Intelligence por paquete (api /package-intel/v1/packages)",
	PackageIntelPackagesGetShort: "Consultar una versión de paquete por purl o hash de artefacto",
	PackageIntelPackagesGetLong: heredoc.Doc(`
		Consulta una versión de paquete por purl o por la suma de comprobación de
		un artefacto. Un argumento que empieza por pkg: es un purl; cualquier otro es
		un hash.

		Un resultado vacío no siempre es un resultado limpio: cuando la API no tiene
		ningún registro de la versión, indica que la respuesta no está decidida y este
		comando avisa. De forma predeterminada solo se listan las vulnerabilidades
		affected y under_investigation; --status all lista todos los estados.

		GET /package-intel/v1/packages. Requiere el derecho de acceso a Package
		Intelligence.
	`),
	PackageIntelPackagesBatchShort: "Consultar muchas versiones de paquete por purl o hash de artefacto",
	PackageIntelPackagesBatchLong: heredoc.Doc(`
		Consulta muchas versiones de paquete a la vez, a partir de argumentos, de
		--from-file o de stdin, una por línea. Una entrada que empieza por pkg: es un
		purl; cualquier otra es un hash. Las entradas se envían de 100 purls o 1000
		hashes por solicitud.

		La salida son los registros coincidentes; el número de entradas sin
		coincidencia va a stderr, y --full conserva _meta.unmatched. Un purl que la
		API no puede leer, o que queda fuera de los ecosistemas cubiertos, hace fallar
		toda su solicitud.

		POST /package-intel/v1/packages/batch. Requiere el derecho de acceso a
		Package Intelligence.
	`),
	PackageIntelFilesShort:    "Package Intelligence por archivo (api /package-intel/v1/files)",
	PackageIntelFilesGetShort: "Consultar archivos vulnerables por hash, por paquete o por CVE",
	PackageIntelFilesGetLong: heredoc.Doc(`
		Consulta archivos vulnerables de una de estas tres formas:

		  --hash   las versiones de paquete que incluyen este archivo
		  --purl   todos los archivos vulnerables de esta versión de paquete
		  --cve    todos los archivos que evidencian este CVE, página a página

		--cve junto con --hash o --purl conserva solo las coincidencias que nombran
		el CVE. --cursor, --limit y --all se aplican solo a --cve.

		GET /package-intel/v1/files. Requiere el derecho de acceso a Package
		Intelligence.
	`),
	PackageIntelFilesBatchShort:   "Consultar muchos hashes de archivo, 1000 por solicitud",
	PackageIntelStatusShort:       "Mostrar el estado de Package Intelligence y de cada conjunto de datos",
	PackageIntelOpenAPIShort:      "Mostrar el documento OpenAPI de Package Intelligence",
	PackageIntelEcosystemsFound:   "%d ecosistemas",
	PackageIntelVersionsFound:     "%d versiones de paquete",
	PackageIntelFilesFound:        "%d archivos",
	PackageIntelFilesFoundAll:     "%d archivos en %d páginas",
	PackageIntelMatch:             "Coincidencia: %s",
	PackageIntelUndetermined:      "Sin determinar, nunca limpio: %s",
	PackageIntelBatchSkipped:      "No enviados, %d purls cuyo tipo no cubre ningún ecosistema (contados como sin coincidencia): %s",
	PackageIntelBatchUndetermined: "%s: sin determinar, nunca limpio: %s",
	PackageIntelBackupDownloaded:  "Se descargaron %d archivos en %s; una parte sin sha256 no se comprobó",
	PackageIntelUndecided:         "Sin decidir (match: %s): ningún registro responde por esta versión, así que un resultado vacío no significa que esté limpia",
	PackageIntelReputation:        "%[1]s está marcado como %[2]s por %[3]s",
	PackageIntelBatchMatched:      "%d de %d entradas con coincidencia",
	PackageIntelBatchUnmatched:    "%d entradas sin coincidencia; --full las lista en _meta.unmatched",
	PackageIntelStatusNotOK:       "Package Intelligence está %s: %s",
	PackageIntelBackupInfo:        "Copia de %s: %d archivos, generada el %s",
	PackageIntelBackupFile:        "Descargando %s",
	PackageIntelBackupNoSHA256:    "%s: la API no indicó ningún sha256, así que no se comprobó",
	PackageIntelBackupComplete:    "Se descargaron y comprobaron %d archivos en %s",
	PackageIntelFlagKind:          "Solo este tipo: language u os",
	PackageIntelFlagName:          "Solo paquetes con este nombre",
	PackageIntelFlagNamespace:     "Solo paquetes de este espacio de nombres",
	PackageIntelFlagBrowseCVE:     "Solo paquetes afectados por un CVE, p. ej. CVE-2021-44228",
	PackageIntelFlagArch:          "Arquitectura de la distribución, p. ej. amd64, x86_64 (solo distribuciones)",
	PackageIntelFlagUpdatedSince:  "Solo paquetes actualizados desde este instante RFC 3339, p. ej. 2026-12-01T00:00:00Z",
	PackageIntelFlagAlgorithm:     "Algoritmo de hash cuando la longitud es ambigua: md5, sha1, sha256, sha512 o blake2b-256",
	PackageIntelFlagPackageType:   "source o binary (solo distribuciones)",
	PackageIntelFlagFromFile:      "Leer las entradas de un archivo, una por línea (se omiten los comentarios con # y las líneas en blanco)",
	PackageIntelFlagHash:          "El SHA-1, el SHA-1 de blob de Git o el SHA-256 de un archivo",
	PackageIntelFlagPurl:          "El purl de una versión de paquete",
	PackageIntelFlagFilesCVE:      "Un id de CVE, p. ej. CVE-2021-44228",
	PackageIntelFlagFileEcosystem: "Solo coincidencias en este ecosistema",
	PackageIntelFlagTier:          "Niveles de evidencia, separados por comas: fix-commit, distro-patch, version-diff, whole-release o all (predeterminado fix-commit,distro-patch)",
	PackageIntelFlagDir:           "Directorio en el que descargar",
	PackageIntelFlagURLs:          "Mostrar las URL de descarga firmadas en lugar de descargar",

	BackupShort: "Obtener o descargar un archivo masivo de datos",
	BackupLong: heredoc.Doc(`
		Obtener o descargar un archivo masivo de datos.

		  backup url|download <index>           v3, los registros nativos del índice
		  backup advisory url|download <feed>   v4, registros CVE 5.2, uno por CVE
	`),
	BackupListShort:     "Enumerar los índices que tienen una copia de seguridad disponible",
	BackupListFull:      "Mostrando %d copias de seguridad",
	BackupUrlShort:      "Obtener la URL firmada temporal de la copia de seguridad de un índice",
	BackupDownloadShort: "Descargar la copia de seguridad de un índice",

	BackupDownloadInfo:     "Descargando la copia de seguridad de %s, creada el %s",
	BackupDownloadProgress: "Descargando la copia de seguridad como %s",
	BackupDownloadComplete: "Copia de seguridad descargada correctamente",

	BackupAdvisoryShort:         "Descargar la copia de seguridad de un feed de avisos v4",
	BackupAdvisoryOverwrite:     "%s no lleva marca de tiempo en el nombre; una nueva descarga lo sustituye en el mismo lugar",
	BackupAdvisoryListShort:     "Enumerar los feeds de avisos que tienen una copia de seguridad disponible (GET /v4/backup)",
	BackupAdvisoryListFull:      "Mostrando %d copias de seguridad de feeds de avisos",
	BackupAdvisoryUrlShort:      "Obtener la URL firmada temporal de la copia de seguridad de un feed de avisos (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadShort: "Descargar la copia de seguridad de un feed de avisos (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadInfo:  "Descargando la copia de seguridad del feed de avisos %s",
	BackupAdvisoryErrorRequired: "el nombre del feed es obligatorio",
	BackupAdvisoryUnavailable:   "actualmente no hay ninguna copia de seguridad disponible para el feed '%s'",

	CpeShort:               "Buscar los CVE relacionados con un CPE especificado",
	CpeExample:             "vulncheck cpe \"%s\"",
	CpeNoCves:              "No se encontraron CVE para el CPE %s",
	CpeCvesFound:           "Se encontraron %d CVE para el CPE %s",
	CpeErrorSchemeRequired: "el esquema CPE es obligatorio",

	PurlShort:               "Buscar los CVE o vulnerabilidades de un PURL especificado",
	PurlExample:             "vulncheck purl \"%s\"",
	PurlErrorSchemeRequired: "el esquema PURL es obligatorio",

	PurlNoVulns:    "No se encontraron vulnerabilidades para el PURL %s",
	PurlVulnFound:  "Se encontró 1 vulnerabilidad para el PURL %s",
	PurlVulnsFound: "Se encontraron %d vulnerabilidades para el PURL %s",
	PurlMalicious:  "el PURL %s está marcado como malicioso (fuente: %s)",

	RuleShort:                 "Buscar una regla especificada de Initial Access Intelligence",
	RuleErrorRequired:         "el nombre de la regla es obligatorio",
	RuleExample:               "vulncheck rule \"%s\" \nvulncheck rule \"%s\"",
	RuleErrorRuleNameRequired: "el nombre de la regla es obligatorio",

	TagShort:                "Enumerar las etiquetas de IP Intelligence",
	TagExample:              "vulncheck tag \"%s\"",
	TagErrorTagNameRequired: "el nombre de la etiqueta es obligatorio",

	PdnsShort:                 "Enumerar los registros de Protective DNS de IP Intelligence",
	PdnsExample:               "vulncheck pdns \"%s\"",
	PdnsErrorListNameRequired: "el nombre de la lista es obligatorio",

	ScanShort:                   "Analizar un directorio en busca de vulnerabilidades",
	ScanExample:                 "vulncheck scan /path/to/directory",
	ScanSbomStart:               "Generando el SBOM",
	ScanSbomLoad:                "Cargando el archivo SBOM %s",
	ScanSbomEnd:                 "SBOM creado",
	ScanSbomLoaded:              "Archivo SBOM cargado",
	ScanExtractPurlStart:        "Extrayendo PURL",
	ScanExtractPurlEnd:          "%d PURL extraídos",
	ScanScanPurlStart:           "Analizando PURL",
	ScanScanPurlStartOffline:    "[OFFLINE] Analizando PURL",
	ScanScanPurlProgress:        "Analizando PURL [%d/%d]",
	ScanScanPurlProgressOffline: "[OFFLINE] Analizando PURL [%d/%d]",
	ScanScanPurlEnd:             "Analizando PURL: %d vulnerabilidades encontradas en %d paquetes",
	ScanScanPurlEndPartial:      "Analizando PURL: %d vulnerabilidades encontradas en %d de %d paquetes",
	ScanUnprocessed:             "%d de %d componentes no se pudieron evaluar y no se incluyen en el recuento anterior:",
	ScanUnprocessedMore:         "  ...y %d más (consulte el archivo de salida del análisis para ver la lista completa)",
	ScanMalicious:               "Componentes marcados como maliciosos (%d):",
	ScanScanPurlEndOffline:      "[OFFLINE] Analizando PURL: %d vulnerabilidades encontradas en %d paquetes",

	ScanScanCpeStartOffline:    "[OFFLINE] Analizando CPE",
	ScanScanCpeProgressOffline: "[OFFLINE] Analizando CPE [%d/%d]",
	ScanScanCpeEndOffline:      "[OFFLINE] Analizando CPE: %d vulnerabilidades encontradas en %d CPE",

	ScanExtractCpeStart: "Extrayendo CPE",
	ScanExtractCpeEnd:   "%d CPE extraídos",

	ScanVulnMetaStart: "Obteniendo los metadatos de vulnerabilidades",
	ScanVulnMetaEnd:   "Metadatos de vulnerabilidades obtenidos",

	ScanVulnOfflineMetaStart: "[OFFLINE] Obteniendo los metadatos de vulnerabilidades",
	ScanVulnOfflineMetaEnd:   "[OFFLINE] Metadatos de vulnerabilidades obtenidos",

	ScanVulnOfflineMetaUnavailable: "Las puntuaciones CVSS, el estado KEV y las descripciones no están disponibles porque el índice vulncheck-nvd2 no está en caché. Ejecute: vulncheck offline sync --add vulncheck-nvd2",

	ScanNoCvesFound:            "No se encontraron vulnerabilidades en %d paquetes",
	ScanBenchmark:              "Análisis completado en %s",
	ScanErrorDirectoryRequired: "Error: el directorio es obligatorio",

	UpgradeShort: "Actualizar la CLI de vulncheck a la versión más reciente",
	UpgradeLong: heredoc.Doc(`
			Actualizar la CLI de vulncheck a la versión más reciente descargando
			e instalando el binario adecuado para su plataforma desde las versiones publicadas en GitHub.
		`),

	UpgradeLatestShort: "Actualizar a la versión más reciente",
	UpgradeLatestLong:  "Actualizar a la versión más reciente de la CLI.",

	UpgradeStatusShort: "Comprobar el estado de la actualización",
	UpgradeStatusLong:  "Comprobar si hay una nueva versión de la CLI disponible.",

	ErrorUnauthorized: "Error: no autorizado. Intente autenticarse con: vulncheck auth login",
	ErrorNoToken:      "No se encontró ningún token. Ejecute `vulncheck auth login` para autenticarse o defina la variable de entorno `VULNCHECK_API_TOKEN`.",

	OfflineStatusShort: "Comprobar el estado de la base de datos offline",
	OfflineStatusLong:  "Comprobar el estado de la base de datos offline",

	HelpUsage:                    "Uso:",
	HelpAliases:                  "Alias:",
	HelpExamples:                 "Ejemplos:",
	HelpAvailableCommands:        "Comandos disponibles:",
	HelpAdditionalCommands:       "Comandos adicionales:",
	HelpFlags:                    "Opciones:",
	HelpGlobalFlags:              "Opciones globales:",
	HelpAdditionalTopics:         "Temas de ayuda adicionales:",
	HelpMoreInfo:                 "Use \"%s\" para obtener más información sobre un comando.",
	HelpCommandShort:             "Ayuda sobre cualquier comando",
	HelpCommandLong:              "Help muestra la ayuda de cualquier comando de la aplicación.\nEscriba %[1]s help [path to command] para ver todos los detalles.",
	CompletionShort:              "Generar el script de autocompletado para el shell especificado",
	CompletionLong:               "Genera el script de autocompletado de %[1]s para el shell especificado.\nConsulte la ayuda de cada subcomando para saber cómo usar el script generado.\n",
	CompletionShellShort:         "Generar el script de autocompletado para %s",
	CompletionFlagNoDescriptions: "desactivar las descripciones del autocompletado",
	CompletionBashLong:           "Genera el script de autocompletado para el shell bash.\n\nEste script depende del paquete 'bash-completion'.\nSi aún no está instalado, puede instalarlo con el gestor de paquetes de su sistema operativo.\n\nPara cargar el autocompletado en la sesión actual del shell:\n\n\tsource <(%[1]s completion bash)\n\nPara cargar el autocompletado en cada nueva sesión, ejecute una vez:\n\n#### Linux:\n\n\t%[1]s completion bash > /etc/bash_completion.d/%[1]s\n\n#### macOS:\n\n\t%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s\n\nDebe iniciar un nuevo shell para que esta configuración surta efecto.\n",
	CompletionZshLong:            "Genera el script de autocompletado para el shell zsh.\n\nSi el autocompletado del shell aún no está activado en su entorno, deberá\nactivarlo. Puede ejecutar lo siguiente una vez:\n\n\techo \"autoload -U compinit; compinit\" >> ~/.zshrc\n\nPara cargar el autocompletado en la sesión actual del shell:\n\n\tsource <(%[1]s completion zsh)\n\nPara cargar el autocompletado en cada nueva sesión, ejecute una vez:\n\n#### Linux:\n\n\t%[1]s completion zsh > \"${fpath[1]}/_%[1]s\"\n\n#### macOS:\n\n\t%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s\n\nDebe iniciar un nuevo shell para que esta configuración surta efecto.\n",
	CompletionFishLong:           "Genera el script de autocompletado para el shell fish.\n\nPara cargar el autocompletado en la sesión actual del shell:\n\n\t%[1]s completion fish | source\n\nPara cargar el autocompletado en cada nueva sesión, ejecute una vez:\n\n\t%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish\n\nDebe iniciar un nuevo shell para que esta configuración surta efecto.\n",
	CompletionPowershellLong:     "Genera el script de autocompletado para PowerShell.\n\nPara cargar el autocompletado en la sesión actual del shell:\n\n\t%[1]s completion powershell | Out-String | Invoke-Expression\n\nPara cargar el autocompletado en cada nueva sesión, añada la salida del comando anterior\na su perfil de PowerShell.\n",

	// Advisory query flags and validation.
	AdvisoryFlagFeed:            "Filtrar por nombre del feed de avisos (consulte 'vulncheck advisory feeds')",
	AdvisoryFlagCve:             "Filtrar por ID de CVE, p. ej. CVE-2019-12255",
	AdvisoryFlagVendor:          "Filtrar por nombre del fabricante",
	AdvisoryFlagProduct:         "Filtrar por nombre del producto",
	AdvisoryFlagPlatform:        "Filtrar por sistema operativo o plataforma",
	AdvisoryFlagVersion:         "Filtrar por versión del producto (compatible con semver)",
	AdvisoryFlagCpe:             "Filtrar por CPE",
	AdvisoryFlagPurl:            "Filtrar por URL de paquete",
	AdvisoryFlagPackageName:     "Filtrar por nombre de paquete",
	AdvisoryFlagReferenceURL:    "Filtrar por URL de referencia",
	AdvisoryFlagReferenceTag:    "Filtrar por etiqueta de referencia",
	AdvisoryFlagDescriptionLang: "Filtrar por idioma de la descripción",
	AdvisoryFlagUpdatedAfter:    "Actualizado después de una fecha RFC3339 o expresión de fecha, p. ej. now-30d",
	AdvisoryFlagUpdatedBefore:   "Actualizado antes de una fecha RFC3339 o expresión de fecha",
	AdvisoryFlagLimit:           "Registros por página (máx. %d, predeterminado %d); se ignora con --all",
	AdvisoryFlagPage:            "Número de página; página x límite no puede superar 10000",
	AdvisoryFlagCursor:          "Continuar desde un valor next_cursor emitido por --full; la única forma de pasar la ventana de resultados sin --all",
	AdvisoryFlagStartCursor:     "Iniciar la paginación por cursor para que --full informe un next_cursor desde el que continuar",
	AdvisoryFlagAll:             "Paginar automáticamente por cursor con el tamaño de página máximo (%d) y emitir todos los registros coincidentes; no se puede combinar con --page",
	AdvisoryFlagFull:            "Mostrar el sobre de respuesta completo, incluido _meta",
	AdvisoryAllWithPage:         "--all no se puede combinar con --page; --all recorre todas las páginas mediante cursor",
	AdvisoryAllWithCursor:       "--all no se puede combinar con --cursor ni --start-cursor; gestiona la paginación por cursor por sí mismo",
	AdvisoryAllWithLimit:        "--all no se puede combinar con --limit %d; siempre recorre con el tamaño de página máximo de %d",
	FeedNotFound:                "el feed de avisos '%s' no existe",
	FeedNotFoundSuggest:         "el feed de avisos '%s' no existe; ¿quiso decir: %s?",
	FeedNotFoundPrompt:          "El feed de avisos '%s' no existe. ¿Quiso decir uno de estos?",
	IndexNotFound:               "el índice '%s' no existe",
	IndexNotFoundSuggest:        "el índice '%s' no existe; ¿quiso decir: %s?",
	IndexNotFoundPrompt:         "El índice '%s' no existe. ¿Quiso decir uno de estos?",
	IndexNameRequired:           "el nombre del índice es obligatorio",
	IndexInvalidFlagValue:       "valor no válido para --%s: %v",
	IndexFlagAll:                "Paginar automáticamente mediante next_cursor y emitir un único array data combinado",

	// Labels for key/value output (r.Stat).
	StatPagesWalked:     "Páginas recorridas",
	StatPageSize:        "Tamaño de página",
	StatPage:            "Página",
	StatPageOf:          "%d de %d",
	StatLimit:           "Límite",
	StatNextCursor:      "Cursor siguiente",
	StatResultsFound:    "Resultados encontrados",
	StatResultsFiltered: "Resultados encontrados/filtrados",
	StatSearchDuration:  "Duración de la búsqueda",
	StatSeconds:         "%.2f segundos",
	StatVulnsFound:      "Vulnerabilidades encontradas",
	StatTokenSource:     "Origen del token",
	StatFeed:            "Feed",
	StatCorpus:          "Corpus",
	StatFormat:          "Formato",
	StatExpires:         "Caduca",
	StatFilename:        "Nombre de archivo",
	StatDateAdded:       "Fecha de incorporación",

	// Batch lookups and lookup flags.
	BatchRequiresJSON: "las consultas por lotes de %s requieren salida --json",
	FlagFromFileCPE:   "Leer CPE desde un archivo, uno por línea (se omiten los comentarios # y las líneas en blanco)",
	FlagFromFilePURL:  "Leer PURL desde un archivo, uno por línea (se omiten los comentarios # y las líneas en blanco)",
	FlagFromFileList:  "Leer nombres de listas desde un archivo, uno por línea",
	FlagFromFileTag:   "Leer nombres de etiquetas desde un archivo, uno por línea",
	RuleResults:       "Resultados",
	RuleFlagTable:     "Mostrar como tabla",

	// NVD flags.
	NvdFlagResultsPerPage:    "Resultados por página (el máximo del endpoint es también su valor predeterminado)",
	NvdFlagStartIndex:        "Desplazamiento, empezando en cero, del primer resultado",
	NvdFlagCursor:            "Paginación por cursor: pase \"\" para la primera página y después el nextCursor de cada respuesta (consulte --full)",
	NvdFlagLastModStart:      "Modificado por última vez en o después de, ISO-8601. Requiere --last-mod-end-date",
	NvdFlagLastModEnd:        "Modificado por última vez en o antes de, ISO-8601. Requiere --last-mod-start-date",
	NvdFlagCveID:             "Un único ID de CVE, p. ej. CVE-2021-44228",
	NvdFlagCveIDs:            "ID de CVE separados por comas",
	NvdFlagCpeName:           "Un nombre CPE 2.3 completo; CVE cuyas configuraciones coinciden con él",
	NvdFlagIsVulnerable:      "Solo CVE en los que --cpe-name está marcado como vulnerable",
	NvdFlagVirtualMatch:      "Un nombre o prefijo CPE 2.3 que se compara con los criterios de configuración",
	NvdFlagVersionStart:      "Límite inferior de versión; requiere --virtual-match-string y --version-start-type",
	NvdFlagVersionEnd:        "Límite superior de versión; requiere --virtual-match-string y --version-end-type",
	NvdFlagBoundType:         "including o excluding",
	NvdFlagVulnStatuses:      "Valores de vulnStatus separados por comas, p. ej. Analyzed,Modified",
	NvdFlagCveTag:            "disputed, unsupported-when-assigned o exclusively-hosted-service",
	NvdFlagNoRejected:        "Excluir los CVE rechazados",
	NvdFlagHasKev:            "Solo CVE del catálogo KEV de CISA",
	NvdFlagVcVulnerableCPEs:  "Incluir en cada registro la lista plana vcVulnerableCPEs de VulnCheck",
	NvdFlagPubStart:          "Publicado en o después de, ISO-8601. Requiere --pub-end-date",
	NvdFlagPubEnd:            "Publicado en o antes de, ISO-8601. Requiere --pub-start-date",
	NvdFlagSourceIdentifier:  "Solo CVE de esta fuente, p. ej. cve@mitre.org",
	NvdFlagHistoryCveID:      "Solo cambios de este CVE",
	NvdFlagEventName:         "Solo cambios de este tipo, p. ej. \"CVE Modified\"",
	NvdFlagChangeStart:       "Cambiado en o después de, ISO-8601. Requiere --change-end-date",
	NvdFlagChangeEnd:         "Cambiado en o antes de, ISO-8601. Requiere --change-start-date",
	NvdFlagCpeNameID:         "Una única entrada del diccionario por su UUID de NVD",
	NvdFlagCpeMatchString:    "Un nombre o prefijo CPE 2.3, p. ej. cpe:2.3:a:apache:log4j",
	NvdFlagMatchCriteriaCpes: "Los nombres CPE a los que se resuelve este UUID de criterios de coincidencia",
	NvdFlagCpeMatchCveID:     "Los criterios de coincidencia de las configuraciones de este CVE",
	NvdFlagMatchCriteriaID:   "Un único criterio de coincidencia por su UUID de NVD",
	NvdFlagSourceOnly:        "Solo la fuente con este identificador, p. ej. cve@mitre.org",

	// Offline lookups and sync.
	OfflineIndexRequired:     "se necesita el índice %s para continuar",
	OfflineSearching:         "Buscando en el índice %s, actualizado por última vez el %s",
	OfflinePurlUnsupportedOS: "las consultas PURL sin conexión para este sistema operativo aún no se admiten; póngase en contacto con support@vulncheck.com",
	IpintelTimeframeRequired: "requiere un argumento de periodo: el periodo (3d, 10d o 30d)",
	IpintelTimeframeInvalid:  "periodo no válido: %s. Debe ser uno de %v",
	IpintelFilterRequired:    "requiere al menos una opción de filtro",
	IpintelNotCached:         "este comando necesita el índice ipintel-%s y no está en caché",
	IpintelResultLine:        "%2d. IP: %-15s País: %-15s ASN: %-10s ID: %s",
	SyncUnexpectedArg:        "argumento inesperado %q; use --add %s para sincronizar ese índice",
	SyncPurged:               "Se han eliminado todos los índices en caché.",
	SyncNothing:              "no hay índices que sincronizar; pase --add <name> (repetible), --remove <name> o --purge",
	SyncSelect:               "Seleccione los índices que desea sincronizar",
	SyncCompleted:            "Sincronización completada en: %s",
	SyncNotCached:            "se necesita el índice %s y aún no está en caché; ejecute primero `vulncheck offline sync --add %s`",
	SyncPrompt:               "Se necesita el índice %s y aún no está en caché. ¿Desea descargarlo?",
	PackagesExpectOneCVE:     "se esperaba un ID de CVE, se recibieron %d",

	// Authentication.
	LoginInvalidChoice:       "Opción no válida",
	LoginTokenPrompt:         "Introduzca su token de autenticación",
	LoginTokenVerifyFailed:   "Error al verificar el token: %v",
	LoginTokenInvalid:        "El token especificado no es válido",
	LoginWebUnavailable:      "este método no está disponible; pruebe vulncheck auth login token",
	LoginWebLaunching:        "Intentando abrir console.vulncheck.com en su navegador...",
	LoginWebAwaiting:         " Esperando la verificación...",
	LoginWebDenied:           "solicitud denegada",
	LoginEnvSet:              "%s está definida, así que la CLI ya se autentica con ella y `auth login` no tendría efecto",
	LoginEnvSetShadowedHint:  "ya hay otro token guardado en su archivo de configuración. Para usarlo, %s, o siga usando el token del entorno tal cual.",
	LoginEnvSetHint:          "no hay nada que hacer si ese es el token que quiere. Para guardar otra credencial en el archivo de configuración, primero %s.",
	LoginSelectMethod:        "Seleccione un método de autenticación",
	LoginMethodWeb:           "Iniciar sesión con un navegador web (no funciona con Safari)",
	LoginMethodToken:         "Pegar un token de autenticación",
	LoginSelectFailed:        "No se pudo seleccionar el método de autenticación: %v",
	LoginExistingToken:       "Ya tiene un token guardado. ¿Desea invalidarlo primero?",
	Yes:                      "Sí",
	No:                       "No",
	LoginRemoveFailed:        "No se pudo eliminar el token de la configuración",
	LoginTokenRemovedInvalid: "El token no era válido; se eliminará de la configuración",
	LoginTokenInvalidated:    "Token invalidado correctamente",
	LoginVerifying:           " Verificando el token...",
	LoginVerifiedEnv:         "Verificado como %s (%s) con el token de %s; el archivo de configuración no se ha modificado",
	LoginSaveFailed:          "No se pudo guardar el token: %v",
	LoginAuthenticated:       "Autenticado como %s (%s)",
	LogoutEnvSet:             "%s está definida; `auth logout` no puede eliminar una variable de entorno",
	LogoutEnvSetShadowedHint: "para revocar y eliminar el token guardado en su archivo de configuración, %s y vuelva a ejecutar `vulncheck auth logout`.",
	LogoutEnvSetHint:         "para dejar de usarlo, %s; revóquelo con `vulncheck token remove <id>` si ya no debe funcionar.",
	AuthStatusEnvVar:         "variable de entorno %s",
	AuthStatusConfigFile:     "archivo de configuración",
	AuthStatusTokenRejected:  "el servidor rechazó el token",
	AuthStatusOverriding:     "%s prevalece sobre otro token guardado en su archivo de configuración.",
	UnsetHintOne:             "elimine %s de su entorno",
	UnsetHintMany:            "elimine %s y %s de su entorno",
	AuthHintShadowed:         "el token en uso procede de %s, que prevalece sobre el otro token guardado en su archivo de configuración. Para usar el guardado, %s.",
	AuthHintEnvNotConfig:     "el token en uso procede de %s, no de su archivo de configuración.",
	AuthHintEnv:              "el token en uso procede de %s.",
	HintLabel:                "sugerencia: %s\n",
	AuthHelpGitHubActions:    "vulncheck: Para usar la CLI de VulnCheck en un flujo de trabajo de GitHub Actions, defina la variable de entorno VULNCHECK_API_TOKEN. Ejemplo:\n  env:\n    VULNCHECK_API_TOKEN: ${{ secrets.VULNCHECK_API_TOKEN }}\nSustituya el nombre de su propio secreto; vulncheck-oss/action usa VC_TOKEN, que también se sigue aceptando.\nTenga en cuenta que un secreto que no existe se expande a una cadena vacía, lo que aquí equivale a no tener token.\n",
	AuthHelpCI:               "vulncheck: Para usar la CLI de VulnCheck en automatizaciones, defina la variable de entorno VULNCHECK_API_TOKEN.\n",
	AuthHelpDefault:          "Para empezar a usar la CLI de VulnCheck, ejecute: vulncheck auth login\nComo alternativa, defina la variable de entorno VULNCHECK_API_TOKEN con un token de VulnCheck obtenido en el portal de VulnCheck, en https://console.vulncheck.com/token.\n",

	// Error messages the classifier gives API and network failures.
	ErrCancelled:         "cancelado",
	ErrUnauthorizedToken: "no autorizado: falta el token o no es válido",
	ErrPaymentRequired:   "pago requerido: este endpoint no está incluido en su suscripción",
	ErrForbidden:         "prohibido: el token no tiene permiso para este recurso",
	ErrNotFound:          "no encontrado",
	ErrRateLimited:       "límite de solicitudes superado; vuelva a intentarlo más tarde",
	ErrNetwork:           "error de red: %s",
	ErrRequestFailed:     "la solicitud falló: %s",
	ErrDNS:               "falló la resolución DNS: %s",

	// Scan.
	ScanEnrichWithInput: "--enrich no tiene efecto al leer un SBOM ya generado mediante --sbom-input-file",
	ScanEnrichOffline:   "--enrich requiere acceso a la red y no se puede combinar con --offline",
	ScanLoadingSbom:     "Cargando el SBOM desde %s",
	ScanLoadedSbom:      "SBOM cargado desde %s",
	ScanCpeOnlineSoon:   "La extracción y el análisis de CPE en modo en línea llegarán pronto",
	ScanSavingSbom:      "Guardando el SBOM en %s",
	ScanSbomSaved:       "SBOM guardado en %s",
	ScanSavingResults:   "Guardando los resultados en %s",
	ScanResultsSaved:    "Resultados guardados en %s",
	ScanSbomOnlyDone:    "El SBOM se generó correctamente",
	ScanFlagOffline:     "Usar el modo sin conexión para buscar CVE; requiere índices en caché",
	ScanFlagOfflineMeta: "Usar con el modo sin conexión para completar los metadatos de CVE; requiere el índice vulncheck-nvd2 en caché",
	ScanFlagWarnOnIndex: "Si un índice no está disponible localmente, mostrar una advertencia en lugar de detenerse",
	ScanFlagDisableUI:   "Desactivar los elementos interactivos de la interfaz (barras de progreso, indicadores de actividad)",

	// Tokens.
	TokenFlagAllowStdout:    "Incluir el token recién creado en el JSON de stdout. Desactivado por defecto: el token se escribe en stderr en su propia línea, así que una captura con `> file.json` nunca contiene el secreto.",
	TokenFlagLimit:          "Tamaño de página; 0 usa el valor predeterminado del servidor",
	TokenFlagPage:           "Número de página empezando en 1; 0 empieza por la primera página",
	TokenFlagAll:            "Paginar automáticamente por todas las páginas y emitir una lista combinada",
	TokenBrowseNeedsTTY:     "token browse requiere un terminal interactivo; use `vulncheck token list --json` en su lugar",
	TokenNotFound:           "no se encontró el token seleccionado",
	TokenLabelPrompt:        "Introduzca una etiqueta para el nuevo token",
	TokenCreated:            "Token creado",
	TokenCopyNow:            "Su nuevo token (cópielo ahora, no se volverá a mostrar):",
	PressEnter:              "Pulse Intro para continuar...",
	TokenDetails:            "Detalles del token",
	LabelSource:             "Origen:",
	LabelLocation:           "Ubicación:",
	LabelLastActivity:       "Última actividad:",
	TokenChooseAction:       "Elija una acción",
	TokenActionBack:         "Volver a la lista de tokens",
	TokenActionDelete:       "Eliminar token",
	TokenActionQuit:         "Salir",
	TokenInvalidAction:      "acción no válida",
	TokenDeleteConfirm:      "¿Seguro que desea eliminar el token %s?",
	TokenDeleteIrreversible: "Esta acción no se puede deshacer.",

	// Upgrade.
	UpgradeFlagForce:              "Forzar la actualización aunque ya se tenga la última versión",
	UpgradeFlagVersion:            "Actualizar a una versión concreta (p. ej. 1.0.0)",
	UpgradeFetchLatestFailed:      "no se pudo obtener la última versión publicada: %v",
	UpgradeFetchVersionFailed:     "no se pudo obtener la versión publicada %s: %v",
	UpgradeInvalidCurrent:         "versión actual no válida: %v",
	UpgradeInvalidLatest:          "última versión no válida: %v",
	UpgradePlatformAssetFailed:    "no se pudo determinar el recurso de la plataforma: %v",
	UpgradeAssetNotFound:          "no se encontró el recurso %s en la versión publicada %s",
	UpgradeInstallFailed:          "no se pudo descargar e instalar: %v",
	UpgradeFromDev:                "🔄 Actualizando de una compilación de desarrollo a %s...\n",
	UpgradeFromTo:                 "🔄 Actualizando de %s a %s...\n",
	UpgradeForceFromDev:           "🔄 Forzando la actualización de una compilación de desarrollo a %s...\n",
	UpgradeForceFromTo:            "🔄 Forzando la actualización de %s a %s...\n",
	UpgradeAlreadyLatest:          "✅ Ya tiene la última versión (%s)\n",
	UpgradeSuccess:                "✅ ¡Actualizado correctamente a la versión %s!\n",
	UpgradeChangelog:              "🔗 Registro de cambios: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeDownloading:            "📥 Descargando %s...\n",
	UpgradeChecksumVerified:       "🔒 Suma de comprobación SHA-256 verificada\n",
	UpgradeExtracting:             "📦 Extrayendo %s...\n",
	UpgradeBackupCreated:          "💾 Copia de seguridad creada en %s\n",
	UpgradeInstalling:             "🔧 Instalando el nuevo binario...\n",
	UpgradeInitiated:              "✅ Proceso de actualización iniciado. El binario se sustituirá en breve.\n",
	UpgradeCheckingCurrent:        "Comprobando la versión actual",
	UpgradeCurrentDev:             "Versión actual: %s (compilación de desarrollo)",
	UpgradeCurrent:                "Versión actual: %s",
	UpgradeFetchingLatest:         "Obteniendo la última versión publicada en GitHub",
	UpgradeLatestAvailable:        "Última versión disponible: %s",
	UpgradeCheckingPlatform:       "Comprobando la compatibilidad de la plataforma",
	UpgradePlatformUnavailable:    "No hay una versión específica para la plataforma (%s)",
	UpgradePlatformFound:          "Recurso de la plataforma encontrado: %s",
	UpgradePlatformUnavailableFor: "⚠️  No hay una versión específica para la plataforma (%s) en la versión %s\n",
	UpgradeLatestStable:           "💡 La última versión estable es %s\n",
	UpgradeReleaseNotes:           "🔗 Notas de la versión: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeRunLatestInstall:       "💡 Ejecute 'vulncheck upgrade latest' para instalar la última versión estable",
	UpgradeAvailable:              "⬆️  ¡Actualización disponible! Puede actualizar de %s a %s\n",
	UpgradeRunLatestUpdate:        "💡 Ejecute 'vulncheck upgrade latest' para actualizar a la última versión",
	UpgradeRunningLatest:          "✅ Está usando la última versión (%s)\n",
	UpgradeRunningNewer:           "🚧 Está usando una versión (%s) más reciente que la última publicada (%s)\n",

	// Table column headers and other terminal UI text.
	ColName:             "Nombre",
	ColTitle:            "Título",
	ColDescription:      "Descripción",
	ColBackup:           "Copia",
	ColWritten:          "Escrito",
	ColFeed:             "Feed",
	ColAffected:         "Afectados",
	ColRefs:             "Refs.",
	ColUpdated:          "Actualizado",
	ColAvailable:        "Disponible",
	ColSource:           "Origen",
	ColLocation:         "Ubicación",
	ColLastActivity:     "Última actividad",
	ColPart:             "Parte",
	ColVendor:           "Fabricante",
	ColProduct:          "Producto",
	ColVersion:          "Versión",
	ColUpdate:           "Actualización",
	ColEdition:          "Edición",
	ColType:             "Tipo",
	ColNamespace:        "Espacio de nombres",
	ColQualifiers:       "Calificadores",
	ColSubpath:          "Subruta",
	ColDetection:        "Detección",
	ColFixedVersion:     "Versión corregida",
	ColFixed:            "Corregido",
	ColCVSSBase:         "CVSS base",
	ColCVSSTemporal:     "CVSS temporal",
	ColIndex:            "Índice",
	ColLastSync:         "Última sincronización",
	ColSize:             "Tamaño",
	CellYes:             "sí",
	CellNo:              "no",
	DownloadError:       "Error al descargar: %s\n",
	DownloadProgressOf:  "descargando %s: %d/%d bytes\n",
	DownloadProgress:    "descargando %s: %d bytes\n",
	PressAnyKey:         "Pulse cualquier tecla para salir",
	ProgressStartFailed: "No se pudo iniciar el progreso: %v",
	Initializing:        "Inicializando...",
	BrowsingIndex:       "Explorando el índice: %s",
}
