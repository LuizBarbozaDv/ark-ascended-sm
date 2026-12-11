# Arquitetura

O Ark Ascended SM é um app **Wails v2**:
- um processo **Go**, que tem toda a lógica, o acesso a disco, os processos e a rede;
- uma interface **HTML/CSS/JS puro** dentro do WebView2.

Não há framework de frontend, bundler nem `npm`.

```text
┌──────────────────────── ark-ascended-sm.exe ────────────────────────┐
│                                                                     │
│  WebView2 (frontend/)            Go (package main)                  │
│  ┌───────────────────┐  bind   ┌───────────────────────────────────┐│
│  │ index.html        │ ──────► │ App  (app.go, curseforge.go)      ││
│  │ app.js  i18n.js   │ ◄────── │  ├─ Store    (store.go, SQLite)   ││
│  │ style.css logo.svg│ Promise │  ├─ Manager  (process.go)         ││
│  └───────────────────┘         │  ├─ INI      (ini.go, schema.go)  ││
│                                │  ├─ RCON     (rcon.go)            ││
│                                │  └─ cfClient (curseforge.go)      ││
│                                └───────────────────────────────────┘│
└─────────────────────────────────────────────────────────────────────┘
        │ SteamCMD (processo)   │ ArkAscendedServer.exe   │ HTTPS
        ▼                       ▼  + RCON TCP 127.0.0.1    ▼
   servidores Valve        servidor do jogo         api.curseforge.com
```

## Comunicação entre interface e Go

- O Wails expõe cada **método exportado** de `*App` como `window.go.main.App.<Método>(...)`, que devolve uma `Promise`.
- Um erro Go vira rejeição da Promise. O `app.js` concentra as chamadas em `call(method, ...args)`, que converte a rejeição em `Error`.
- Tipos de retorno (como `ServerView`, `CFPage` e `Setting`) são serializados em JSON. As tags `json:"..."` definem os nomes vistos no JS.
- `frontend/wailsjs/` é **gerado** pelo Wails a cada build. O app não importa esses arquivos (usa `window.go` direto), mas eles ficam no repositório como referência.

**Bindings atuais.** Para a lista completa, rode `grep "func (a \*App) [A-Z]"`.

| Grupo | Métodos |
|---|---|
| Painel | `GetConfig`, `SetConfig`, `Packaged`, `InstallRoot`, `PickFile`, `PickFolder`, `OpenFolder` |
| Servidores | `ListServers`, `CreateServer`, `UpdateServer`, `DeleteServer`, `InspectInstall`, `DefaultInstallDir` |
| Processo | `Start`, `Stop`, `Restart`, `Update` (SteamCMD), `Log`, `Rcon` |
| Config Editor | `Schema`, `ConfigTabs`, `GetSettings`, `SaveSettings`, `PendingSettings`, `GetIni`, `SaveIni` |
| Mod Manager | `CFSearch`, `CFMods`, `CFClasses`, `CFTestKey`, `SetServerMods` |
| Testes | `SelfTestDone` (só com `-tags selftest`) |

## Arquivos Go

