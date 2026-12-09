# Frontend

A interface fica toda em `frontend/`. Ela é HTML, CSS e JS puro, sem build: o Wails embute a pasta no executável.

| Arquivo | Conteúdo |
|---|---|
| `index.html` | Esqueleto (`#sidebar`, `#topbar`, `#main`), diálogos (`#cfg-dialog`, `#ask-dialog`) e `#toasts`. Carrega `i18n.js` antes de `app.js`. |
| `app.js` | Toda a lógica da interface, dividida em seções `// ---------- nome ----------`. |
| `i18n.js` | Dicionário `EN` (texto em português → inglês). |
| `style.css` | Tema minimalista, claro e escuro. |
| `logo.svg` | Logo, também usado como ícone do app (`build/appicon.png` e `build/windows/icon.ico` são gerados a partir dele). |

## Estado e renderização

- **`st` é o estado global da navegação:**
  - lista de servidores;
  - `view`: `servers`, `server`, `form`, `cluster`, `config-editor` ou `mod-manager`;
  - `clusters` (`ListClusters`), usados na aba Cluster, no select do formulário e no card do servidor;
  - servidor e aba abertos;
  - rascunho do formulário.
- **`navigate(view, extra)`** muda o estado e chama `render()`, que monta o `#main` com template strings.
- **`refresh()`** roda a cada 3 s. Ele busca `ListServers` e atualiza só o necessário (cards, cabeçalho, avisos de status) sem refazer a página. Por isso, campos que estão sendo editados não se perdem.
- **Console:** o log é buscado a cada 1,5 s com `Log(id, since)`, que é incremental pelo `seq`.

O Config Editor (`ce`) e o Mod Manager (`mm`) têm estado próprio:

- **`ce`:**
  - `schema`, `tabs` e `byId`;
  - `serverId`;
  - `file` e `tab` (seleção na lista lateral);
  - `saved` (vindo do Go), `edits` (ainda não salvas) e `pending` (guardadas, esperando o servidor parar);
  - `ini` (estado do INI avançado).
- **`mm`:** servidor, lista instalada, busca, ordenação, classe e página de resultados.
- **`cl`:** `found`, o resultado de `ScanServerFolder`. Na aba Cluster, o `refresh()` só atualiza os selos de estado (`clRenderStates`), para não fechar um select aberto.

Ações de botões usam `data-action="..."`, tratado num único `click` delegado na seção "ações". O Config Editor, o Mod Manager e a aba Cluster também usam `data-cetab`, `data-mm` e `data-cl`.

## Convenções

- **Nunca** defina nada global chamado `go` ou `runtime`, porque isso apaga os objetos que o Wails injeta.
- Todo texto vindo de dados passa por `esc()` antes de entrar no HTML.
- **Textos visíveis:**
  - Use `tr('Texto em português', { var })` e acrescente a tradução em `i18n.js`.
  - No HTML estático, marque o elemento com `data-i18n`.
- Chamadas ao Go sempre por `call('Metodo', ...)`.
- Para ações que podem falhar, use `run(async () => ...)`, que mostra o erro num toast.
- Para confirmar, use `await ask({ title, message, ok, danger })`. Ele resolve no `submit` do formulário, porque o evento `close` do `<dialog>` não dispara quando o WebView2 está minimizado.
- Ícones são SVG de traço no objeto de ícones no topo do `app.js`. Para usar, chame `icon('nome')`.

## Tema (`style.css`)

- As variáveis ficam em `:root`:
  - superfícies: `--bg` (fundo), `--surface` (cards, menu, campos), `--surface-2`, `--hover`;
  - bordas: `--line`, `--line-2`;
  - texto: `--ink` (títulos), `--text`, `--muted`, `--dim` (ícones);
  - destaque: `--accent` e `--accent-bg` (um único azul);
  - estados: `--ok`, `--warn`, `--danger`, cada um com `-bg` e, para os selos, `-dot`;
  - forma: `--radius`, `--radius-lg`, `--shadow`, `--shadow-lg`; `--head` é a fonte dos títulos (Segoe UI Variable Display).
- Menu lateral e topo brancos com borda fina; área principal em cinza bem claro.
- Cards brancos com borda de 1 px e sombra leve. O estado aparece como selo com ponto colorido (`.badge`).
- O console é escuro (`#log`), para o log ficar legível; toasts e a barra de salvar também são escuros.
- Contraste: texto secundário em `--muted` (#5d6675) passa 4,5:1 no branco e no `--bg`.
- Cores derivadas (bordas de aviso, foco, seleção, fundo de toast em `--solid`, as linhas pretas em `--rule` e `--rule-shadow`) também são variáveis. Não use cor fixa nova no CSS: crie a variável e dê o valor dos dois temas.
- **Modo escuro:** `:root[data-theme="dark"]` troca todas as variáveis. `applyTheme()` no `app.js` põe ou tira o `data-theme` e guarda o tema no `localStorage`; um script no `<head>` do `index.html` lê esse valor antes de desenhar, para não piscar branco. `system` segue o `prefers-color-scheme` e acompanha a troca do Windows ao vivo. O valor oficial fica na tabela `config` (`GetConfig`/`SetConfig`).
- Fontes: só fontes do Windows (Segoe UI Variable, Segoe UI, Consolas), porque o app precisa funcionar offline.

## Como conferir mudanças visuais sem o app

1. Sirva a pasta: `python -m http.server 8123 --bind 127.0.0.1 -d frontend`.
2. Abra `http://127.0.0.1:8123/index.html` num navegador.
3. Injete um `window.go` falso com dados de exemplo antes de 5 s, que é o tempo que `init()` espera.

Exemplo mínimo de mock:

```js
window.go = { main: { App: new Proxy({
  ListServers: async () => [/* ServerView */],
  GetConfig: async () => ({ language: 'pt-BR' }),
}, { get: (t, k) => t[k] || (async () => null) }) } };
```

Para o Config Editor, o mock precisa devolver `Schema` e `ConfigTabs`. Dá para gerar os dois a partir do `selftest`, ou rodando o app com `ARKSM_DATA` numa pasta de teste.
