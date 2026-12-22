import { el, setClass } from './dom';
import { icon } from './icons';
import { onLanguage, t } from './i18n';
import { PREFIX } from './prefs';

const WIDTH_KEY = `${PREFIX}homeNav`;
const HIDDEN_KEY = `${PREFIX}homeNavHidden`;
const MIN = 180;
const MAX = 420;
const DEFAULT = 232;
const FOLD = 120;

const read = (key: string): string | null => { try { return localStorage.getItem(key); } catch { return null; } };
const write = (key: string, value: string): void => { try { localStorage.setItem(key, value); } catch { return; } };

export function bindHomeNav(home: HTMLElement, nav: HTMLElement): void {
  const seam = el(`<div class="cv-home-seam" role="separator" aria-orientation="vertical" tabindex="0" aria-valuemin="${MIN}" aria-valuemax="${MAX}"></div>`);
  const arrow = el<HTMLButtonElement>(`<button class="cv-home-arrow" type="button">${icon('chevronLeft', 14)}</button>`);
  nav.after(seam, arrow);
  let width = DEFAULT;
  let hidden = read(HIDDEN_KEY) === '1';

  const paint = (w: number): void => {
    width = Math.round(Math.max(MIN, Math.min(MAX, w)));
    const css = `${width}px`;
    if (home.style.getPropertyValue('--cv-home-nav-w') === css) return;
    home.style.setProperty('--cv-home-nav-w', css);
    seam.setAttribute('aria-valuenow', String(width));
  };
  const keep = (): void => write(WIDTH_KEY, `${width}px`);
  const label = (): void => {
    const name = t(hidden ? 'Show the side panel' : 'Hide the side panel');
    arrow.title = name;
    arrow.setAttribute('aria-label', name);
    arrow.setAttribute('aria-expanded', String(!hidden));
    seam.setAttribute('aria-label', t('Resize the side panel'));
    seam.title = t('Drag to resize, double-click to reset');
  };
  const hide = (on: boolean): void => {
    hidden = on;
    setClass(home, 'is-nav-hidden', on);
    label();
  };

  paint(parseInt(read(WIDTH_KEY) ?? '', 10) || DEFAULT);
  hide(hidden);
  onLanguage(label);
  arrow.addEventListener('click', () => { hide(!hidden); write(HIDDEN_KEY, hidden ? '1' : '0'); });
  seam.addEventListener('dblclick', () => { paint(DEFAULT); keep(); });
  seam.addEventListener('keydown', (e) => {
    const out = getComputedStyle(home).direction === 'rtl' ? -1 : 1, step = e.shiftKey ? 32 : 8;
    const to = { ArrowLeft: width - step * out, ArrowRight: width + step * out, Home: MIN, End: MAX, Enter: DEFAULT }[e.key];
    if (to === undefined) return;
    e.preventDefault();
    e.stopPropagation();
    paint(to);
    keep();
  });
  seam.addEventListener('pointerdown', (e) => {
    if (e.button !== 0) return;
    e.preventDefault();
    const out = getComputedStyle(home).direction === 'rtl' ? -1 : 1, from = width;
    seam.setPointerCapture(e.pointerId);
    seam.classList.add('is-dragging');
    const move = (ev: PointerEvent): void => {
      const w = from + (ev.clientX - e.clientX) * out;
      if (w >= FOLD) { paint(w); return; }
      paint(from);
      end();
      hide(true);
      write(HIDDEN_KEY, '1');
    };
    const end = (): void => {
      seam.removeEventListener('pointermove', move);
      seam.removeEventListener('pointerup', end);
      seam.removeEventListener('pointercancel', end);
      seam.classList.remove('is-dragging');
      keep();
    };
    seam.addEventListener('pointermove', move);
    seam.addEventListener('pointerup', end);
    seam.addEventListener('pointercancel', end);
  });
}
