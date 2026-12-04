//go:build selftest

// Autoteste de integração: compila com `wails build -tags selftest`.
// Ao abrir, a janela roda as chamadas reais dos bindings (as mesmas do app.js),
// grava o resultado em ARKSM_SELFTEST_OUT e fecha. Não entra no build normal.

package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func init() {
	instanceID = "ark-ascended-sm-selftest"
	domReadyHook = func(a *App, ctx context.Context) {
		out := os.Getenv("ARKSM_SELFTEST_OUT")
		_ = os.WriteFile(out, []byte("domready\n"), 0o644)
		runtime.EventsOn(ctx, "selftest", func(data ...interface{}) {
			f, _ := os.OpenFile(out, os.O_APPEND|os.O_WRONLY, 0o644)
			for _, d := range data {
				_, _ = f.WriteString(fmt.Sprint(d) + "\n")
			}
			f.Close()
		})
		go func() {
			time.Sleep(1500 * time.Millisecond)
			runtime.WindowExecJS(ctx, `window.runtime && window.runtime.EventsEmit('selftest', 'probe: go=' + typeof window.go + ' app=' + typeof (window.go && window.go.main && window.go.main.App) + ' keys=' + Object.keys((window.go && window.go.main && window.go.main.App) || {}).join(','));`)
			time.Sleep(500 * time.Millisecond)
			runtime.WindowExecJS(ctx, selfTestJS)
		}()
		go func() { // trava de segurança
			time.Sleep(60 * time.Second)
			runtime.Quit(ctx)
		}()
	}
}

