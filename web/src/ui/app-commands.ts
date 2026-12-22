import { api } from '../api.ts';
import type { Store, View } from '../state.ts';
import { Commands } from './commands';
import { confirmAction } from './dialogs';
import { offersDesktopTitleBar, setDesktopTitleBar, titlebarMode } from './caption-buttons';
import { openOwnTab } from './dock-tabs';
import { exportParams } from './options-bar';
import { dataApi } from '../api-data.ts';
import { dataOf } from '../types-data.ts';
import { copyAllAsCurl } from './curl-dialog';
import { closeSession, importHar, openSession, saveSession } from './session-dialog';
import { lightOrDark, loadPrefs } from './prefs';
import { UI_SCALE_MAX, UI_SCALE_MIN, readScale, setScale, syncScale, zoomIn, zoomOut, zoomReset } from './ui-scale';
import { PREF_PAGES, type SettingsDialog } from './settings-dialog';
import { showBreakpoints } from './breakpoint-dialog';
import { trafficApi } from '../api-traffic.ts';
import { trafficOf } from '../types-traffic.ts';
import { markDockTour } from '../dock-tour';
import { setTheme } from './themes';
import { t } from './i18n';
import { toast } from './toast';

export interface CommandDeps {
  store: Store;
  settings: SettingsDialog;
  home: { show(): void; dismiss(): void };
  focusFilter: () => void;
  captionButtons: { sync(): void };
  dock: { isOpen(): boolean; toggle(on?: boolean, seed?: 'none'): void; newTerminal(): Promise<void>; guide(): Promise<void>; install(kind: string): Promise<boolean> };
  /** Android: no terminal runs there, so New Terminal and the installs are left out. */
  android: boolean;
}

const INSTALLS = [['claude', 'Claude Code'], ['codex', 'Codex'], ['opencode', 'OpenCode'], ['grok', 'Grok Build'], ['cursor', 'Cursor'], ['antigravity', 'Antigravity'], ['ollama', 'Ollama']] as const;

function download(href: string, name: string): void {
  const a = document.createElement('a');
  a.href = href;
  a.download = name;
  document.body.appendChild(a);
  a.click();
  a.remove();
}

/** A text edit through the browser's own command; the macOS menu routes these to the shell's text_edit instead. */
const edit = (name: string) => (): void => { document.execCommand(name); };

const OLD_SCALE_KEY = 'formnet.uiZoom';
/** The older Interface Scale (formnet.uiZoom, Auto or 80 to 200%) carries over once into the family's interface size; Auto
 *  becomes the size it picked for this display. Then the shell's saved size and the page's copy agree. */
export async function startScale(): Promise<void> {
  let old: string | null = null;
  try { old = localStorage.getItem(OLD_SCALE_KEY); localStorage.removeItem(OLD_SCALE_KEY); } catch { old = null; }
  const auto = (): number => ((window.devicePixelRatio || 1) > 1.01 ? 1 : (screen.width || 0) >= 3800 ? 2 : (screen.width || 0) >= 3000 ? 1.5 : 1);
  const carried = old === null ? Number.NaN : old === 'auto' ? auto() : Number(old);
  try { await (Number.isFinite(carried) && carried !== 1 ? setScale(carried) : syncScale()); } catch { /* the size stays as the shell applied it */ }
}

