// The page's session is the run's bearer token. The desktop app writes it to
// sessionStorage under formnet.token before the page's script runs; a page
// opened in a browser gets it in the opening address (/?token=<hex>), which is
// read once, kept here and in sessionStorage so a reload survives, and removed
// from the address bar. There is no cookie: a cookie for 127.0.0.1 would
// travel to every other local server the person visits.

const KEY = "formnet.token";
let current = "";

// The window key: the proof that this page is the FormNET window, which only
// the window may use to answer an agent's question, change a setting or open
// a terminal. The session token alone is not enough, since any program of
// the person's can read it from FormNET's data folder. The desktop app writes
// the key to sessionStorage under formnet.window before the page's script
// runs; a page in a browser claims it once per run (POST /api/window/key)
// with the claim code `formnet serve` puts in the fragment of the address it
// prints (#claim=...), read once and removed from the address bar. It is never
// put in the address bar or in a download link.
const WINDOW_KEY = "formnet.window";
const WINDOW_HEADER = "X-Formnet-Window";
let windowKey = "";
let claimCode = "";

function readStored(): string {
  try {
    return sessionStorage.getItem(KEY) ?? "";
  } catch {
    return "";
  }
}

function store(value: string): void {
  try {
    sessionStorage.setItem(KEY, value);
  } catch {
    // storage unavailable; the token lives in this module for this page
  }
}

// boot reads the token from the address or from sessionStorage and returns
// whether the page has one.
export function boot(): boolean {
  const params = new URLSearchParams(location.search);
  const fromURL = params.get("token") ?? "";
  claimCode = new URLSearchParams(location.hash.slice(1)).get("claim") ?? "";
  if (claimCode) history.replaceState(null, "", location.pathname + location.search);
  if (fromURL) {
    current = fromURL;
    store(fromURL);
    history.replaceState(null, "", "/");
  } else {
    current = readStored();
  }
  try {
    windowKey = sessionStorage.getItem(WINDOW_KEY) ?? "";
  } catch {
    windowKey = "";
  }
  return current !== "";
}

/** claimWindow asks for the window key when this page has none and was opened with the claim code. It resolves true
 *  when the page holds it; false otherwise (this page can read but not answer agents or change settings). */
export async function claimWindow(): Promise<boolean> {
  if (windowKey) return true;
  if (!claimCode) return false;
  const code = claimCode;
  claimCode = "";
  try {
    const res = await fetch(`${location.origin}/api/window/key`, {
      method: "POST",
      credentials: "omit",
      headers: { Authorization: `Bearer ${current}`, "Content-Type": "application/json" },
      body: JSON.stringify({ claim: code }),
    });
    if (!res.ok) return false;
    const body = (await res.json()) as { key?: unknown };
    if (typeof body.key !== "string" || !body.key) return false;
    windowKey = body.key;
    try {
      sessionStorage.setItem(WINDOW_KEY, windowKey);
    } catch {
      // storage unavailable; the key lives in this module for this page
    }
    return true;
  } catch {
    return false;
  }
}

/** withWindow appends the token and the window key, for the event stream and the terminal socket only. */
export function withWindow(url: string): string {
  const withT = withToken(url);
  return windowKey ? `${withT}&window=${encodeURIComponent(windowKey)}` : withT;
}

export function token(): string {
  return current;
}

// withToken appends the token as a query parameter, for navigations and the
// event stream, where a header cannot be set.
export function withToken(url: string): string {
  if (!current) return url;
  return `${url}${url.includes("?") ? "&" : "?"}token=${encodeURIComponent(current)}`;
}

// authHeaders are sent with every fetch: the token, and the window key when this page holds it.
export function authHeaders(): Record<string, string> {
  if (!current) return {};
  return windowKey ? { Authorization: `Bearer ${current}`, [WINDOW_HEADER]: windowKey } : { Authorization: `Bearer ${current}` };
}