// SelfTestDone recebe o JSON do resultado e fecha o app.
func (a *App) SelfTestDone(result string) {
	f, _ := os.OpenFile(os.Getenv("ARKSM_SELFTEST_OUT"), os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString(result + "\n")
	f.Close()
	runtime.Quit(a.ctx)
}

const selfTestJS = `(async () => {
  const A = window.go.main.App;
  const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
  const out = {};
  const txt = (sel) => (document.querySelector(sel)?.innerText || '').replace(/\s+/g, ' ').trim();
  const click = async (sel) => { document.querySelector(sel).click(); await sleep(300); };
  try {
    // servidor que já estava rodando quando o painel abriu: deve ser reconhecido e parável
    const pre = (await A.ListServers())[0];
    if (pre.status.state === 'running') {
      out.adoptedPid = pre.status.pid;
      await A.Stop(pre.id);
      await sleep(7500);
      out.adoptedAfterStop = (await A.ListServers())[0].status.state;
      out.adoptedLog = (await A.Log(pre.id, 0)).map((l) => l.text);
      await window.refresh?.();
    }
    // interface: barra lateral, cards e navegação
    out.sidebar = txt('#sidebar');
    out.topbar = txt('#topbar');
    out.packaged = await A.Packaged();
    out.cards = document.querySelectorAll('.srv-card').length;
    out.firstCard = txt('.srv-card');
    await click('[data-nav="config-editor"]');
    await sleep(600);
    out.configEditorPage = txt('#main .page-head') + ' | ativo: ' + txt('.nav-child.active');
    out.ceTabs = txt('#ce-tabs');
    out.ceRowsXP = document.querySelectorAll('.ce-row').length;
    await click('[data-cetab="game:breeding"]');
    out.ceRowsBreedingGame = document.querySelectorAll('.ce-row').length + ' | ' + txt('.ce-crumb');
    await click('[data-rate="3"]');
    out.ceAfterRate3 = txt('#ce-savebar');
    await click('[data-action="ce-discard"]');
    out.ceAskOpen = document.querySelector('#ask-dialog').open + ' ' + txt('#ask-title');
    await click('#ask-ok');
    await sleep(500);
    out.ceAskAfter = document.querySelector('#ask-dialog').open + ' rv=' + document.querySelector('#ask-dialog').returnValue;
    out.ceAfterDiscard = document.querySelector('#ce-savebar').hidden;
    await sleep(2500);
    out.ceAfterDiscard2s = document.querySelector('#ce-savebar').hidden;
    out.ceToasts = [...document.querySelectorAll('.toast')].map((t) => t.innerText);
    await click('[data-nav="mod-manager"]');
    await sleep(600);
    out.modManagerPage = txt('#main .page-head');
    out.mmNoKey = !!document.querySelector('.mm-nokey');
    const mods0 = (await A.ListServers())[0].mods;
    const mf = document.querySelector('#mm-add-id');
    mf.elements['id'].value = 'https://www.curseforge.com/x 123456';
    mf.requestSubmit();
    await sleep(600);
    out.mmAfterAdd = (await A.ListServers())[0].mods + ' | linhas: ' + document.querySelectorAll('.mm-row').length;
    document.querySelector('[data-mm="up"]:not([disabled])').click();
    await sleep(600);
    out.mmAfterUp = (await A.ListServers())[0].mods;
    await A.SetServerMods((await A.ListServers())[0].id, mods0.split(',').map(Number));
    out.mmRestored = (await A.ListServers())[0].mods === mods0;
    try { await A.CFSearch('dino', 2, 0, 0); } catch (e) { out.cfNoKey = String(e); }
    // aba Cluster: varredura da pasta, criar cluster, adicionar servidor pela tela e apagar
    await click('[data-nav="cluster"]');
    await sleep(800);
    out.clusterPage = txt('#main .page-head') + ' | ativo: ' + txt('.nav-child.active');
    out.clusterFound = [...document.querySelectorAll('.cl-row')].map((r) => r.innerText.replace(/\s+/g, ' ').trim());
    const cv = await A.CreateCluster('Teste Selftest', (await A.ListServers())[0].installDir + '-cluster');
    await click('[data-cl="rescan"]');
    await sleep(600);
    const sel = document.querySelector('[data-cl-add="' + cv.id + '"]');
    sel.value = (await A.ListServers())[0].id;
    sel.dispatchEvent(new Event('change', { bubbles: true }));
    await sleep(800);
    out.clusterCard = txt('.cl-card');
    out.clusterCmd = ((await A.ListServers())[0].command.match(/-clusterid=\S+|-ClusterDirOverride=\S+/g) || []).join(' ');
    await click('[data-nav="servers"]');
    out.cardCluster = txt('.card-cluster');
    await A.DeleteCluster(cv.id);
    out.clusterAfterDelete = (await A.ListClusters()).length + ' | ' + ((await A.ListServers())[0].clusterId || '-');
    await click('[data-toggle="servermgr"]');
    out.collapsed = !document.querySelector('.nav-group').classList.contains('open');
    await click('[data-toggle="servermgr"]');
    await click('[data-nav="servers"]');
    await click('.srv-card [data-action="manage"]');
    out.detailPage = txt('#detail-head h2') + ' | abas: ' + txt('.tabs');
    await click('[data-tab="console"]');
    out.consoleShown = !!document.querySelector('#log');
    await click('.back');
    await click('[data-action="new"]');
    const f = document.querySelector('#srv-form');
    out.newForm = txt('#main .title') + ' | porta sugerida: ' + f.port.value;
    await sleep(300);
    out.dirEmptyName = f.installDir.value;
    f.elements['name'].value = 'Barboza - The Center';
    f.elements['name'].dispatchEvent(new Event('input'));
    await sleep(400);
    out.dirFromName = f.installDir.value;
    f.installDir.value = 'D:\\Outro';
    f.installDir.dispatchEvent(new Event('input'));
    f.elements['name'].value = 'Outro nome';
    f.elements['name'].dispatchEvent(new Event('input'));
    await sleep(400);
    out.dirAfterManualEdit = f.installDir.value;
    await click('[data-nav="servers"]');

    const list = await A.ListServers();
    try { await A.InspectInstall(list[0].installDir); } catch (e) { out.importAlreadyRegistered = String(e); }
    try { await A.InspectInstall('C:\\Windows'); } catch (e) { out.importNotAsa = String(e).slice(0, 80); }
    out.servers = list.map((s) => s.name + ' [' + s.status.state + ']');
    const src = list[0];
    out.xp = (await A.GetSettings(src.id))['gus|ServerSettings|XPMultiplier'];
    const c = await A.CreateServer({ ...src, name: 'Copia Wails', installDir: src.installDir + '-wails', port: 7785, queryPort: 27019, rconPort: 27025 }, src.id);
    await A.SaveSettings(c.id, { 'gus|ServerSettings|TamingSpeedMultiplier': '7' });
    out.copyIni = (await A.GetIni(c.id, 'gus')).content.match(/(XPMultiplier|TamingSpeedMultiplier)=.*/g);
    try { await A.CreateServer({ ...src, name: 'X', installDir: 'C:\\x' }, ''); } catch (e) { out.conflictErr = String(e); }
    await A.DeleteServer(c.id);
    out.afterDelete = (await A.ListServers()).length;
    await A.Start(src.id);
    await sleep(1500);
    out.afterStart = (await A.ListServers())[0].status.state;
    await A.SaveSettings(src.id, { 'gus|ServerSettings|XPMultiplier': '4' });
    out.pendingWhileRunning = (await A.PendingSettings(src.id)).join(',') + ' | ini: ' + ((await A.GetIni(src.id, 'gus')).content.match(/XPMultiplier=.*/) || ['-'])[0].trim() + ' | card: ' + (await A.ListServers())[0].pending;
    try { await A.Rcon(src.id, 'ListPlayers'); } catch (e) { out.rconErr = String(e); }
    await A.Stop(src.id);
    await sleep(7500);
    out.afterStop = (await A.ListServers())[0].status.state;
    out.log = (await A.Log(src.id, 0)).slice(-4).map((l) => l.text);
    out.pendingAfterStop = (await A.PendingSettings(src.id)).length + ' | ini: ' + ((await A.GetIni(src.id, 'gus')).content.match(/XPMultiplier=.*/) || ['-'])[0].trim();
    await A.SaveSettings(src.id, { 'gus|ServerSettings|XPMultiplier': out.xp || '' });

    // limite de atributos (ClampItemStats + ItemStatClamps oficiais)
    await A.SaveSettings(src.id, { 'gus|ServerSettings|ClampItemStats': 'True' });
    out.clampGame = (await A.GetIni(src.id, 'game')).content.match(/ItemStatClamps\[\d\]=\d+/g);
    out.clampCmd = /ClampItemStats=True/.test((await A.ListServers())[0].command);
    await A.SaveSettings(src.id, { 'gus|ServerSettings|ClampItemStats': '' });
    out.clampOffGame = (await A.GetIni(src.id, 'game')).content.match(/ItemStatClamps/g);
    out.clampOffCmd = /ClampItemStats/.test((await A.ListServers())[0].command);

    // idioma
    const cfg0 = await A.GetConfig();
    await A.SetConfig({ ...cfg0, language: 'en' });
    await applyLanguage('en');
    await click('[data-nav="config-editor"]');
    await sleep(600);
    out.enSidebar = txt('#sidebar');
    out.enCE = txt('#main .subtitle') + ' | ' + txt('#ce-tabs');
    out.enRow = txt('.ce-row');
    try { await A.Stop(src.id); } catch (e) { out.enErr = String(e); }
    await A.SetConfig({ ...cfg0, language: 'pt-BR' });
    await applyLanguage('pt-BR');
    out.ptBack = txt('#main .subtitle') + ' | ' + txt('.ce-row');
    try { await A.Stop(src.id); } catch (e) { out.ptErr = String(e); }
    out.ok = true;
  } catch (e) {
    out.error = String(e);
  }
  A.SelfTestDone(JSON.stringify(out, null, 2));
})();`
