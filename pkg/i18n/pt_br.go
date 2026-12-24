package i18n

import "github.com/MakeNowJust/heredoc/v2"

// PtBr is the Brazilian Portuguese copy. Empty fields fall back to En.
var PtBr = Copy{
	AboutInfo: heredoc.Doc(`
					A VulnCheck CLI é uma interface de linha de comando para a VulnCheck API
					Para mais informações sobre nossos produtos, acesse https://vulncheck.com
					Para a documentação da API, acesse https://docs.vulncheck.com
	`),
	InteractiveOnly: "Este comando é interativo e não pode ser executado em um ambiente de CI; tente %s",
	RootShort:       "VulnCheck CLI.",
	RootLong:        "Trabalhe com a VulnCheck API sem complicações.",

	CoreCommandsGroup: "Comandos principais",
	FlagHelp:          "Mostrar a ajuda do comando",
	FlagJSON:          "Emitir a saída em JSON no stdout; informações e progresso vão para o stderr",
	FlagQuiet:         "Suprimir a saída informativa (erros e payloads continuam sendo exibidos)",
	FlagNoColor:       "Desativar as cores ANSI na saída (também respeita a variável de ambiente NO_COLOR)",
	FlagNoInteractive: "Desativar prompts e confirmações da TUI; obrigatório para uso headless / em CI",

	VersionShort:  "Mostrar a versão atual, a data de build e a URL do registro de alterações",
	CommandsShort: "Exibir a árvore de comandos em JSON para descoberta de recursos por agentes / skills",

	OfflineShort:          "Comandos offline",
	OfflineSyncShort:      "Sincronizar índices",
	OfflineSyncLong:       "Sincronizar índices para uso offline",
	OfflineSyncFlagChoose: "Solicitar a escolha dos índices a sincronizar, mesmo que já existam índices em cache",
	OfflineSyncFlagAdd:    "Adicionar índices específicos à sincronização, separados por vírgulas",
	OfflineSyncFlagRemove: "Remover índices específicos da sincronização",
	OfflineSyncFlagPurge:  "Remover todos os índices em cache",
	OfflineSyncFlagForce:  "Forçar a sincronização mesmo que o índice esteja atualizado",
	OfflinePurlShort:      "Consulta de PURL offline",
	OfflinePurlLong:       "Pesquisar dados de pacotes offline por esquemas PURL",
	OfflineCpeShort:       "Consulta de CPE offline",
	OfflineCpeLong:        "Pesquisar dados de pacotes offline por esquemas CPE",
	OfflineCpeFlagStats:   "Exibir apenas estatísticas",

	OfflineIpintelShort:      "Pesquisa offline de IP Intel",
	OfflineIpintelLong:       "Pesquisar dados de IP Intel offline",
	OfflineIpintelAliasShort: "Pesquisa offline de IP Intel para um período de %d dias",
	OfflineIpintelAliasLong:  "Pesquisar dados de IP Intel offline para um período de %d dias",
	IpintelFlagCountry:       "Filtrar por país",
	IpintelFlagASN:           "Filtrar por ASN",
	IpintelFlagCIDR:          "Filtrar por CIDR",
	IpintelFlagCountryCode:   "Filtrar por código de país",
	IpintelFlagHostname:      "Filtrar por hostname",
	IpintelFlagID:            "Filtrar por ID",

	AuthShort:       "Autenticar o vulncheck no portal da VulnCheck",
	AuthStatusShort: "Verificar o status da autenticação",
	AuthStatusLong:  "Verificar se você está autenticado e, em caso afirmativo, exibir as informações da conta",
	AuthLoginShort:  "Autenticar-se no portal da VulnCheck",
	AuthLoginLong: heredoc.Docf(`
			Autenticar-se com uma conta VulnCheck.

			O modo de autenticação padrão é um fluxo pelo navegador web.

			Como alternativa, use %[1]stoken%[1]s para informar diretamente um token emitido.

			Como alternativa, o vulncheck usará o token de autenticação encontrado na variável de ambiente %[1]sVULNCHECK_API_TOKEN%[1]s.
			Esse método é o mais adequado para o uso "headless" do vulncheck, como em automações.
		`, "`"),
	AuthLoginExample: heredoc.Doc(`
			# Iniciar a autenticação interativa
			$ vulncheck auth login

			# Autenticar no vulncheck.com informando um token
			$ vulncheck auth login token vulncheck_******************
	`),
	AuthLoginErrorCI: "Este comando é interativo e não pode ser executado em um ambiente de CI; use a variável de ambiente VULNCHECK_API_TOKEN",

	AuthLoginToken: "Conectar uma conta VulnCheck usando um token de autenticação",
	AuthLoginWeb:   "Fazer login com uma conta VulnCheck usando um navegador web",

	AuthLogoutShort:             "Invalidar e remover seu token de autenticação atual",
	AuthLogoutTokenRemoved:      "Token invalidado e removido",
	AuthLogoutErrorFailed:       "Falha ao remover o token",
	AuthLogoutErrorInvalidToken: "O token era inválido; removendo-o da configuração",

	FlagSaveResults:      "Salvar os resultados em um arquivo",
	FlagOutputJson:       "Exibir os resultados em JSON",
	FlagSpecifyFile:      "Especificar o arquivo em que os resultados serão salvos",
	FlagSpecifySbomFile:  "Especificar o arquivo em que o SBOM da varredura será salvo",
	FlagSpecifySbomInput: "Especificar um arquivo SBOM existente para a varredura em vez de criar um a partir de uma pasta",
	FlagSpecifySbomOnly:  "Não executar a varredura; apenas criar um arquivo SBOM",
	FlagIncludeCpes:      "Incluir CPEs na varredura",
	FlagListView:         "basic (padrão) ou full; full adiciona a descrição de cada entrada. Enviado à API como view",
	FlagEnrich:           "Enriquecer o SBOM gerado com metadados adicionais de fontes locais e online (por exemplo, proxy.golang.org, Maven Central, NPM, PyPI). Escopos separados por vírgulas; valores suportados: all, golang, java, javascript, python. Use o prefixo '-' para excluir (por exemplo, all,-java). Desativado por padrão; ativá-lo aumenta o tempo de execução e requer acesso à rede. Não pode ser combinado com --offline ou --sbom-input-file.",
	SavingResultsStart:   "Salvando os resultados em %s",
	SavingResultsEnd:     "Resultados salvos em %s",

	TokenShort: "Gerenciar tokens",

	ListTokensShort: "Listar tokens",
	ListTokensFull:  "Listando %d tokens",
	BrowseTokens:    "Navegando por %d tokens; ESC ou q para sair, c para criar um token",

	BrowseTokensShort: "Navegar pelos tokens de forma interativa",

	CreateTokenShort:         "Criar um token",
	CreateTokenSuccess:       "Token %s criado com sucesso: %s",
	CreateTokenLabelRequired: "Rótulo do token ausente ou inválido",

	RemoveTokenShort:      "Remover um token",
	RemoveTokenSuccess:    "Token %s removido com sucesso",
	RemoveTokenIDRequired: "ID do token ausente ou inválido",

	IndicesShort: "Ver índices",

	ListIndicesShort:  "Listar índices",
	ListIndicesSearch: "Listando %d índices na pesquisa por \"%s\"",
	ListIndicesFull:   "Listando %d índices",

	BrowseIndicesShort:  "Navegar pelos índices",
	BrowseIndicesSearch: "Listando %d índices na pesquisa por \"%s\"",
	BrowseIndicesFull:   "Listando %d índices",

	IndexShort:            "Navegar por um índice ou listá-lo",
	IndexListShort:        "Listar os documentos de um índice especificado",
	IndexBrowseShort:      "Navegar pelos documentos de um índice de forma interativa",
	IndexErrorRequired:    "o nome do índice é obrigatório",
	IndexFlagFullResponse: "Exibir a resposta completa",

	AdvisoryShort:       "Consultar advisories no CVE Record Format 5.2 (api /v4)",
	AdvisoryFeedsShort:  "Listar os feeds de advisories disponíveis para filtragem (GET /v4/advisory/list)",
	AdvisoryFeedsSearch: "Listando %d feeds de advisories na pesquisa por \"%s\"",
	AdvisoryFeedsFull:   "Listando %d feeds de advisories",
	AdvisoryListShort:   "Listar registros de advisories (GET /v4/advisory)",
	AdvisoryBrowseShort: "Navegar pelos registros de advisories de forma interativa (GET /v4/advisory)",
	AdvisoryFound:       "%d de %d registros de advisories",

	NvdShort:            "Consultar os endpoints compatíveis com a NVD API 2.0 (api /rest/json)",
	NvdCvesShort:        "Pesquisar CVEs (GET /rest/json/cves/2.0)",
	NvdCveHistoryShort:  "Pesquisar o histórico de alterações de CVEs (GET /rest/json/cvehistory/2.0)",
	NvdCpesShort:        "Pesquisar o dicionário de CPEs (GET /rest/json/cpes/2.0)",
	NvdCpeMatchShort:    "Pesquisar critérios de correspondência de CPE (GET /rest/json/cpematch/2.0)",
	NvdSourceShort:      "Listar fontes de dados (GET /rest/json/source/2.0)",
	NvdFound:            "%d de %d resultados",
	NvdNextCursor:       "Próxima página: --cursor %s",
	NvdFlagFullResponse: "Exibir a resposta completa da NVD, incluindo totalResults e nextCursor",

	PackageIntelVulnerabilityPackagesShort: "Listar os pacotes afetados por um CVE",
	PackageIntelVulnerabilityPackagesLong: heredoc.Doc(`
		Lista os pacotes afetados por um CVE, em distros e ecossistemas de linguagens.

		Uma linha por pacote com o que o CVE declara sobre ele: status, fixed_version,
		affected_range e remediations. Por padrão, apenas as linhas affected e
		under_investigation são listadas; --status all lista todos os status.

		GET /package-intel/v1/vulnerabilities/{id}/packages. Requer o direito de
		acesso ao Package Intelligence.
	`),
	PackageIntelFound:                   "%d pacotes",
	PackageIntelFoundAll:                "%d pacotes em %d páginas",
	PackageIntelNextCursor:              "Próxima página: --cursor %s",
	PackageIntelCoverage:                "Cobertura: %d de %d ecossistemas cobertos",
	PackageIntelNotCovered:              "Não cobertos: %s",
	PackageIntelFlagEcosystem:           "Apenas estes ecossistemas, por id do catálogo ou alias (repetível ou separado por vírgulas), por exemplo, maven,pypi,debian",
	PackageIntelFlagStatus:              "Status a listar, separados por vírgulas: affected, fixed, not_affected, under_investigation ou all (padrão: affected,under_investigation)",
	PackageIntelFlagRelease:             "Versão da distro conforme listada em GET /package-intel/v1/ecosystems/{eco}, por exemplo, 22.04, 9, leap-15.6 (apenas distros; nunca corresponde a uma linha de linguagem)",
	PackageIntelFlagBinary:              "Uma linha por pacote binário em vez de por pacote-fonte (apenas distros; as linhas de linguagem não mudam)",
	PackageIntelFlagLimit:               "Linhas por página, de 1 a 1000 (padrão da API: 100)",
	PackageIntelFlagCursor:              "Continuar a partir de um valor de next_cursor",
	PackageIntelFlagAll:                 "Paginar automaticamente via next_cursor e emitir um único array data combinado",
	PackageIntelFlagFullResponse:        "Exibir o envelope completo da resposta, incluindo _meta.coverage e next_cursor",
	PackageIntelHintRoleRequired:        "seu token não tem o direito de acesso ao Package Intelligence.",
	PackageIntelShort:                   "Consultas do Package Intelligence (api /package-intel/v1)",
	PackageIntelVulnerabilitiesShort:    "Package Intelligence por vulnerabilidade (api /package-intel/v1/vulnerabilities)",
	PackageIntelFlagEntitlements:        "Canais pagos a partir dos quais você instala, separados por vírgulas, por exemplo, ubuntu-pro, ubuntu-pro:esm-apps, freexian-elts; as correções deles contam para fixed_version",
	PackageIntelWalkStopped:             "Interrompido antes do fim: a API repetiu um cursor ou enviou uma página vazia; o restante pode estar faltando (next_cursor %s)",
	PackageIntelEcosystemsShort:         "Catálogo do Package Intelligence (api /package-intel/v1/ecosystems)",
	PackageIntelEcosystemsListShort:     "Listar os ecossistemas cobertos pelo Package Intelligence",
	PackageIntelEcosystemsGetShort:      "Exibir um ecossistema por id ou alias",
	PackageIntelEcosystemsPackagesShort: "Percorrer em páginas os pacotes armazenados de um ecossistema",
	PackageIntelEcosystemsBackupShort:   "Baixar o conjunto de dados de um ecossistema",
	PackageIntelEcosystemsBackupLong: heredoc.Doc(`
		Baixa o conjunto de dados de um ecossistema, com todas as suas partes, em
		--dir.

		Cada parte é verificada com o sha256 que a API informa para ela; uma parte que
		não corresponde faz o comando falhar e deixa inalterado qualquer arquivo que
		já exista. --urls exibe as URLs de download assinadas em vez de baixar.

		GET /package-intel/v1/ecosystems/{eco}/backup. Requer o direito de acesso ao
		Package Intelligence.
	`),
	PackageIntelPackagesShort:    "Package Intelligence por pacote (api /package-intel/v1/packages)",
	PackageIntelPackagesGetShort: "Consultar uma versão de pacote por purl ou hash do artefato",
	PackageIntelPackagesGetLong: heredoc.Doc(`
		Consulta uma versão de pacote por purl ou pelo checksum de um artefato. Um
		argumento que começa com pkg: é um purl; qualquer outro é um hash.

		Um resultado vazio nem sempre é um resultado limpo: quando a API não tem
		nenhum registro da versão, ela informa que a resposta não está decidida, e
		este comando avisa. Por padrão, apenas as vulnerabilidades affected e
		under_investigation são listadas; --status all lista todos os status.

		GET /package-intel/v1/packages. Requer o direito de acesso ao Package
		Intelligence.
	`),
	PackageIntelPackagesBatchShort: "Consultar muitas versões de pacote por purl ou hash do artefato",
	PackageIntelPackagesBatchLong: heredoc.Doc(`
		Consulta muitas versões de pacote de uma vez, a partir de argumentos, de
		--from-file ou de stdin, uma por linha. Uma entrada que começa com pkg: é um
		purl; qualquer outra é um hash. As entradas são enviadas em lotes de 100 purls
		ou 1.000 hashes por requisição.

		A saída são os registros correspondentes; a contagem de entradas sem
		correspondência vai para stderr, e --full mantém _meta.unmatched. Um purl que
		a API não consegue ler, ou que está fora dos ecossistemas cobertos, faz toda a
		requisição dele falhar.

		POST /package-intel/v1/packages/batch. Requer o direito de acesso ao Package
		Intelligence.
	`),
	PackageIntelFilesShort:    "Package Intelligence por arquivo (api /package-intel/v1/files)",
	PackageIntelFilesGetShort: "Consultar arquivos vulneráveis por hash, por pacote ou por CVE",
	PackageIntelFilesGetLong: heredoc.Doc(`
		Consulta arquivos vulneráveis de uma destas três formas:

		  --hash   as versões de pacote que incluem este arquivo
		  --purl   todos os arquivos vulneráveis desta versão de pacote
		  --cve    todos os arquivos que evidenciam esta CVE, uma página por vez

		--cve junto com --hash ou --purl mantém apenas as correspondências que citam
		a CVE. --cursor, --limit e --all se aplicam somente a --cve.

		GET /package-intel/v1/files. Requer o direito de acesso ao Package
		Intelligence.
	`),
	PackageIntelFilesBatchShort:   "Consultar muitos hashes de arquivo, 1.000 por requisição",
	PackageIntelStatusShort:       "Exibir a integridade do Package Intelligence e de cada conjunto de dados",
	PackageIntelOpenAPIShort:      "Exibir o documento OpenAPI do Package Intelligence",
	PackageIntelEcosystemsFound:   "%d ecossistemas",
	PackageIntelVersionsFound:     "%d versões de pacote",
	PackageIntelFilesFound:        "%d arquivos",
	PackageIntelFilesFoundAll:     "%d arquivos em %d páginas",
	PackageIntelMatch:             "Correspondência: %s",
	PackageIntelUndetermined:      "Indeterminado, nunca limpo: %s",
	PackageIntelBatchSkipped:      "Não enviados, %d purls cujo tipo nenhum ecossistema cobre (contados como sem correspondência): %s",
	PackageIntelBatchUndetermined: "%s: indeterminado, nunca limpo: %s",
	PackageIntelBackupDownloaded:  "%d arquivos baixados em %s; uma parte sem sha256 não foi verificada",
	PackageIntelUndecided:         "Não decidido (match: %s): nenhum registro responde por esta versão, portanto um resultado vazio não significa que ela esteja limpa",
	PackageIntelReputation:        "%[1]s está sinalizado como %[2]s por %[3]s",
	PackageIntelBatchMatched:      "%d de %d entradas com correspondência",
	PackageIntelBatchUnmatched:    "%d entradas sem correspondência; --full as lista em _meta.unmatched",
	PackageIntelStatusNotOK:       "O Package Intelligence está %s: %s",
	PackageIntelBackupInfo:        "Backup de %s: %d arquivos, gerado em %s",
	PackageIntelBackupFile:        "Baixando %s",
	PackageIntelBackupNoSHA256:    "%s: a API não informou nenhum sha256, portanto não foi verificado",
	PackageIntelBackupComplete:    "%d arquivos baixados e verificados em %s",
	PackageIntelFlagKind:          "Apenas este tipo: language ou os",
	PackageIntelFlagName:          "Apenas pacotes com este nome",
	PackageIntelFlagNamespace:     "Apenas pacotes neste namespace",
	PackageIntelFlagBrowseCVE:     "Apenas pacotes afetados por uma CVE, por exemplo, CVE-2021-44228",
	PackageIntelFlagArch:          "Arquitetura da distribuição, por exemplo, amd64, x86_64 (somente distribuições)",
	PackageIntelFlagUpdatedSince:  "Apenas pacotes atualizados desde este instante RFC 3339, por exemplo, 2026-12-01T00:00:00Z",
	PackageIntelFlagAlgorithm:     "Algoritmo de hash quando o comprimento é ambíguo: md5, sha1, sha256, sha512 ou blake2b-256",
	PackageIntelFlagPackageType:   "source ou binary (somente distribuições)",
	PackageIntelFlagFromFile:      "Ler as entradas de um arquivo, uma por linha (comentários com # e linhas em branco são ignorados)",
	PackageIntelFlagHash:          "O SHA-1, o SHA-1 de blob do Git ou o SHA-256 de um arquivo",
	PackageIntelFlagPurl:          "O purl de uma versão de pacote",
	PackageIntelFlagFilesCVE:      "Um id de CVE, por exemplo, CVE-2021-44228",
	PackageIntelFlagFileEcosystem: "Apenas correspondências neste ecossistema",
	PackageIntelFlagTier:          "Níveis de evidência, separados por vírgulas: fix-commit, distro-patch, version-diff, whole-release ou all (padrão fix-commit,distro-patch)",
	PackageIntelFlagDir:           "Diretório no qual baixar",
	PackageIntelFlagURLs:          "Exibir as URLs de download assinadas em vez de baixar",

	BackupShort: "Obter ou baixar um arquivo de dados em massa",
	BackupLong: heredoc.Doc(`
		Obter ou baixar um arquivo de dados em massa.

		  backup url|download <index>           v3, os registros nativos do índice
		  backup advisory url|download <feed>   v4, registros CVE 5.2, um por CVE
	`),
	BackupListShort:     "Listar os índices com backup disponível",
	BackupListFull:      "Listando %d backups",
	BackupUrlShort:      "Obter a URL assinada temporária do backup de um índice",
	BackupDownloadShort: "Baixar o backup de um índice",

	BackupDownloadInfo:     "Baixando o backup de %s, criado em %s",
	BackupDownloadProgress: "Baixando o backup como %s",
	BackupDownloadComplete: "Backup baixado com sucesso",

	BackupAdvisoryShort:         "Baixar o backup de um feed de advisories v4",
	BackupAdvisoryOverwrite:     "%s não tem data e hora no nome; um novo download o substitui no mesmo lugar",
	BackupAdvisoryListShort:     "Listar os feeds de advisories com backup disponível (GET /v4/backup)",
	BackupAdvisoryListFull:      "Listando %d backups de feeds de advisories",
	BackupAdvisoryUrlShort:      "Obter a URL assinada temporária do backup de um feed de advisories (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadShort: "Baixar o backup de um feed de advisories (GET /v4/backup/{feed})",
	BackupAdvisoryDownloadInfo:  "Baixando o backup do feed de advisories %s",
	BackupAdvisoryErrorRequired: "o nome do feed é obrigatório",
	BackupAdvisoryUnavailable:   "nenhum backup disponível no momento para o feed '%s'",

	CpeShort:               "Consultar CVEs relacionados a um CPE especificado",
	CpeExample:             "vulncheck cpe \"%s\"",
	CpeNoCves:              "Nenhum CVE encontrado para o CPE %s",
	CpeCvesFound:           "%d CVEs encontrados para o CPE %s",
	CpeErrorSchemeRequired: "o esquema CPE é obrigatório",

	PurlShort:               "Consultar CVEs ou vulnerabilidades de um PURL especificado",
	PurlExample:             "vulncheck purl \"%s\"",
	PurlErrorSchemeRequired: "o esquema PURL é obrigatório",

	PurlNoVulns:    "Nenhuma vulnerabilidade encontrada para o PURL %s",
	PurlVulnFound:  "1 vulnerabilidade encontrada para o PURL %s",
	PurlVulnsFound: "%d vulnerabilidades encontradas para o PURL %s",
	PurlMalicious:  "o PURL %s está sinalizado como malicioso (fonte: %s)",

	RuleShort:                 "Consultar uma regra especificada do Initial Access Intelligence",
	RuleErrorRequired:         "o nome da regra é obrigatório",
	RuleExample:               "vulncheck rule \"%s\" \nvulncheck rule \"%s\"",
	RuleErrorRuleNameRequired: "o nome da regra é obrigatório",

	TagShort:                "Listar tags do IP Intelligence",
	TagExample:              "vulncheck tag \"%s\"",
	TagErrorTagNameRequired: "o nome da tag é obrigatório",

	PdnsShort:                 "Listar registros do Protective DNS do IP Intelligence",
	PdnsExample:               "vulncheck pdns \"%s\"",
	PdnsErrorListNameRequired: "o nome da lista é obrigatório",

	ScanShort:                   "Verificar vulnerabilidades em um diretório",
	ScanExample:                 "vulncheck scan /path/to/directory",
	ScanSbomStart:               "Gerando o SBOM",
	ScanSbomLoad:                "Carregando o arquivo SBOM %s",
	ScanSbomEnd:                 "SBOM criado",
	ScanSbomLoaded:              "Arquivo SBOM carregado",
	ScanExtractPurlStart:        "Extraindo PURLs",
	ScanExtractPurlEnd:          "%d PURLs extraídos",
	ScanScanPurlStart:           "Verificando PURLs",
	ScanScanPurlStartOffline:    "[OFFLINE] Verificando PURLs",
	ScanScanPurlProgress:        "Verificando PURLs [%d/%d]",
	ScanScanPurlProgressOffline: "[OFFLINE] Verificando PURLs [%d/%d]",
	ScanScanPurlEnd:             "Verificação de PURLs: %d vulnerabilidades encontradas em %d pacotes",
	ScanScanPurlEndPartial:      "Verificação de PURLs: %d vulnerabilidades encontradas em %d de %d pacotes",
	ScanUnprocessed:             "%d de %d componentes não puderam ser avaliados e não foram contabilizados acima:",
	ScanUnprocessedMore:         "  ...e mais %d (veja a lista completa no arquivo de saída da varredura)",
	ScanMalicious:               "Componentes sinalizados como maliciosos (%d):",
	ScanScanPurlEndOffline:      "[OFFLINE] Verificação de PURLs: %d vulnerabilidades encontradas em %d pacotes",

	ScanScanCpeStartOffline:    "[OFFLINE] Verificando CPEs",
	ScanScanCpeProgressOffline: "[OFFLINE] Verificando CPEs [%d/%d]",
	ScanScanCpeEndOffline:      "[OFFLINE] Verificação de CPEs: %d vulnerabilidades encontradas em %d CPEs",

	ScanExtractCpeStart: "Extraindo CPEs",
	ScanExtractCpeEnd:   "%d CPEs extraídos",

	ScanVulnMetaStart: "Obtendo metadados de vulnerabilidades",
	ScanVulnMetaEnd:   "Metadados de vulnerabilidades obtidos",

	ScanVulnOfflineMetaStart: "[OFFLINE] Obtendo metadados de vulnerabilidades",
	ScanVulnOfflineMetaEnd:   "[OFFLINE] Metadados de vulnerabilidades obtidos",

	ScanVulnOfflineMetaUnavailable: "As pontuações CVSS, o status KEV e as descrições não estão disponíveis porque o índice vulncheck-nvd2 não está em cache. Execute: vulncheck offline sync --add vulncheck-nvd2",

	ScanNoCvesFound:            "Nenhuma vulnerabilidade encontrada em %d pacotes",
	ScanBenchmark:              "Varredura concluída em %s",
	ScanErrorDirectoryRequired: "Erro: o diretório é obrigatório",

	UpgradeShort: "Atualizar a CLI do vulncheck para a versão mais recente",
	UpgradeLong: heredoc.Doc(`
			Atualiza a CLI do vulncheck para a versão mais recente, baixando
			e instalando o binário adequado à sua plataforma a partir das releases do GitHub.
		`),

	UpgradeLatestShort: "Atualizar para a versão mais recente",
	UpgradeLatestLong:  "Atualizar para a versão mais recente da CLI.",

	UpgradeStatusShort: "Verificar o status da atualização",
	UpgradeStatusLong:  "Verificar se há uma nova versão da CLI disponível.",

	ErrorUnauthorized: "Erro: não autorizado. Tente se autenticar com: vulncheck auth login",
	ErrorNoToken:      "Nenhum token encontrado. Execute `vulncheck auth login` para se autenticar ou defina a variável de ambiente `VULNCHECK_API_TOKEN`.",

	OfflineStatusShort: "Verificar o status do banco de dados offline",
	OfflineStatusLong:  "Verificar o status do banco de dados offline",

	HelpUsage:                    "Uso:",
	HelpAliases:                  "Aliases:",
	HelpExamples:                 "Exemplos:",
	HelpAvailableCommands:        "Comandos disponíveis:",
	HelpAdditionalCommands:       "Comandos adicionais:",
	HelpFlags:                    "Flags:",
	HelpGlobalFlags:              "Flags globais:",
	HelpAdditionalTopics:         "Tópicos de ajuda adicionais:",
	HelpMoreInfo:                 "Use \"%s\" para obter mais informações sobre um comando.",
	HelpCommandShort:             "Ajuda sobre qualquer comando",
	HelpCommandLong:              "Help mostra a ajuda de qualquer comando do aplicativo.\nDigite %[1]s help [path to command] para ver todos os detalhes.",
	CompletionShort:              "Gerar o script de preenchimento automático para o shell especificado",
	CompletionLong:               "Gera o script de preenchimento automático do %[1]s para o shell especificado.\nConsulte a ajuda de cada subcomando para saber como usar o script gerado.\n",
	CompletionShellShort:         "Gerar o script de preenchimento automático para %s",
	CompletionFlagNoDescriptions: "desativar as descrições do preenchimento automático",
	CompletionBashLong:           "Gera o script de preenchimento automático para o shell bash.\n\nEste script depende do pacote 'bash-completion'.\nSe ele ainda não estiver instalado, você pode instalá-lo pelo gerenciador de pacotes do seu sistema operacional.\n\nPara carregar o preenchimento automático na sessão atual do shell:\n\n\tsource <(%[1]s completion bash)\n\nPara carregar o preenchimento automático em todas as novas sessões, execute uma vez:\n\n#### Linux:\n\n\t%[1]s completion bash > /etc/bash_completion.d/%[1]s\n\n#### macOS:\n\n\t%[1]s completion bash > $(brew --prefix)/etc/bash_completion.d/%[1]s\n\nVocê precisa iniciar um novo shell para que esta configuração tenha efeito.\n",
	CompletionZshLong:            "Gera o script de preenchimento automático para o shell zsh.\n\nSe o preenchimento automático do shell ainda não estiver ativado no seu ambiente,\nserá preciso ativá-lo. Você pode executar o seguinte uma vez:\n\n\techo \"autoload -U compinit; compinit\" >> ~/.zshrc\n\nPara carregar o preenchimento automático na sessão atual do shell:\n\n\tsource <(%[1]s completion zsh)\n\nPara carregar o preenchimento automático em todas as novas sessões, execute uma vez:\n\n#### Linux:\n\n\t%[1]s completion zsh > \"${fpath[1]}/_%[1]s\"\n\n#### macOS:\n\n\t%[1]s completion zsh > $(brew --prefix)/share/zsh/site-functions/_%[1]s\n\nVocê precisa iniciar um novo shell para que esta configuração tenha efeito.\n",
	CompletionFishLong:           "Gera o script de preenchimento automático para o shell fish.\n\nPara carregar o preenchimento automático na sessão atual do shell:\n\n\t%[1]s completion fish | source\n\nPara carregar o preenchimento automático em todas as novas sessões, execute uma vez:\n\n\t%[1]s completion fish > ~/.config/fish/completions/%[1]s.fish\n\nVocê precisa iniciar um novo shell para que esta configuração tenha efeito.\n",
	CompletionPowershellLong:     "Gera o script de preenchimento automático para o PowerShell.\n\nPara carregar o preenchimento automático na sessão atual do shell:\n\n\t%[1]s completion powershell | Out-String | Invoke-Expression\n\nPara carregar o preenchimento automático em todas as novas sessões, adicione a saída do comando\nacima ao seu perfil do PowerShell.\n",

	// Advisory query flags and validation.
	AdvisoryFlagFeed:            "Filtrar pelo nome do feed de advisories (veja 'vulncheck advisory feeds')",
	AdvisoryFlagCve:             "Filtrar por ID de CVE, ex.: CVE-2019-12255",
	AdvisoryFlagVendor:          "Filtrar pelo nome do fornecedor",
	AdvisoryFlagProduct:         "Filtrar pelo nome do produto",
	AdvisoryFlagPlatform:        "Filtrar por sistema operacional ou plataforma",
	AdvisoryFlagVersion:         "Filtrar pela versão do produto (compatível com semver)",
	AdvisoryFlagCpe:             "Filtrar por CPE",
	AdvisoryFlagPurl:            "Filtrar por URL de pacote",
	AdvisoryFlagPackageName:     "Filtrar pelo nome do pacote",
	AdvisoryFlagReferenceURL:    "Filtrar por URL de referência",
	AdvisoryFlagReferenceTag:    "Filtrar por tag de referência",
	AdvisoryFlagDescriptionLang: "Filtrar pelo idioma da descrição",
	AdvisoryFlagUpdatedAfter:    "Atualizado depois de uma data RFC3339 ou expressão de data, ex.: now-30d",
	AdvisoryFlagUpdatedBefore:   "Atualizado antes de uma data RFC3339 ou expressão de data",
	AdvisoryFlagLimit:           "Registros por página (máx. %d, padrão %d); ignorado com --all",
	AdvisoryFlagPage:            "Número da página; página x limite não pode passar de 10000",
	AdvisoryFlagCursor:          "Continuar a partir de um valor next_cursor emitido por --full; a única forma de passar da janela de resultados sem --all",
	AdvisoryFlagStartCursor:     "Iniciar a paginação por cursor, para que --full informe um next_cursor de onde continuar",
	AdvisoryFlagAll:             "Paginar automaticamente por cursor no tamanho máximo de página (%d) e emitir todos os registros correspondentes; não pode ser combinado com --page",
	AdvisoryFlagFull:            "Exibir o envelope completo da resposta, incluindo _meta",
	AdvisoryAllWithPage:         "--all não pode ser combinado com --page; --all percorre todas as páginas por cursor",
	AdvisoryAllWithCursor:       "--all não pode ser combinado com --cursor ou --start-cursor; ele mesmo conduz a paginação por cursor",
	AdvisoryAllWithLimit:        "--all não pode ser combinado com --limit %d; ele sempre percorre no tamanho máximo de página de %d",
	FeedNotFound:                "o feed de advisories '%s' não existe",
	FeedNotFoundSuggest:         "o feed de advisories '%s' não existe; você quis dizer: %s",
	FeedNotFoundPrompt:          "O feed de advisories '%s' não existe. Você quis dizer um destes?",
	IndexNotFound:               "o índice '%s' não existe",
	IndexNotFoundSuggest:        "o índice '%s' não existe; você quis dizer: %s",
	IndexNotFoundPrompt:         "O índice '%s' não existe. Você quis dizer um destes?",
	IndexNameRequired:           "o nome do índice é obrigatório",
	IndexInvalidFlagValue:       "valor inválido para --%s: %v",
	IndexFlagAll:                "Paginar automaticamente via next_cursor e emitir um único array data combinado",

	// Labels for key/value output (r.Stat).
	StatPagesWalked:     "Páginas percorridas",
	StatPageSize:        "Tamanho da página",
	StatPage:            "Página",
	StatPageOf:          "%d de %d",
	StatLimit:           "Limite",
	StatNextCursor:      "Próximo cursor",
	StatResultsFound:    "Resultados encontrados",
	StatResultsFiltered: "Resultados encontrados/filtrados",
	StatSearchDuration:  "Duração da busca",
	StatSeconds:         "%.2f segundos",
	StatVulnsFound:      "Vulnerabilidades encontradas",
	StatTokenSource:     "Origem do token",
	StatFeed:            "Feed",
	StatCorpus:          "Corpus",
	StatFormat:          "Formato",
	StatExpires:         "Expira",
	StatFilename:        "Nome do arquivo",
	StatDateAdded:       "Data de inclusão",

	// Batch lookups and lookup flags.
	BatchRequiresJSON: "consultas %s em lote exigem saída --json",
	FlagFromFileCPE:   "Ler CPEs de um arquivo, um por linha (comentários # e linhas em branco são ignorados)",
	FlagFromFilePURL:  "Ler PURLs de um arquivo, um por linha (comentários # e linhas em branco são ignorados)",
	FlagFromFileList:  "Ler nomes de listas de um arquivo, um por linha",
	FlagFromFileTag:   "Ler nomes de tags de um arquivo, um por linha",
	RuleResults:       "Resultados",
	RuleFlagTable:     "Exibir como tabela",

	// NVD flags.
	NvdFlagResultsPerPage:    "Resultados por página (o máximo do endpoint também é o padrão)",
	NvdFlagStartIndex:        "Deslocamento, a partir de zero, do primeiro resultado",
	NvdFlagCursor:            "Paginação por cursor: passe \"\" para a primeira página e depois o nextCursor de cada resposta (veja --full)",
	NvdFlagLastModStart:      "Última modificação em ou depois de, ISO-8601. Requer --last-mod-end-date",
	NvdFlagLastModEnd:        "Última modificação em ou antes de, ISO-8601. Requer --last-mod-start-date",
	NvdFlagCveID:             "Um único ID de CVE, ex.: CVE-2021-44228",
	NvdFlagCveIDs:            "IDs de CVE separados por vírgulas",
	NvdFlagCpeName:           "Um nome CPE 2.3 completo; CVEs cujas configurações correspondem a ele",
	NvdFlagIsVulnerable:      "Somente CVEs em que --cpe-name está marcado como vulnerável",
	NvdFlagVirtualMatch:      "Um nome ou prefixo CPE 2.3 comparado com os critérios de configuração",
	NvdFlagVersionStart:      "Limite inferior de versão; requer --virtual-match-string e --version-start-type",
	NvdFlagVersionEnd:        "Limite superior de versão; requer --virtual-match-string e --version-end-type",
	NvdFlagBoundType:         "including ou excluding",
	NvdFlagVulnStatuses:      "Valores de vulnStatus separados por vírgulas, ex.: Analyzed,Modified",
	NvdFlagCveTag:            "disputed, unsupported-when-assigned ou exclusively-hosted-service",
	NvdFlagNoRejected:        "Excluir CVEs rejeitadas",
	NvdFlagHasKev:            "Somente CVEs do catálogo KEV da CISA",
	NvdFlagVcVulnerableCPEs:  "Incluir em cada registro a lista plana vcVulnerableCPEs da VulnCheck",
	NvdFlagPubStart:          "Publicado em ou depois de, ISO-8601. Requer --pub-end-date",
	NvdFlagPubEnd:            "Publicado em ou antes de, ISO-8601. Requer --pub-start-date",
	NvdFlagSourceIdentifier:  "Somente CVEs desta fonte, ex.: cve@mitre.org",
	NvdFlagHistoryCveID:      "Somente alterações desta CVE",
	NvdFlagEventName:         "Somente alterações deste tipo, ex.: \"CVE Modified\"",
	NvdFlagChangeStart:       "Alterado em ou depois de, ISO-8601. Requer --change-end-date",
	NvdFlagChangeEnd:         "Alterado em ou antes de, ISO-8601. Requer --change-start-date",
	NvdFlagCpeNameID:         "Uma única entrada do dicionário pelo seu UUID do NVD",
	NvdFlagCpeMatchString:    "Um nome ou prefixo CPE 2.3, ex.: cpe:2.3:a:apache:log4j",
	NvdFlagMatchCriteriaCpes: "Os nomes CPE para os quais este UUID de critérios de correspondência é resolvido",
	NvdFlagCpeMatchCveID:     "Os critérios de correspondência nas configurações desta CVE",
	NvdFlagMatchCriteriaID:   "Um único critério de correspondência pelo seu UUID do NVD",
	NvdFlagSourceOnly:        "Somente a fonte com este identificador, ex.: cve@mitre.org",

	// Offline lookups and sync.
	OfflineIndexRequired:     "o índice %s é necessário para continuar",
	OfflineSearching:         "Buscando no índice %s, atualizado pela última vez em %s",
	OfflinePurlUnsupportedOS: "consultas PURL offline para este sistema operacional ainda não são suportadas; entre em contato com support@vulncheck.com",
	IpintelTimeframeRequired: "requer um argumento de período: o período (3d, 10d ou 30d)",
	IpintelTimeframeInvalid:  "período inválido: %s. Deve ser um de %v",
	IpintelFilterRequired:    "requer pelo menos uma flag de filtro",
	IpintelNotCached:         "o índice ipintel-%s é necessário para este comando e não está em cache",
	IpintelResultLine:        "%2d. IP: %-15s País: %-15s ASN: %-10s ID: %s",
	SyncUnexpectedArg:        "argumento inesperado %q; use --add %s para sincronizar esse índice",
	SyncPurged:               "Todos os índices em cache foram removidos.",
	SyncNothing:              "nenhum índice para sincronizar; passe --add <name> (repetível), --remove <name> ou --purge",
	SyncSelect:               "Selecione os índices para sincronizar",
	SyncCompleted:            "Sincronização concluída em: %s",
	SyncNotCached:            "o índice %s é necessário e ainda não está em cache; execute primeiro `vulncheck offline sync --add %s`",
	SyncPrompt:               "O índice %s é necessário e ainda não está em cache. Deseja baixá-lo?",
	PackagesExpectOneCVE:     "esperado um ID de CVE, recebidos %d",

	// Authentication.
	LoginInvalidChoice:       "Escolha inválida",
	LoginTokenPrompt:         "Digite seu token de autenticação",
	LoginTokenVerifyFailed:   "Falha ao verificar o token: %v",
	LoginTokenInvalid:        "O token informado é inválido",
	LoginWebUnavailable:      "este método não está disponível; tente vulncheck auth login token",
	LoginWebLaunching:        "Tentando abrir console.vulncheck.com no seu navegador...",
	LoginWebAwaiting:         " Aguardando verificação...",
	LoginWebDenied:           "solicitação negada",
	LoginEnvSet:              "%s está definida, então a CLI já se autentica com ela e `auth login` não teria efeito",
	LoginEnvSetShadowedHint:  "já existe outro token salvo no seu arquivo de configuração. Para usá-lo, %s, ou continue usando o token do ambiente como está.",
	LoginEnvSetHint:          "nada a fazer se esse for o token que você quer. Para salvar outra credencial no arquivo de configuração, primeiro %s.",
	LoginSelectMethod:        "Selecione um método de autenticação",
	LoginMethodWeb:           "Entrar com um navegador web (não funciona com o Safari)",
	LoginMethodToken:         "Colar um token de autenticação",
	LoginSelectFailed:        "Falha ao selecionar o método de autenticação: %v",
	LoginExistingToken:       "Você já tem um token salvo. Deseja invalidá-lo primeiro?",
	Yes:                      "Sim",
	No:                       "Não",
	LoginRemoveFailed:        "Falha ao remover o token da configuração",
	LoginTokenRemovedInvalid: "O token era inválido; removendo-o da configuração",
	LoginTokenInvalidated:    "Token invalidado com sucesso",
	LoginVerifying:           " Verificando o token...",
	LoginVerifiedEnv:         "Verificado como %s (%s) usando o token de %s; arquivo de configuração não modificado",
	LoginSaveFailed:          "Falha ao salvar o token: %v",
	LoginAuthenticated:       "Autenticado como %s (%s)",
	LogoutEnvSet:             "%s está definida; `auth logout` não pode remover uma variável de ambiente",
	LogoutEnvSetShadowedHint: "para revogar e remover o token salvo no seu arquivo de configuração, %s e depois execute `vulncheck auth logout` novamente.",
	LogoutEnvSetHint:         "para deixar de usá-lo, %s; revogue-o com `vulncheck token remove <id>` se ele não deve mais funcionar.",
	AuthStatusEnvVar:         "variável de ambiente %s",
	AuthStatusConfigFile:     "arquivo de configuração",
	AuthStatusTokenRejected:  "token rejeitado pelo servidor",
	AuthStatusOverriding:     "%s está substituindo outro token salvo no seu arquivo de configuração.",
	UnsetHintOne:             "remova %s do seu ambiente",
	UnsetHintMany:            "remova %s e %s do seu ambiente",
	AuthHintShadowed:         "o token em uso veio de %s, que substitui o outro token salvo no seu arquivo de configuração. Para usar o salvo, %s.",
	AuthHintEnvNotConfig:     "o token em uso veio de %s, não do seu arquivo de configuração.",
	AuthHintEnv:              "o token em uso veio de %s.",
	HintLabel:                "dica: %s\n",
	AuthHelpGitHubActions:    "vulncheck: Para usar a CLI da VulnCheck em um workflow do GitHub Actions, defina a variável de ambiente VULNCHECK_API_TOKEN. Exemplo:\n  env:\n    VULNCHECK_API_TOKEN: ${{ secrets.VULNCHECK_API_TOKEN }}\nSubstitua pelo nome do seu próprio secret; vulncheck-oss/action usa VC_TOKEN, que também continua sendo aceito.\nObserve que um secret inexistente se expande para uma string vazia, o que aqui equivale a não ter token.\n",
	AuthHelpCI:               "vulncheck: Para usar a CLI da VulnCheck em automações, defina a variável de ambiente VULNCHECK_API_TOKEN.\n",
	AuthHelpDefault:          "Para começar a usar a CLI da VulnCheck, execute: vulncheck auth login\nComo alternativa, defina a variável de ambiente VULNCHECK_API_TOKEN com um token da VulnCheck obtido no portal da VulnCheck, em https://console.vulncheck.com/token.\n",

	// Error messages the classifier gives API and network failures.
	ErrCancelled:         "cancelado",
	ErrUnauthorizedToken: "não autorizado: o token está ausente ou é inválido",
	ErrPaymentRequired:   "pagamento necessário: este endpoint não está incluído na sua assinatura",
	ErrForbidden:         "proibido: o token não tem permissão para este recurso",
	ErrNotFound:          "não encontrado",
	ErrRateLimited:       "limite de requisições excedido; tente novamente mais tarde",
	ErrNetwork:           "erro de rede: %s",
	ErrRequestFailed:     "falha na requisição: %s",
	ErrDNS:               "falha na resolução de DNS: %s",

	// Scan.
	ScanEnrichWithInput: "--enrich não tem efeito ao ler um SBOM pronto via --sbom-input-file",
	ScanEnrichOffline:   "--enrich requer acesso à rede e não pode ser combinado com --offline",
	ScanLoadingSbom:     "Carregando o SBOM de %s",
	ScanLoadedSbom:      "SBOM carregado de %s",
	ScanCpeOnlineSoon:   "A extração e a verificação de CPE no modo online chegam em breve",
	ScanSavingSbom:      "Salvando o SBOM em %s",
	ScanSbomSaved:       "SBOM salvo em %s",
	ScanSavingResults:   "Salvando os resultados em %s",
	ScanResultsSaved:    "Resultados salvos em %s",
	ScanSbomOnlyDone:    "Geração do SBOM concluída com sucesso",
	ScanFlagOffline:     "Usar o modo offline para encontrar CVEs; requer índices em cache",
	ScanFlagOfflineMeta: "Usar com o modo offline para preencher os metadados de CVE; requer o índice vulncheck-nvd2 em cache",
	ScanFlagWarnOnIndex: "Quando um índice não estiver disponível localmente, mostrar um aviso em vez de encerrar",
	ScanFlagDisableUI:   "Desativar elementos interativos da interface (barras de progresso, spinners)",

	// Tokens.
	TokenFlagAllowStdout:    "Incluir o token recém-criado no JSON do stdout. Desativado por padrão: o token é gravado no stderr em uma linha própria, para que uma captura com `> file.json` nunca contenha o segredo.",
	TokenFlagLimit:          "Tamanho da página; 0 usa o padrão do servidor",
	TokenFlagPage:           "Número da página a partir de 1; 0 começa na primeira página",
	TokenFlagAll:            "Paginar automaticamente por todas as páginas e emitir uma lista combinada",
	TokenBrowseNeedsTTY:     "token browse exige um terminal interativo; use `vulncheck token list --json`",
	TokenNotFound:           "token selecionado não encontrado",
	TokenLabelPrompt:        "Digite um rótulo para o novo token",
	TokenCreated:            "Token criado",
	TokenCopyNow:            "Seu novo token (copie agora, ele não será exibido novamente):",
	PressEnter:              "Pressione Enter para continuar...",
	TokenDetails:            "Detalhes do token",
	LabelSource:             "Origem:",
	LabelLocation:           "Local:",
	LabelLastActivity:       "Última atividade:",
	TokenChooseAction:       "Escolha uma ação",
	TokenActionBack:         "Voltar à lista de tokens",
	TokenActionDelete:       "Excluir token",
	TokenActionQuit:         "Sair",
	TokenInvalidAction:      "ação inválida",
	TokenDeleteConfirm:      "Tem certeza de que deseja excluir o token %s?",
	TokenDeleteIrreversible: "Esta ação não pode ser desfeita.",

	// Upgrade.
	UpgradeFlagForce:              "Forçar a atualização mesmo que a versão mais recente já esteja instalada",
	UpgradeFlagVersion:            "Atualizar para uma versão específica (ex.: 1.0.0)",
	UpgradeFetchLatestFailed:      "falha ao obter a versão mais recente: %v",
	UpgradeFetchVersionFailed:     "falha ao obter a versão %s: %v",
	UpgradeInvalidCurrent:         "versão atual inválida: %v",
	UpgradeInvalidLatest:          "versão mais recente inválida: %v",
	UpgradePlatformAssetFailed:    "falha ao determinar o asset da plataforma: %v",
	UpgradeAssetNotFound:          "asset %s não encontrado na versão %s",
	UpgradeInstallFailed:          "falha ao baixar e instalar: %v",
	UpgradeFromDev:                "🔄 Atualizando do build de desenvolvimento para %s...\n",
	UpgradeFromTo:                 "🔄 Atualizando de %s para %s...\n",
	UpgradeForceFromDev:           "🔄 Forçando a atualização do build de desenvolvimento para %s...\n",
	UpgradeForceFromTo:            "🔄 Forçando a atualização de %s para %s...\n",
	UpgradeAlreadyLatest:          "✅ Já está na versão mais recente (%s)\n",
	UpgradeSuccess:                "✅ Atualizado com sucesso para a versão %s!\n",
	UpgradeChangelog:              "🔗 Changelog: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeDownloading:            "📥 Baixando %s...\n",
	UpgradeChecksumVerified:       "🔒 Checksum SHA-256 verificado\n",
	UpgradeExtracting:             "📦 Extraindo %s...\n",
	UpgradeBackupCreated:          "💾 Backup criado em %s\n",
	UpgradeInstalling:             "🔧 Instalando o novo binário...\n",
	UpgradeInitiated:              "✅ Atualização iniciada. O binário será substituído em instantes.\n",
	UpgradeCheckingCurrent:        "Verificando a versão atual",
	UpgradeCurrentDev:             "Versão atual: %s (build de desenvolvimento)",
	UpgradeCurrent:                "Versão atual: %s",
	UpgradeFetchingLatest:         "Obtendo a versão mais recente no GitHub",
	UpgradeLatestAvailable:        "Versão mais recente disponível: %s",
	UpgradeCheckingPlatform:       "Verificando a compatibilidade da plataforma",
	UpgradePlatformUnavailable:    "Versão específica da plataforma (%s) indisponível",
	UpgradePlatformFound:          "Asset da plataforma encontrado: %s",
	UpgradePlatformUnavailableFor: "⚠️  Versão específica da plataforma (%s) indisponível para a versão %s\n",
	UpgradeLatestStable:           "💡 A versão estável mais recente é %s\n",
	UpgradeReleaseNotes:           "🔗 Notas da versão: https://github.com/vulncheck-oss/cli/releases/tag/v%s\n",
	UpgradeRunLatestInstall:       "💡 Execute 'vulncheck upgrade latest' para instalar a versão estável mais recente",
	UpgradeAvailable:              "⬆️  Atualização disponível! Você pode atualizar de %s para %s\n",
	UpgradeRunLatestUpdate:        "💡 Execute 'vulncheck upgrade latest' para atualizar para a versão mais recente",
	UpgradeRunningLatest:          "✅ Você está usando a versão mais recente (%s)\n",
	UpgradeRunningNewer:           "🚧 Você está usando uma versão (%s) mais nova que a última publicada (%s)\n",

	// Table column headers and other terminal UI text.
	ColName:             "Nome",
	ColTitle:            "Título",
	ColDescription:      "Descrição",
	ColBackup:           "Backup",
	ColWritten:          "Gravado",
	ColFeed:             "Feed",
	ColAffected:         "Afetados",
	ColRefs:             "Refs.",
	ColUpdated:          "Atualizado",
	ColAvailable:        "Disponível",
	ColSource:           "Origem",
	ColLocation:         "Local",
	ColLastActivity:     "Última atividade",
	ColPart:             "Parte",
	ColVendor:           "Fornecedor",
	ColProduct:          "Produto",
	ColVersion:          "Versão",
	ColUpdate:           "Atualização",
	ColEdition:          "Edição",
	ColType:             "Tipo",
	ColNamespace:        "Namespace",
	ColQualifiers:       "Qualificadores",
	ColSubpath:          "Subcaminho",
	ColDetection:        "Detecção",
	ColFixedVersion:     "Versão corrigida",
	ColFixed:            "Corrigido",
	ColCVSSBase:         "CVSS base",
	ColCVSSTemporal:     "CVSS temporal",
	ColIndex:            "Índice",
	ColLastSync:         "Última sincronização",
	ColSize:             "Tamanho",
	CellYes:             "sim",
	CellNo:              "não",
	DownloadError:       "Erro ao baixar: %s\n",
	DownloadProgressOf:  "baixando %s: %d/%d bytes\n",
	DownloadProgress:    "baixando %s: %d bytes\n",
	PressAnyKey:         "Pressione qualquer tecla para sair",
	ProgressStartFailed: "Não foi possível iniciar o progresso: %v",
	Initializing:        "Inicializando...",
	BrowsingIndex:       "Navegando no índice: %s",
}
