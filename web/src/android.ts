/** The Android shell's side of the window (android/, MainActivity.kt): the form factor it injects at document start,
 *  the Termux bridge (the shared Termux.kt) and the files other apps hand FormNET. Elsewhere every call here is a no-op. */
export interface FormPlatform { os: string; form: 'desktop' | 'tablet' | 'phone' }

interface Bridge {
  termuxState(token: string): void;
  termuxAllow(token: string): void;
  termuxCheck(token: string): void;
  termuxRun(token: string, program: string): void;
}

type Win = Window & {
  __FORM_PLATFORM__?: FormPlatform;
  FormnetAndroid?: Bridge;
  __formnetAndroidDone?: (token: string, label: string) => void;
  __formnetQ?: Incoming[];
  __formnetDrain?: () => void;
};
const w = window as Win;

export function platform(): FormPlatform | null {
  const p = w.__FORM_PLATFORM__;
  return p && p.os === 'android' ? p : null;
}

export const onAndroid = (): boolean => platform() !== null;

/** Marks the root with the form factor (desktop, tablet or phone) for the stylesheets, now and when it changes. */
export function markForm(): void {
  const paint = (): void => {
    const p = platform();
    const root = document.documentElement;
    if (!p) return;
    if (root.dataset.os !== 'android') root.dataset.os = 'android';
    if (root.dataset.form !== p.form) root.dataset.form = p.form;
  };
  paint();
  window.addEventListener('form-platform', paint);
}

const pending = new Map<string, (label: string) => void>();
let seq = 0;

w.__formnetAndroidDone = (token, label) => {
  const done = pending.get(token);
  pending.delete(token);
  done?.(label);
};

function call(start: (b: Bridge, token: string) => void): Promise<string> {
  const b = w.FormnetAndroid;
  if (!b) return Promise.resolve('');
  const token = `t${++seq}`;
  return new Promise((resolve) => {
    pending.set(token, resolve);
    start(b, token);
  });
}

export async function termuxState(): Promise<{ installed: boolean; permission: boolean }> {
  const said = await call((b, token) => b.termuxState(token));
  try {
    const raw = JSON.parse(said || '{}') as { installed?: boolean; permission?: boolean };
    return { installed: raw.installed === true, permission: raw.permission === true };
  } catch {
    return { installed: false, permission: false };
  }
}

export const termuxAllow = (): Promise<boolean> => call((b, token) => b.termuxAllow(token)).then((said) => said === 'yes');

export async function termuxCheck(): Promise<{ ok: boolean; found: string[] }> {
  const said = await call((b, token) => b.termuxCheck(token));
  try {
    const raw = JSON.parse(said) as { ok?: boolean; found?: string[] };
    return { ok: raw.ok === true, found: Array.isArray(raw.found) ? raw.found : [] };
  } catch {
    return { ok: false, found: [] };
  }
}

export const termuxRun = (program: string): Promise<boolean> => call((b, token) => b.termuxRun(token, program)).then((said) => said === 'ok');

interface Incoming { batch: string; end?: boolean; name?: string; mime?: string; data?: string }

/** Files another app shared with FormNET or opened in it, one batch at a time, as File objects. */
export function acceptIncoming(open: (files: File[]) => void): void {
  const held = new Map<string, File[]>();
  w.__formnetDrain = () => {
    const queue = w.__formnetQ ?? [];
    for (let f = queue.shift(); f; f = queue.shift()) {
      const got = held.get(f.batch) ?? [];
      if (f.end) {
        held.delete(f.batch);
        if (got.length) open(got);
        continue;
      }
      const raw = atob(f.data ?? '');
      const bytes = new Uint8Array(raw.length);
      for (let i = 0; i < raw.length; i++) bytes[i] = raw.charCodeAt(i);
      got.push(new File([bytes], f.name ?? 'Imported file', { type: f.mime || 'application/octet-stream' }));
      held.set(f.batch, got);
    }
  };
  w.__formnetDrain();
}
