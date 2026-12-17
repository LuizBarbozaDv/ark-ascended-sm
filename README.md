# Ark Ascended SM

**Um painel para Windows que transforma a criação e a manutenção de um servidor privado de ARK: Survival Ascended (ASA) em formulários e botões, sem linha de comando nem edição de INI à mão.**

## O problema: criar um servidor de ASA hoje

Para montar um servidor dedicado de ASA no próprio PC, sem pagar hospedagem, o caminho oficial é cheio de passos manuais e de detalhes que só aparecem em fórum ou vídeo:

1. **Baixar o servidor pelo SteamCMD.**
   - Instalar o SteamCMD, uma ferramenta de linha de comando da Valve.
   - Descobrir o App ID do servidor dedicado (`2430930`).
   - Digitar algo como `+force_install_dir ... +login anonymous +app_update 2430930 validate +quit`.
   - Repetir tudo isso a cada atualização do jogo.
2. **Montar a linha de comando de início**, normalmente num `.bat`:
   ```text
   ArkAscendedServer.exe TheIsland_WP?listen?Port=7777?RCONEnabled=True?RCONPort=27020 -WinLiveMaxPlayers=20 -mods=928708,929420 -NoBattlEye
   ```
   Um `?` ou espaço fora do lugar e o servidor não sobe, ou sobe sem a opção, sem avisar.
3. **Ajustar as regras do jogo em dois INIs**, o `GameUserSettings.ini` e o `Game.ini`:
   - cada opção tem um arquivo e uma seção certos (`[ServerSettings]` ou `[/script/shootergame.shootergamemode]`);
   - várias funcionam "ao contrário" (menor = mais rápido);
   - o ARK **reescreve o `GameUserSettings.ini` ao fechar**: quem edita com o servidor ligado perde a alteração.
4. **Instalar mods.**
   - Procurar cada mod no site do CurseForge.
   - Copiar o "Project ID" de cada um e colar na ordem certa no `-mods=`.
5. **Operar no dia a dia.**
   - Desligar sem corromper o save exige RCON (`SaveWorld` e depois `DoExit`) e um cliente RCON à parte.
   - Se o servidor cair, alguém precisa notar e religar.
   - A janela de console fica aberta na barra de tarefas o tempo todo.

## A solução

O **Ark Ascended SM** junta tudo isso num só programa:

| Antes (manual) | Com o painel |
|---|---|
| Comandos do SteamCMD decorados | O painel baixa o SteamCMD sozinho e instala o servidor ao criar; depois, botão **Atualizar**, com o progresso no console |
| `.bat` com a linha de comando montada à mão | **Formulário** (mapa, portas, senhas, jogadores, BattlEye, crossplay, cluster) que gera e valida a linha de comando |
| Procurar chaves em dois INIs | **Config Editor** com cerca de 80 opções em abas, slider, valor padrão e **taxa rápida** (2x, 3x, 5x, 10x num clique) |
| Alteração perdida porque o servidor estava ligado | Alterações feitas com o servidor ligado ficam **pendentes** e são gravadas sozinhas quando ele para |
| Copiar IDs de mods do site | **Mod Manager** com busca no CurseForge, botão Adicionar e setas para mudar a ordem de carregamento |
| Cliente RCON separado para salvar e desligar | **Parar** salva o mundo e encerra pelo RCON; o **reinício automático** religa se o servidor cair |
| Janela de console sempre aberta | A janela é **escondida** e o log aparece no próprio painel |

### Quanto tempo economiza (estimativa)

Os números abaixo são uma **estimativa** para quem monta um servidor de ASA pela primeira vez, a partir de cada passo descrito acima. Não é uma medição. O tempo do download em si (cerca de 10 GB pelo SteamCMD) é igual nos dois casos e ficou de fora.

| Tarefa | Manual | Com o painel |
|---|---:|---:|
| Instalar o SteamCMD e baixar o servidor (descobrir comandos e App ID) | ~15 min | ~3 min |
| Montar e testar a linha de comando de início | ~15 min | ~3 min |
| Ajustar rates e regras nos dois INIs | ~30 min | ~5 min |
| Encontrar mods e montar a lista `-mods=` | ~15 min | ~3 min |
| Deixar RCON, desligamento seguro e reinício prontos | ~10 min | ~0 min (já vem pronto) |
| **Primeira configuração** | **~85 min** | **~14 min** |

