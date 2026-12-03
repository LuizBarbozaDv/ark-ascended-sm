# Guia para continuar o desenvolvimento (IA ou pessoa nova)

Este guia diz **como trabalhar** neste repositório. Leia antes:
- [arquitetura.md](arquitetura.md): o que existe e por quê;
- [frontend.md](frontend.md): a interface.

## O projeto em uma frase
Painel desktop Windows (Go + Wails) para gerenciar servidores dedicados de **ARK: Survival Ascended**. O dono do projeto fala **português do Brasil**: responda e escreva a interface, os comentários e os commits em pt-BR, com a tradução inglesa da interface em `i18n.js`.

## Ambiente

```powershell
$env:Path = "C:\Program Files\Go\bin;$env:USERPROFILE\go\bin;" + $env:Path   # se o Go/Wails não estiverem no PATH
gofmt -l .                       # deve sair vazio
go vet . ; go vet -tags selftest .
go test -count=1 ./...
wails build                      # build\bin\ark-ascended-sm.exe
```

- O `wails build` imprime `Not found: time.Time` e, no PowerShell, um `NativeCommandError`. Os dois são inofensivos.
- Se o `ark-ascended-sm.exe` estiver aberto, o build não consegue substituir o arquivo: peça para o usuário fechar o painel.

## Fluxo de trabalho esperado

1. **Entenda o pedido no contexto do jogo.** Muitas opções do ARK têm comportamento contraintuitivo. Por exemplo, em intervalos "menor = mais rápido", e o ARK reescreve o `GameUserSettings.ini` ao fechar. Na dúvida sobre um valor oficial, pesquise antes e diga o que não pôde confirmar.
2. **Mude o Go e o frontend juntos.** Um binding novo é um método exportado em `*App`, chamado no JS por `call('Nome', ...)`.
3. **Traduza tudo.**
   - No Go, mensagens visíveis usam `L(pt, en)`. Formato com `%`: `fmt.Errorf(L("... %v", "... %v"), x)`. Sem argumentos, use `.Add("%s", L(...))`, senão o `go vet` reclama.
   - No JS, use `tr()` e acrescente a chave em `i18n.js`. Opções do Config Editor vão em `schema_en.go`.
4. **Teste em camadas:**
   - **Testes Go** (`*_test.go`) para a lógica: INI, store, pendentes, CurseForge com `httptest`, LaunchArgs. Testes que tocam o Windows real ficam fora do `go test` padrão.
   - **Selftest da janela real** para o que passa pela interface. Acrescente as verificações em `selftest.go`, guardando o resultado em `out.algo`:
     ```powershell
     wails build -tags selftest -o ark-ascended-sm-selftest.exe
     $env:ARKSM_DATA = "<pasta de teste>"; $env:ARKSM_SELFTEST_OUT = "<pasta de teste>\selftest.txt"
     Start-Process build\bin\ark-ascended-sm-selftest.exe -WindowStyle Minimized -Wait
     Remove-Item build\bin\ark-ascended-sm-selftest.exe   # não deixe o exe de teste no build
     ```
     Use **sempre** `ARKSM_DATA` apontando para uma pasta de teste, para nunca mexer no banco real do usuário. O selftest espera ao menos um servidor cadastrado nessa pasta; um executável falso serve.
   - **Preview visual** no navegador com um `window.go` falso (ver [frontend.md](frontend.md)) para mudanças de CSS e layout. Confira em 1280×760.
5. **Recompile o release** (`wails build`) no fim e diga ao usuário que ele precisa **fechar e abrir o painel de novo pelo Explorer**.

## Regras que não podem ser quebradas

- **Não gravar INIs com o servidor rodando.** Use o mecanismo de pendentes (`pending.go`). O `SaveIni` (arquivo inteiro) continua exigindo o servidor parado.
- **Preservar o INI.** Use sempre `IniFile` (`ini.go`) e `writeTextFile` (atômico e com `.bak`), nunca `os.WriteFile` direto num INI.
- **CurseForge:**
  - nada de cache ou gravação dos dados da API, só IDs;
  - a chave é do usuário e nunca vai para o código, os testes ou o repositório;
  - mantenha a atribuição na interface.
- **Banco:**
  - todo SQL fica em `store.go`;
  - coluna nova entra em `migrate()`;
  - o banco antigo precisa continuar abrindo.
- **Sem porta de rede** na interface. O RCON só conecta em `127.0.0.1`.
- **Só ASA.** Não reintroduzir ASE.
- **Frontend:** nada global chamado `go` ou `runtime`, e todo dado dinâmico passa por `esc()`.
- **Dados do usuário:** o banco real fica em `%APPDATA%\ArkAscendedSM\panel.db` e os servidores reais ficam em `C:\ARKServers\...`. Não pare, não inicie e não altere um servidor real sem o usuário pedir.

## Armadilhas conhecidas

- **Janela de console do ASA:** é uma janela Win32 própria (`FConsoleWindow`), não o console do Windows. `HideWindow` no `CreateProcess` não resolve; o que funciona é o `keepConsoleHidden`.
- **MSIX e AppData virtualizado:** processos abertos de dentro de apps empacotados (como o app do Claude) gravam o `%APPDATA%` numa pasta privada. Para testar como o usuário, abra o `.exe` pelo Explorer. O `virtualized.go` trata a importação.
- **WebView2 minimizado:** o evento `close` do `<dialog>` não dispara. Resolva diálogos no `submit`.
- **SteamCMD** usa `\r` no progresso (ver `splitLines`).
- **`ClampItemStats`:** reduz itens acima do teto de forma **permanente** no save. A interface pede confirmação ao ligar, e isso precisa continuar.

## Pendências e ideias (por prioridade)

1. **Validar o CurseForge com uma chave real:** `gameId` 83374, valores de `sortField`, formato das classes e logos.
2. **Indicar mods desatualizados ou indisponíveis** (`isAvailable`, `dateModified`) e exibir dependências.
3. **Backups do save** (`ShooterGame\Saved\SavedArks`) agendados e antes de atualizar ou ligar o `ClampItemStats`.
4. **Reinícios agendados** com aviso aos jogadores por RCON (`Broadcast`).
5. **Lista de jogadores online** (`ListPlayers`) na página do servidor.
6. **Cluster:** interface para `-clusterid` e a pasta de transferência compartilhada.
7. **Mais opções no Config Editor.** Confira o nome exato da chave e a seção (GUS `[ServerSettings]` ou Game.ini `[/script/shootergame.shootergamemode]`) antes de adicionar.
8. **Atualização automática** do servidor quando sair versão nova (comparar `buildid` via SteamCMD `app_info_print`).

## Commits

- Mensagens em pt-BR, curtas, no imperativo. Exemplo: `Config Editor: permite salvar com o servidor rodando`.
- Nunca commitar `build/bin/`, bancos `.db`, `.bak` ou chaves (o `.gitignore` já cobre).
- Rode `gofmt`, `go vet` e `go test` antes de commitar.