/** Every command the menus, the keys, the title bar and Home run, by id. */
export function registerCommands(d: CommandDeps): Commands {
  const c = new Commands();
  const { store: st } = d;
  const view = (id: View) => (): void => { st.update({ view: id }); d.home.dismiss(); };
  const setup = (card: string) => (): void => { st.update({ view: 'setup' }); d.home.dismiss(); requestAnimationFrame(() => document.getElementById(card)?.scrollIntoView({ block: 'start' })); };
  const clear = (): void => { api.clearFlows().catch((err: Error) => st.update({ notice: err.message })); };
  c.add(
    { id: 'export-har', label: 'Export HAR...', keys: ['Mod+S'], run: () => download(dataApi.harURL(exportParams(st.get())), 'formnet.har') },
    { id: 'export-har-secrets', label: 'Export HAR with secrets...', run: () => {
      void confirmAction('Export HAR with secrets?', t('This file will hold the passwords, tokens and cookies the recorded requests carried (the Authorization, Proxy-Authorization, Cookie and Set-Cookie headers). Anyone who gets the file can sign in as you with them. Keep it private and delete it when you are done. Export HAR leaves them out.'), t('Export with secrets'), true, t('Cancel'))
        .then((ok) => { if (ok) download(dataApi.harURL(exportParams(st.get()), true), 'formnet-with-secrets.har'); });
    } },
    { id: 'session-open', label: 'Open Session...', keys: ['Mod+O'], run: () => openSession(st) },
    { id: 'session-save', label: 'Save Session...', keys: ['Shift+Mod+S'], run: () => saveSession() },
    { id: 'session-export', label: 'Export Session...', run: () => {
      void confirmAction(t('Export Session'), t('A session file holds every flow as it was captured, with its bodies and WebSocket messages, and the passwords, tokens and cookies the requests carried. Keep it private and share it only with someone you would give those to.'), t('Export Session'), false, t('Cancel'))
        .then((ok) => { if (ok) download(dataApi.sessionExportURL(exportParams(st.get())), 'formnet-session.formnet'); });
    } },
    { id: 'session-close', label: 'Close Session', enabled: () => !!dataOf(st.get().status).session?.open, run: () => closeSession(st) },
    { id: 'import-har', label: 'Import HAR...', run: () => importHar(st) },
    { id: 'copy-all-curl', label: 'Copy All as cURL...', run: () => copyAllAsCurl(st) },
    { id: 'download-ca', label: 'Download Root Certificate...', run: () => download(api.caURL(), 'formnet-ca.pem') },
    { id: 'clear-recording', label: 'Clear Recording', keys: ['Mod+K'], enabled: () => st.get().flows.size > 0, run: () => {
      if (!loadPrefs().confirmClear) { clear(); return; }
      void confirmAction('Clear the recording?', t('Every flow kept so far is dropped. Export a HAR first if you want to keep them.'), t('Clear'), true, t('Cancel')).then((ok) => { if (ok) clear(); });
    } },
    { id: 'undo', label: 'Undo', keys: ['Mod+Z'], run: edit('undo') },
    { id: 'redo', label: 'Redo', keys: ['Shift+Mod+Z'], run: edit('redo') },
    { id: 'cut', label: 'Cut', keys: ['Mod+X'], run: edit('cut') },
    { id: 'copy', label: 'Copy', keys: ['Mod+C'], run: edit('copy') },
    { id: 'paste', label: 'Paste', keys: ['Mod+V'], run: edit('paste') },
    { id: 'select-all', label: 'Select All', keys: ['Mod+A'], run: edit('selectAll') },
    { id: 'find', label: 'Filter...', keys: ['Mod+F'], run: () => { st.update({ view: 'flows' }); d.home.dismiss(); d.focusFilter(); } },
    { id: 'settings', label: 'Preferences...', keys: ['Mod+,'], run: () => d.settings.show() },
    ...PREF_PAGES.map(([id, label, section]) => ({ id: `prefs-${id}`, label, run: () => (id === 'rules' ? d.settings.showRules(null) : d.settings.show(section)) })),
    { id: 'rules-toggle', label: 'Enable Rules', keys: ['Alt+Mod+K'], enabled: () => !!trafficOf(st.get().status).rules, checked: () => !!trafficOf(st.get().status).rules?.enabled, run: () => {
      const on = !trafficOf(st.get().status).rules?.enabled;
      trafficApi.setRulesEnabled(on)
        .then(() => api.status()).then((status) => st.update({ status }))
        .catch((err: Error) => st.update({ notice: err.message }));
    } },
    { id: 'tool-rewrite', label: 'Rewrite...', run: () => d.settings.showRules('rewrite') },
    { id: 'tool-map-local', label: 'Map Local...', run: () => d.settings.showRules('map_local') },
    { id: 'tool-map-remote', label: 'Map Remote...', run: () => d.settings.showRules('map_remote') },
    { id: 'tool-block', label: 'Block List...', run: () => d.settings.showRules('block') },
    { id: 'breakpoints-show', label: 'Breakpoints...', keys: ['Alt+Mod+B'], run: () => showBreakpoints() },
    { id: 'tool-breakpoint-rules', label: 'Breakpoint Rules...', run: () => d.settings.showRules('breakpoint') },
    { id: 'view-flows', label: 'Flows', keys: ['Mod+1'], run: view('flows') },
    { id: 'view-hosts', label: 'Hosts', keys: ['Mod+2'], run: view('hosts') },
    { id: 'view-machine', label: 'Machine', keys: ['Mod+3'], run: view('machine') },
    { id: 'view-setup', label: 'Setup', keys: ['Mod+4'], run: view('setup') },
    { id: 'home', label: 'Home', run: () => d.home.show() },
    { id: 'live', label: 'Live', checked: () => st.get().live, run: () => st.update((s) => ({ live: !s.live })) },
    { id: 'terminal', label: 'Terminal', keys: ['Mod+J'], checked: () => d.dock.isOpen(), run: () => d.dock.toggle() },
    { id: 'dock-tour', label: 'Show agent dock tour again', run: () => { markDockTour(); if (!d.dock.isOpen()) d.dock.toggle(true, 'none'); void d.dock.guide(); } },
    { id: 'terminal-new', label: 'New Terminal', enabled: () => !d.android, run: () => void d.dock.newTerminal() },
    { id: 'window-minimize', label: 'Minimize', keys: ['Mod+M'], enabled: () => '__TAURI_INTERNALS__' in window, run: () => void import('@tauri-apps/api/window').then((m) => m.getCurrentWindow().minimize()).catch(() => undefined) },
    { id: 'window-maximize', label: 'Maximize', enabled: () => '__TAURI_INTERNALS__' in window, run: () => void import('@tauri-apps/api/window').then((m) => m.getCurrentWindow().toggleMaximize()).catch(() => undefined) },
    { id: 'assistant', label: 'Assistant', run: () => { if (!d.dock.isOpen()) d.dock.toggle(true, 'none'); openOwnTab('providers'); } },
    ...INSTALLS.map(([kind, name]) => ({ id: `install-${kind}`, label: () => t('Install {program}').replace('{program}', name), enabled: () => !d.android, run: () => {
      if (!d.dock.isOpen()) d.dock.toggle(true, 'none');
      void d.dock.install(kind);
    } })),
    { id: 'zoom-in', label: 'Zoom In', keys: ['Mod+='], enabled: () => readScale() < UI_SCALE_MAX, run: () => void zoomIn() },
    { id: 'zoom-out', label: 'Zoom Out', keys: ['Mod+-'], enabled: () => readScale() > UI_SCALE_MIN, run: () => void zoomOut() },
    { id: 'zoom-reset', label: 'Actual Size', keys: ['Mod+0'], enabled: () => readScale() !== 1, run: () => void zoomReset() },
    { id: 'theme-toggle', label: 'Light or Dark', keys: ['Shift+Mod+L'], run: () => setTheme(lightOrDark()) },
    { id: 'desktop-title-bar', label: 'Use the desktop\'s titlebar', enabled: offersDesktopTitleBar, checked: () => titlebarMode() === 'desktop', run: () => {
      void setDesktopTitleBar(titlebarMode() !== 'desktop').then(() => d.captionButtons.sync());
    } },
    { id: 'help', label: 'Proxy Setup...', keys: ['F1'], run: setup('proxy-card') },
    { id: 'help-trust-root', label: 'Trust the Root Certificate...', run: () => d.settings.show('Capture') },
    { id: 'website', label: 'FormNET Website', run: () => { window.open('https://formai.tools/apps/formnet/', '_blank', 'noopener'); } },
    { id: 'about', label: 'About FormNET', run: () => { const s = st.get().status; toast(t('FormNET {version} by NodeAgentc, Inc.: what a website, an app or the whole machine actually does on the network.').replace('{version}', s?.version ?? '').replace('  ', ' ')); } },
  );
  return c;
}