**Economia estimada: cerca de 80% na primeira configuração**, e algo parecido no dia a dia: mudar rates (~10 → ~2 min), adicionar um mod (~8 → ~1 min) e atualizar o servidor (~5 min de comandos → 1 clique).

> O painel não abre portas no roteador nem no firewall. Para outras pessoas entrarem pela internet, a porta do jogo (UDP) ainda precisa ser liberada à parte.

## Como é feito

- **Um único executável** (`ark-ascended-sm.exe`), feito em **Go** com **[Wails v2](https://wails.io)**. Não precisa instalar nada além do WebView2, que já vem no Windows 10 e 11.
- **Atalho na área de trabalho:** na primeira vez que abre, o painel cria `Ark Ascended SM` na área de trabalho, apontando para o exe. Ele faz isso uma vez só: se você apagar o atalho, ele não volta. Se mover o exe depois, crie o atalho de novo à mão.
- **Interface numa janela própria**, sem navegador, sem servidor web e sem nenhuma porta aberta no PC.
- **Dados do painel num SQLite local.** As configurações do jogo continuam nos INIs do próprio servidor, que são a fonte da verdade, então o servidor continua funcionando igual sem o painel.
- **Visual minimalista com linhas pretas**, em **modo claro, escuro ou igual ao Windows** (Configurações do painel), em **português (Brasil)** e **inglês**.

---

## Funcionalidades

### Server Manager › Servers
- **Criar, importar, duplicar, editar e excluir servidores.**
  - Importar lê uma instalação que já existe, a partir do `GameUserSettings.ini` dela.
  - Mapa, portas, mods, cluster e argumentos extras vêm do script de início que estiver na pasta (`.bat`/`.cmd`, como o `start_server.bat`). Sem script, o mapa é o do save mais recente em `ShooterGame\Saved\SavedArks`.
  - Mapas oficiais na lista: The Island, Scorched Earth, The Center, Aberration, Extinction, Ragnarok, Valguero, Astraeos, Lost Colony, Dragontopia e Club ARK. Mapas de mod entram em "Outro".
  - Duplicar copia os INIs.
  - Excluir não apaga os arquivos do jogo.
- **Instalar e atualizar** os arquivos do servidor pelo **SteamCMD** (veja [Comunicação com a Steam](#comunicação-com-a-steam)).
- **Aviso de versão nova do ARK.** A cada 30 minutos o painel compara a versão instalada (o `appmanifest` da pasta) com a atual da Steam (`app_info_print`). Servidor desatualizado some da busca do jogo, então o card avisa, e **Iniciar** ou **Reiniciar** atualiza antes de subir.
- **Iniciar, parar e reiniciar.**
  - Parar salva o mundo via RCON (`SaveWorld`) e fecha com `DoExit`. Se o RCON não responder, o painel encerra o processo.
  - O **reinício automático** opcional entra em ação se o servidor cair.
- **Esconder a janela de console** do ARK.
  - O ASA cria a própria janela "Server Console" (classe `FConsoleWindow`), mesmo sem `-log`.
  - O painel encontra essa janela e a esconde enquanto o servidor roda.
- **Adoção de servidores em execução.** Se o painel for fechado e aberto de novo, ele reconhece os `ArkAscendedServer.exe` que continuam rodando e volta a controlá-los.
- **Console por servidor.** Mostra o log do painel e do SteamCMD e envia comandos RCON. Clicar no estado do card (Rodando, Atualizando, Parando) abre o Console direto.
- **Uma cópia por vez.** Só uma instância do painel abre; abrir de novo traz a janela existente para a frente. Ao fechar com servidores rodando, o painel pergunta antes.

### Server Manager › Cluster
- **Encontra os servidores** nas subpastas de `C:\ARKServers` (as que têm o `ArkAscendedServer.exe`) e junta com os já cadastrados. Uma instalação que ainda não está no painel pode ser importada dali mesmo.
- **Cria clusters** com um nome. O painel gera o `-clusterid` a partir do nome (por exemplo, `cluster-do-barboza`) e cria a pasta compartilhada em `C:\ARKServers\clusters\<id>`.
- **Adiciona e tira servidores** do cluster com um clique. Funciona com o servidor rodando e vale no próximo início.
- Servidores do mesmo cluster sobem com o mesmo `-clusterid` e o mesmo `-ClusterDirOverride`. É isso que deixa os jogadores levarem personagem, dinos e itens de um mapa para o outro pelo obelisco ou terminal.
- Renomear o cluster não muda o `-clusterid`, então as transferências feitas continuam valendo. Apagar o cluster não apaga a pasta compartilhada.

### Config Editor
- Cerca de 80 opções do `GameUserSettings.ini` e do `Game.ini`, organizadas numa **lista lateral por arquivo**: XP, Coleta, Doma, Breeding, Jogador, Dinos, Estruturas, Itens e loot, Mundo e Regras.
- Controles próprios para cada tipo de valor: slider com campo numérico, interruptor e texto. Cada opção tem um botão "voltar ao padrão", e um valor vazio apaga a chave do INI.
- **Taxa rápida** (1x, 2x, 3x, 5x, 10x) por aba. Opções de tempo ou intervalo, em que menor é mais rápido, recebem 1/x.
- **Busca** nos dois arquivos.
- **Salvar com o servidor rodando.**
  - Ao fechar, o ARK reescreve o `GameUserSettings.ini`. Por isso as alterações feitas com o servidor rodando ficam **pendentes** no banco.
  - Elas são gravadas nos INIs quando o processo termina e, por garantia, antes do próximo início.
- **Limite de atributos oficial.** Com `ClampItemStats=True`, o painel aplica os `ItemStatClamps` oficiais de armadura e dano no `Game.ini`.
- **INI avançado.** Edita o arquivo cru e guarda um `.bak` da versão anterior a cada gravação.
- Todo o arquivo é preservado: comentários, chaves desconhecidas e chaves repetidas continuam lá.

### Mod Manager
- Lista dos mods do servidor, com a **ordem de carregamento** que vai em `-mods=`. Dá para reordenar, remover e abrir cada mod no CurseForge.
- **Busca no CurseForge** pela API oficial (veja [Comunicação com o CurseForge](#comunicação-com-o-curseforge)): ordenação, filtro por seção e paginação.
- **Adicionar por ID** funciona mesmo sem chave da API.
- O próprio servidor do ARK baixa e atualiza os mods ao iniciar. O painel só monta a lista.

### Configurações do painel
- Idioma (pt-BR ou English).
- Tema (claro, escuro ou igual ao Windows).
- Versão do painel, com o botão **Procurar atualização**.

### Atualização do próprio painel
- Ao abrir, o painel consulta a última Release no GitHub. Se houver versão nova, aparece **Atualizar o painel para a X** no topo.
- Ao confirmar, ele baixa o `ark-ascended-sm.exe` da Release, troca o exe atual (o antigo fica como `.old` até a próxima abertura), abre a versão nova e fecha. Servidores rodando continuam e são adotados pelo painel novo.
- Não atualiza enquanto algum servidor estiver instalando ou parando. Um build local (`wails build` sem versão) mostra a versão do GitHub, mas não se troca sozinho.
- Chave da API do CurseForge, com botão **Testar**.

---

## Comunicação com a Steam

O painel **não usa a Steam Web API** nem precisa de conta Steam. Toda a comunicação com a Steam acontece por meio do **SteamCMD**, a ferramenta oficial da Valve para servidores dedicados. A chamada fica em `Manager.Update` ([process.go](process.go)):

```text
steamcmd.exe +force_install_dir <pasta do servidor> +login anonymous +app_update 2430930 validate +quit
```

| Parte | Significado |
|---|---|
| `+login anonymous` | O servidor dedicado do ASA é gratuito e não exige login. |
| `+app_update 2430930` | App ID do **ARK: Survival Ascended Dedicated Server** (constante `steamAppID` em [server.go](server.go)). |
| `validate` | Confere os arquivos e baixa de novo os que estiverem corrompidos. |
| `+force_install_dir` | Pasta escolhida no cadastro do servidor (padrão `C:\ARKServers\<nome>`). |

- A saída do SteamCMD é lida linha a linha e vai para o console do servidor no painel.
- O SteamCMD usa `\r` para a barra de progresso, por isso existe o `splitLines`.
- Duas falhas são corrigidas sozinhas, com uma nova tentativa cada:
  - o SteamCMD se atualizou e saiu com código 7;
  - a instalação ficou velha demais e a Steam nega a lista de arquivos dela (`state is 0x6 after update job`, `exit status 8`). O painel renomeia o `steamapps\appmanifest_2430930.acf` para `.antigo`, e o SteamCMD confere os arquivos da pasta e baixa só o que mudou.
- Enquanto atualiza, o servidor fica no estado `updating` e não pode ser iniciado.
- O usuário não precisa instalar o SteamCMD. Na primeira instalação, o painel baixa o zip oficial da Valve (`https://steamcdn-a.akamaihd.net/client/installer/steamcmd.zip`, menos de 1 MB) e extrai o `steamcmd.exe` em `%APPDATA%\ArkAscendedSM\steamcmd` ([steamcmd.go](steamcmd.go)). Na primeira execução o SteamCMD se atualiza sozinho.
- Bancos de versões antigas que tinham o caminho do `steamcmd.exe` configurado continuam usando esse caminho enquanto o arquivo existir.

### Rede do servidor do jogo
O executável é `ShooterGame\Binaries\Win64\ArkAscendedServer.exe`. A linha de comando é montada em `Server.LaunchArgs` e fica assim:

```text
<Mapa>?listen?Port=<porta>?RCONEnabled=True?RCONPort=<rcon>[?ClampItemStats=True]
  -WinLiveMaxPlayers=<n> [-mods=<ids>] [-NoBattlEye] [-ServerPlatform=ALL] [-clusterid=<id> [-ClusterDirOverride=<pasta>]] [-log] <args extras>
```

- **Porta do jogo:** UDP. O ASA não usa porta de query separada; é o cliente Epic/Steam que lista o servidor.
- **Cluster:** a pasta do `-ClusterDirOverride` não pode ter espaços, porque o ARK lê o valor direto da linha de comando.
- **RCON:** TCP. O painel fala com ele em `127.0.0.1` usando o protocolo Source RCON ([rcon.go](rcon.go)) e a senha de admin do servidor.

---

## Comunicação com o CurseForge

Os mods do ASA são distribuídos pelo **CurseForge**. O painel usa a **API REST oficial** (`https://api.curseforge.com`), documentada em [docs.curseforge.com](https://docs.curseforge.com/rest-api/). O cliente fica em [curseforge.go](curseforge.go).

### Chave da API
- Toda requisição precisa do cabeçalho `x-api-key`.
- A chave é **gratuita**, mas é **pessoal**: o usuário pede a própria ao CurseForge pelo formulário da API e cola em **Configurações do painel → Chave da API do CurseForge**.
- A chave fica só no banco local (`config.curseforgeKey`). Ela nunca é embutida no executável nem no repositório.
- Sem chave, a busca fica desligada, mas **adicionar mods por ID** continua funcionando.

### Endpoints usados

| Uso | Requisição |
|---|---|
| Buscar mods | `GET /v1/mods/search?gameId=83374&sortField=&sortOrder=&pageSize=30&index=&searchFilter=&classId=` |
| Detalhes dos mods do servidor (nome, logo, autor, data) | `POST /v1/mods` com `{"modIds": [...]}` |
| Seções do jogo (Mods, Maps…) para os filtros | `GET /v1/categories?gameId=83374&classesOnly=true` |
| Testar a chave | `GET /v1/games/83374` |

- **`gameId` 83374** é o ARK: Survival Ascended no CurseForge.
- **Ordenação (`sortField`):**

  | Valor | Ordem | Direção |
  |---|---|---|
  | 2 | Popularidade | `desc` |
  | 6 | Downloads | `desc` |
  | 3 | Atualizados recentemente | `desc` |
  | 11 | Lançamentos | `desc` |
  | 4 | Nome | `asc` |

- **Erros:** 401 e 403 viram "chave recusada", 404 vira "não encontrado". O tempo limite de cada requisição é de 20 s.

### Termos de uso
- Os termos da API **proíbem guardar ou fazer cache** dos dados. Por isso o painel busca nomes, logos e números na hora e não grava nada disso em disco. No banco ficam só os **IDs** dos mods, na ordem escolhida.
- A interface mostra a atribuição "Dados de mods fornecidos pela API do CurseForge".

### Como os mods chegam ao servidor
O painel grava a lista de IDs (`servers.mods`, por exemplo `928708,929420`) e passa `-mods=928708,929420` ao iniciar. O próprio `ArkAscendedServer.exe` baixa e atualiza os mods do CurseForge. O painel não baixa nenhum arquivo de mod.

> **A conferir:** o `gameId` 83374 e os valores de `sortField` vêm da documentação e da comunidade. Ainda não foram testados contra a API real porque o projeto ainda não tem chave. O cliente é testado com um servidor falso em `curseforge_test.go`.

---

## Onde ficam os dados

| O quê | Onde |
|---|---|
| Banco do painel (servidores, clusters, config, alterações pendentes) | `%APPDATA%\ArkAscendedSM\panel.db` (ou a pasta da variável `ARKSM_DATA`) |
| Configurações do jogo (fonte da verdade) | `<servidor>\ShooterGame\Saved\Config\WindowsServer\GameUserSettings.ini` e `Game.ini` |
| Backups de INI | `.bak` ao lado de cada INI |
| SteamCMD baixado pelo painel | `%APPDATA%\ArkAscendedSM\steamcmd\steamcmd.exe` |
| Pasta compartilhada de cada cluster (uploads de personagens, dinos e itens) | `C:\ARKServers\clusters\<id>` (ou a pasta escolhida na aba Cluster) |

> Se o painel for aberto de dentro de um app empacotado (MSIX), o Windows redireciona o `%APPDATA%` para uma pasta privada desse app. Na próxima vez que o painel abrir normalmente, ele importa sozinho os dados dessa pasta ([virtualized.go](virtualized.go)).

---

## Uso

1. Baixe o `ark-ascended-sm.exe` da [última versão](https://github.com/LuizBarbozaDv/ark-ascended-sm/releases/latest) e abra. Não precisa instalar: na primeira abertura o painel cria o atalho na área de trabalho. Como o exe não é assinado, o SmartScreen pode avisar; clique em **Mais informações → Executar assim mesmo**.
2. Em **Servers**, clique em **+ Novo servidor** (ou **Importar existente**), preencha e salve. Um servidor novo começa a ser instalado na hora (cerca de 12 GB); acompanhe no Console.
3. Quando terminar, clique em **Iniciar**.
4. Para o Mod Manager, cole a chave da API do CurseForge em **⚙ Configurações do painel**.

## Desenvolvimento

Requisitos: Windows 10/11 com WebView2, **Go** (veja `go.mod`) e o CLI do Wails:

```powershell
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

```powershell
go test ./...      # testes
wails dev          # janela com recarga automática
wails build        # gera build\bin\ark-ascended-sm.exe
```

### Publicar uma versão
O workflow [`.github/workflows/release.yml`](.github/workflows/release.yml) roda quando uma tag `vX.Y.Z` chega ao GitHub. Ele confere `gofmt`, `go vet` e os testes, compila o exe numa máquina Windows com a versão da tag (no `wails.json` e em `main.appVersion`, que o painel usa para saber se há versão nova) e publica a Release com o `ark-ascended-sm.exe` anexado:

```powershell
git tag v0.3.0
git push origin v0.3.0
```

### Autoteste da janela real
O `selftest.go` só entra no build com a tag `selftest`. Esse build abre a janela de verdade, executa as chamadas reais da interface ao Go, grava o resultado em JSON e fecha sozinho:

```powershell
wails build -tags selftest -o ark-ascended-sm-selftest.exe
$env:ARKSM_DATA = "C:\pasta\de\teste"; $env:ARKSM_SELFTEST_OUT = "C:\pasta\de\teste\resultado.json"
.\build\bin\ark-ascended-sm-selftest.exe
```

### Documentação
- [docs/arquitetura.md](docs/arquitetura.md): camadas, arquivos, fluxos e decisões de projeto.
- [docs/frontend.md](docs/frontend.md): a interface (estado, renderização, i18n e tema).
- [docs/guia-para-ia.md](docs/guia-para-ia.md): como uma IA (ou qualquer pessoa nova) deve continuar o desenvolvimento.

## Aviso
Projeto independente, sem ligação com a Studio Wildcard, a Snail Games, a Valve ou o CurseForge/Overwolf. "ARK: Survival Ascended" é marca dos respectivos donos.
