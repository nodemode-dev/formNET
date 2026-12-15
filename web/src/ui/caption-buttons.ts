import { q, setClass, setHidden, setTitle } from './dom';
import { t } from './i18n';
import { icon } from './icons';

/** The window's titlebar (contract C4). theme-boot.js decides it before the first paint, from what the desktop app or the
 *  Android shell put on the window, and marks the root with data-titlebar:
 *  - own: Linux and Windows. The window is built without the system's frame (src-tauri/src/titlebar.rs) and this row is
 *    the titlebar: the menus, the centred title, Minimize, Maximize or Restore and Close at the right end, a drag on its
 *    empty parts, a double click that maximizes, and resize edges on every side.
 *  - desktop: Linux with Preferences, Interface, Use the desktop's titlebar on. The desktop draws the frame and this row
 *    is the menu row under it.
 *  - mac: macOS. The system's traffic lights over this row and the menus only in the global menu bar (native-menu.ts);
 *    no menu bar is drawn in the window.
 *  - menus: Android. No titlebar; this row is the full menu row, scrolling sideways when narrow.
 *  A page in a browser has none of these and keeps its menu row. */
export type TitlebarMode = 'own' | 'desktop' | 'mac' | 'menus' | '';

export const titlebarMode = (): TitlebarMode => {
  const m = document.documentElement.dataset.titlebar;
  return m === 'own' || m === 'desktop' || m === 'mac' || m === 'menus' ? m : '';
};

/** The Linux desktop app offers the desktop's titlebar instead of FormNET's own. */
export const offersDesktopTitleBar = (): boolean => '__TAURI_INTERNALS__' in window && /Linux/.test(navigator.platform) && !/Android/.test(navigator.userAgent);

export const wantsOverlayTitleBar = (): boolean => titlebarMode() === 'mac';

type Win = ReturnType<typeof import('@tauri-apps/api/window').getCurrentWindow>;
type Edge = 'North' | 'South' | 'East' | 'West' | 'NorthEast' | 'NorthWest' | 'SouthEast' | 'SouthWest';
const EDGES: Edge[] = ['North', 'South', 'East', 'West', 'NorthEast', 'NorthWest', 'SouthEast', 'SouthWest'];

export class CaptionButtons {
  private readonly box = document.createElement('div');
  private readonly edges = document.createElement('div');
  private win: Promise<Win> | null = null;
  private on = false;
  private maximized = false;
  private built = false;

  constructor(private readonly header: HTMLElement) {
    this.box.className = 'cv-caption';
    this.box.hidden = true;
    this.box.innerHTML =
      `<button class="cv-caption-btn" type="button" data-cap="min" title="${t('Minimize')}" aria-label="${t('Minimize')}">${icon('capMin', 16)}</button>` +
      `<button class="cv-caption-btn" type="button" data-cap="max" title="${t('Maximize')}" aria-label="${t('Maximize')}">${icon('capMax', 16)}</button>` +
      `<button class="cv-caption-btn is-close" type="button" data-cap="close" title="${t('Close')}" aria-label="${t('Close')}">${icon('close', 16)}</button>`;
    header.append(this.box);
    this.edges.className = 'fn-edges';
    this.edges.hidden = true;
    this.edges.setAttribute('aria-hidden', 'true');
    this.edges.innerHTML = EDGES.map((d) => `<div class="fn-edge" data-dir="${d}"></div>`).join('');
    document.body.append(this.edges);
    if (wantsOverlayTitleBar()) {
      for (const n of [header, ...header.querySelectorAll('.cv-tb-doc, .cv-tb-app, .cv-zoom, .cv-title-tools')]) n.setAttribute('data-tauri-drag-region', '');
    }
    this.box.addEventListener('click', (e) => {
      const b = e.target instanceof Element ? e.target.closest<HTMLElement>('[data-cap]') : null;
      if (b) void this.act(b.dataset.cap ?? '');
    });
    this.edges.addEventListener('pointerdown', (e) => {
      const dir = (e.target as HTMLElement).dataset.dir as Edge | undefined;
      if (this.on && e.button === 0 && dir) { e.preventDefault(); void this.use((w) => w.startResizeDragging(dir as never)); }
    });
    header.addEventListener('pointerdown', (e) => { if (this.on && e.button === 0 && this.empty(e) && e.detail === 1) void this.use((w) => w.startDragging()); });
    header.addEventListener('dblclick', (e) => { if (this.on && this.empty(e)) void this.act('max'); });
    window.addEventListener('resize', () => { if (this.on) void this.look(); });
    this.sync();
  }

  get active(): boolean { return this.on; }

  /** Follows the mode: at start the window was already built to match, so only a later change asks for the frame. */
  sync(): void {
    const want = titlebarMode() === 'own';
    const first = !this.built;
    this.built = true;
    if (want === this.on && !first) return;
    this.on = want;
    setHidden(this.box, !want);
    setHidden(this.edges, !want);
    setClass(document.documentElement, 'has-caption-buttons', want);
    if (want) void this.look();
  }

  private empty(e: Event): boolean {
    const t = e.target;
    return t === this.header || (t instanceof HTMLElement && (t.classList.contains('cv-menubar') || t.classList.contains('cv-zoom') || t.classList.contains('cv-tb-app') || t.classList.contains('cv-tb-doc')));
  }

  private async use<T>(run: (w: Win) => Promise<T>): Promise<T | undefined> {
    try {
      this.win ??= import('@tauri-apps/api/window').then((m) => m.getCurrentWindow());
      return await run(await this.win);
    } catch { return undefined; }
  }

  private async act(what: string): Promise<void> {
    if (what === 'min') await this.use((w) => w.minimize());
    else if (what === 'max') { await this.use((w) => w.toggleMaximize()); await this.look(); }
    else if (what === 'close') await this.use((w) => w.close());
  }

  /** The Maximize button shows Restore while the window is maximized. */
  private async look(): Promise<void> {
    const now = !!(await this.use((w) => w.isMaximized()));
    if (now === this.maximized && this.box.dataset.shown) return;
    this.maximized = now;
    this.box.dataset.shown = '1';
    const b = q<HTMLElement>(this.box, '[data-cap="max"]');
    b.innerHTML = icon(now ? 'capRestore' : 'capMax', 16);
    setTitle(b, t(now ? 'Restore' : 'Maximize'));
    b.setAttribute('aria-label', t(now ? 'Restore' : 'Maximize'));
  }
}

/** Linux: keeps the choice for the next start (read when the window is built) and applies it now. */
export async function setDesktopTitleBar(on: boolean): Promise<boolean> {
  try {
    const core = await import('@tauri-apps/api/core');
    const said = await core.invoke<{ desktop: boolean }>('titlebar_set', { desktop: on });
    document.documentElement.dataset.titlebar = said.desktop ? 'desktop' : 'own';
    return said.desktop;
  } catch {
    return titlebarMode() === 'desktop';
  }
}
