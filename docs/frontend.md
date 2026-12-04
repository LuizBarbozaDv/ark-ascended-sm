# Frontend

A interface fica toda em `frontend/`. Ela é HTML, CSS e JS puro, sem build: o Wails embute a pasta no executável.

| Arquivo | Conteúdo |
|---|---|
| `index.html` | Esqueleto (`#sidebar`, `#topbar`, `#main`), diálogos (`#cfg-dialog`, `#ask-dialog`) e `#toasts`. Carrega `i18n.js` antes de `app.js`. |
| `app.js` | Toda a lógica da interface, dividida em seções `// ---------- nome ----------`. |
| `i18n.js` | Dicionário `EN` (texto em português → inglês). |
| `style.css` | Tema "caderno". |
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

## Tema "caderno" (`style.css`)

- As variáveis ficam em `:root`:
  - papel: `--paper`, `--sheet`, `--rule`, `--margin`;
  - tinta: `--ink`, `--accent`;
  - marca-texto: `--hl`;
  - estados: `--ok`, `--warn`, `--danger`;
  - outros: `--wobble` (borda irregular) e `--hand` (fonte dos títulos, Segoe UI Variable Display).
- A área principal é uma folha pautada, com linhas azuis e margem vermelha.
- O menu lateral é a capa do caderno, com espiral.
- Os cards são folhas com fita adesiva.
- Os toasts e a barra de salvar são post-its.
- Os botões têm contorno de "caneta" e sombra sólida.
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
