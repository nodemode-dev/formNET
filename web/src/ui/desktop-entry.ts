import { t } from './i18n';
import { toast } from './toast';

/** The Linux AppImage's applications menu entry (src-tauri desktop_entry.rs). Elsewhere the shell answers outcome "none". */
export interface EntryStatus { outcome: string; appimage: boolean; enabled: boolean; path: string }

const inShell = (): boolean => '__TAURI_INTERNALS__' in window;

async function call<T>(cmd: string, args?: Record<string, unknown>): Promise<T | null> {
  if (!inShell()) return null;
  try { const { invoke } = await import('@tauri-apps/api/core'); return await invoke<T>(cmd, args); } catch { return null; }
}

let known: EntryStatus | null = null;
const watchers = new Set<(s: EntryStatus) => void>();
const tell = (s: EntryStatus): void => { known = s; for (const w of watchers) w(s); };

export const entryStatus = (): EntryStatus | null => known;
export function onEntryStatus(fn: (s: EntryStatus) => void): void { watchers.add(fn); if (known) fn(known); }

/** On: writes the entry and its icons again; off: removes them and remembers the choice. */
export async function setEntry(on: boolean): Promise<boolean> {
  const done = await call<string>('desktop_entry_set', { on });
  const now = await call<EntryStatus>('desktop_entry_status');
  if (now) tell(now);
  if (done === null || done === 'failed') { toast(t('FormNET could not change its applications menu entry. Try again in Preferences.'), 'error'); return false; }
  if (!on) toast(t('FormNET was removed from your applications menu. You can add it again in Preferences.'));
  return true;
}

/** Asked once at start: when the AppImage has just added itself, one notice says so and offers Remove. */
export async function announceEntry(): Promise<void> {
  const s = await call<EntryStatus>('desktop_entry_status');
  if (!s) return;
  tell(s);
  if (s.outcome === 'added') toast(t('FormNET was added to your applications menu. You can remove it now or turn this off at any time in Preferences.'), 'info', { actions: [{ label: t('Remove'), run: () => void setEntry(false) }] });
}