| Arquivo | Responsabilidade |
|---|---|
| `main.go` | Abre o `Store`, importa dados virtualizados, cria a janela Wails (instância única, `OnBeforeClose`). |
| `app.go` | Struct `App` e os bindings. Valida estado ("servidor precisa estar parado") e monta `ServerView`. |
| `server.go` | Tipo `Server`, `PanelConfig`, validação (`normalize`), caminhos (`ExePath`, `IniPath`), `LaunchArgs`, `SyncIni`, `ReadExisting` (importar). |
| `store.go` | SQLite (`modernc.org/sqlite`, sem CGO). Tabelas `servers`, `clusters` e `config`, `migrate()`, import do JSON legado. **Único lugar com SQL.** |
| `process.go` | `Manager`: estado por servidor (`stopped`, `running`, `stopping`, `updating`), início, parada via RCON, reinício automático, adoção, SteamCMD, `LogBuffer`. |
| `proc_windows.go` / `proc_other.go` | Código específico do Windows: listar processos, esconder janelas (`hideConsoleWindows`/`keepConsoleHidden`), detectar MSIX. |
| `ini.go` | Leitor e gravador de INI que preserva tudo (comentários, chaves duplicadas, UTF-16). `writeTextFile` grava de forma atômica e cria um `.bak`. |
| `schema.go` | Lista declarativa das opções do Config Editor (`Setting`) e das abas (`ConfigTabs`). |
| `schema_en.go` | Textos em inglês das opções, grupos e abas. |
| `cluster.go` | Clusters: tipos, geração do `-clusterid`, validação da pasta e os bindings da aba Cluster (inclusive `ScanServerFolder`). |
| `import_detect.go` | Na importação, lê mapa, portas, mods e cluster do script de início (`.bat`/`.cmd`) ou, sem ele, do save mais recente. |
| `shortcut.go` | Na primeira abertura, cria o atalho da área de trabalho via PowerShell (`WScript.Shell`) e marca `desktopShortcut` na tabela `config`. Não roda no exe de dev, no autoteste nem com `ARKSM_DATA`. |
| `steamcmd.go` | Acha o `steamcmd.exe` (o caminho configurado em bancos antigos ou o da pasta de dados) e, se faltar, baixa o zip oficial da Valve e extrai. `Manager.Update` chama isso em segundo plano e mostra o andamento no Console. |
| `buildcheck.go` | Versão do servidor: `installedBuild` lê o `appmanifest_2430930.acf` da pasta; `refreshLatestBuild` pergunta ao SteamCMD (`app_info_print`) o buildid público, ao abrir e a cada 30 min. `ServerView.Outdated` liga o aviso no card, e `App.Start`/`App.Restart` atualizam antes de iniciar. Um SteamCMD por vez (`steamcmdMu`, em process.go). |
| `updater.go` | Atualização do próprio painel: `CheckAppUpdate` consulta a última Release no GitHub; `InstallAppUpdate` baixa o exe, troca o atual (renomeia para `.old`), abre o novo com `ARKSM_UPDATED_FROM=<pid>` e fecha. `afterSelfUpdate` (início do `main`) espera o antigo sair, por causa da instância única, e apaga o `.old`. A versão vem de `-ldflags "-X main.appVersion=..."` no workflow; build local é `dev`. |
| `pending.go` | Alterações do Config Editor guardadas enquanto o servidor roda. |
| `clamp.go` | `ClampItemStats` e os `ItemStatClamps` oficiais. |
| `rcon.go` | Cliente Source RCON mínimo. |
| `curseforge.go` | Cliente da API do CurseForge e os bindings do Mod Manager. |
| `i18n.go` | `L(pt, en)` e idioma atual (`atomic.Value`). |
| `virtualized.go` | Importa o banco que ficou na pasta virtualizada do MSIX. |
| `selftest.go` | Roteiro JS executado na janela real (`//go:build selftest`). |

## Modelo de dados

**Banco** (`%APPDATA%\ArkAscendedSM\panel.db`):
- **`servers`:** uma linha por servidor. Guarda id, nome, pasta, mapa, sessão, portas, senhas, `mods` (IDs separados por vírgula, na ordem de carregamento), cluster, args extras, BattlEye, reinício automático, `hide_console` e `crossplay` (liga `-ServerPlatform=ALL`; ao criar a coluna, a migração move um `-ServerPlatform`/`-crossplay` que estivesse nos args extras para ela). A tabela `config` guarda também o `theme` (`light`, `dark` ou `system`).
- **`clusters`:** id, nome, `cluster_key` (o valor do `-clusterid`, único e fixo depois de criado) e `dir` (pasta do `-ClusterDirOverride`; vazio = sem pasta compartilhada).
  - O servidor aponta para o cluster pela coluna `servers.cluster_id`, que guarda a **chave**, não o id. Assim, bancos antigos com o Cluster ID digitado à mão continuam valendo.
  - Ao abrir o banco, `adoptLegacyClusters` cria um cluster (sem pasta) para cada `cluster_id` que ainda não tem um.
  - `Server.ClusterDir` é preenchido pelo `Store` a partir dessa tabela e não é gravado em `servers`.
- **`config`:** pares chave e valor.
  - Chaves usadas: `language`, `theme`, `curseforgeKey`, `desktopShortcut`, `dbid` (identifica o banco) e `steamcmdPath` (só de bancos antigos; a interface não mostra mais).
  - `pending:<serverID>` guarda um JSON `{settingID: valor}` com as alterações pendentes.

