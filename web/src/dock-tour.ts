const KEY = 'formnet.dockTour';

const done = (): boolean => { try { return localStorage.getItem(KEY) === '1'; } catch { return true; } };

export function markDockTour(): void {
  try { localStorage.setItem(KEY, '1'); } catch { return; }
}

export function firstDockTour(): boolean {
  if (done()) return false;
  markDockTour();
  return done();
}
