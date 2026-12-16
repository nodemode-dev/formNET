import type { MenuDef } from './menu';
import { PREF_PAGES } from './settings-dialog';

/** The menus, one list for the in-window bar and the macOS menu bar (native-menu.ts builds from the same ids). */
export const menus = (): MenuDef[] => [
  { label: 'File', items: ['session-open', 'session-save', 'session-export', 'session-close', '-', 'import-har', 'export-har', 'export-har-secrets', 'copy-all-curl', '-', 'download-ca', '-', 'clear-recording'] },
  { label: 'Edit', items: ['undo', 'redo', '-', 'cut', 'copy', 'paste', 'select-all', '-', 'find', '-', { label: 'Preferences', items: ['settings', '-', ...PREF_PAGES.map(([id]) => `prefs-${id}`)] }] },
  { label: 'View', items: ['view-flows', 'view-hosts', 'view-machine', 'view-setup', '-', 'home', '-', 'live', '-', 'zoom-in', 'zoom-out', 'zoom-reset', '-', 'theme-toggle', '-', 'desktop-title-bar'] },
  { label: 'Tools', items: ['rules-toggle', '-', 'tool-rewrite', 'tool-map-local', 'tool-map-remote', 'tool-block', '-', 'breakpoints-show', 'tool-breakpoint-rules', '-', 'prefs-throttle', 'prefs-devices'] },
  { label: 'Window', items: ['window-minimize', 'window-maximize', '-', 'terminal', 'terminal-new', 'assistant'] },
  { label: 'Help', items: ['help', 'help-trust-root', '-', 'website', 'about'] },
];