**INIs:**
- São a **fonte da verdade** das configurações do jogo. O painel nunca guarda cópia delas, só as **pendentes**.
- O ID de uma opção é `arquivo|seção|chave`, por exemplo `gus|ServerSettings|XPMultiplier`.
- `SyncIni` regrava no `GameUserSettings.ini`, a cada início, os campos que o formulário do servidor controla: sessão, porta, senhas, RCON e jogadores.

**Migrações:** colunas novas entram em `migrate()` (`ALTER TABLE ... ADD COLUMN` se faltar). O banco precisa continuar abrindo versões antigas.

## Ciclo de vida de um servidor

```text
             Update (SteamCMD)
   stopped ───────────────────► updating ──► stopped
      │ Start
      │  1. applyPending  (grava alterações pendentes)
      │  2. SyncIni
      │  3. exec ArkAscendedServer.exe LaunchArgs
      │  4. keepConsoleHidden (se HideConsole)
      ▼
   running ── Stop ──► stopping ── RCON SaveWorld + DoExit (ou Kill após timeout)
      │                                   │
      └── processo termina ◄──────────────┘
            → applyPending (o ARK já reescreveu o INI)
            → se caiu sozinho e AutoRestart: Start em 10 s
```

- **Adoção:** no `startup` e depois de `CreateServer`, `adoptRunning` lista os `ArkAscendedServer.exe` em execução. Um processo cujo caminho bate com a pasta de um servidor cadastrado vira `running` via `Manager.Adopt`.
- **Janela de console:** o ASA cria a janela própria `FConsoleWindow` e ignora `SW_HIDE` no `CreateProcess`. Por isso `keepConsoleHidden` procura essa janela a cada 1 s nos primeiros 2 minutos e depois a cada 15 s, e a esconde.

## Config Editor por dentro

1. `Schema()` envia as opções já traduzidas: tipo (`float`, `int`, `bool` ou `string`), padrão, faixa do slider, aba, grupo, se entra na taxa rápida (`rate`) e se é inversa (`inverse`).
2. `GetSettings(id)` lê os dois INIs e sobrepõe as pendentes.
3. O frontend guarda as edições em `ce.edits` até o usuário salvar.
4. `SaveSettings(id, values)` normaliza (`normalizeValue`) e depois:
   - com o servidor **parado**, `writeSettings` grava nos INIs (aplica também os clamps, se for o caso) e limpa as pendentes;
   - com o servidor **rodando ou parando**, junta tudo em `pending:<id>`. Isso é aplicado no fim do processo ou no próximo `Start`.
5. `SaveIni` (INI avançado) exige o servidor parado, porque o arquivo inteiro é substituído.

**Para pôr uma opção nova:** acrescente uma linha em `schema.go` e a tradução em `schema_en.go`. O teste `TestTraducoesCompletas` falha se faltar a tradução.

## Internacionalização

- **Go:** `L("texto pt", "text en")` escolhe pelo idioma atual, definido em `setLang` ao abrir e ao salvar a configuração. As mensagens de erro e de log usam `L`.
- **Frontend:** `tr('texto em português', {vars})` busca no dicionário `EN` de `frontend/i18n.js`, que usa o próprio texto em português como chave. O HTML estático usa o atributo `data-i18n`.

## Decisões e restrições

- **Só ASA.** O suporte a ASE foi removido de propósito (`Game` é sempre `ASA`).
- **Sem porta de rede.** A interface não abre servidor HTTP. O RCON só conecta em `127.0.0.1`.
- **Sem cache da API do CurseForge** (termos de uso). Só os IDs vão para o banco.
- **SQLite sem CGO** (`modernc.org/sqlite`). O build fica simples no Windows.
- **Banco trocável:** todo o SQL está em `store.go`. Outro backend só precisa implementar os mesmos métodos.
- **MSIX:** o processo aberto de dentro de apps empacotados tem o `%APPDATA%` virtualizado. `virtualized.go` importa esses dados quando o painel abre normalmente, e o topo da interface mostra um aviso quando `Packaged()` é verdadeiro.
