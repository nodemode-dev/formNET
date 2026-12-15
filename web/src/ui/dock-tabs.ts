import { termuxAllow, termuxCheck, termuxRun, termuxState } from '../android';
import { PROVIDERS_EVENT, providersApi, providersChanged, type ProvidersState, type Tool, type Turn } from '../api-providers';
import type { DockAppTab } from '../dock/adapter';
import { dockIcon } from '../dock/icons';
import type { Commands } from './commands';
import { el, q, setDisabled, setHidden, setText } from './dom';
import { t } from './i18n';
import { tf } from './panels/controls';

/** FormNET's own tabs in the family dock (module 2.4.0 `tabs().own`): Assistant (the C2 providers, always offered),
 *  and on Android, Ollama by its address and the agents Termux reports. Each is built once when first shown and
 *  patched in place after. The icon carries the tab's id, so a command can bring its tab forward (openOwnTab). */
const mark = (id: string, name: string): string => `<span data-own-tab="${id}" style="display:contents">${dockIcon(name, 14)}</span>`;

/** Brings an own tab forward in an open dock. */
export function openOwnTab(id: string): void {
  requestAnimationFrame(() => document.querySelector<HTMLElement>(`.ft-dock-tab [data-own-tab="${id}"]`)?.closest<HTMLButtonElement>('.ft-dock-tab')?.click());
}

const LEFT_OUT = new Set(['undo', 'redo', 'cut', 'copy', 'paste', 'select-all', 'assistant', 'desktop-title-bar', 'terminal', 'terminal-new', 'window-minimize', 'window-maximize']);
const MAX_ROUNDS = 6;

function tools(commands: Commands): Tool[] {
  return commands.all()
    .filter((c) => !LEFT_OUT.has(c.id) && !c.id.startsWith('install-') && commands.enabled(c))
    .slice(0, 120)
    .map((c) => ({ name: c.id, description: [commands.label(c).replace(/\.\.\.$/, ''), c.description, c.when].filter(Boolean).join('. ') }));
}

export interface AssistantHost { commands(): Commands | null; openSettings(): void }

/** The assistant: the provider chosen in Preferences answers, and runs the window's menu commands as its tools. Off
 *  until turned on in Preferences, Assistant; the tab then says how to turn it on. A command that asks first (Clear
 *  Recording, an export with secrets) still asks the person in its own dialog. */
export function assistantTab(host: AssistantHost): DockAppTab {
  return {
    id: 'providers',
    label: t('Assistant'),
    icon: mark('providers', 'providers'),
    mount: (pane) => {
      const box = el('<div class="fn-own"></div>');
      const now = el('<p class="cv-note" aria-live="polite"></p>');
      const settings = el<HTMLButtonElement>('<button type="button" class="cv-btn"></button>');
      const log = el('<div class="fn-own-log" role="log"></div>');
      const form = el<HTMLFormElement>('<form class="fn-own-ask"><textarea class="cv-input" rows="2" spellcheck="true"></textarea><button type="submit" class="cv-btn cv-btn-primary"></button></form>');
      const input = q<HTMLTextAreaElement>(form, 'textarea');
      const send = q<HTMLButtonElement>(form, 'button');
      const bar = el('<div class="fn-own-buttons"></div>');
      bar.append(settings);
      box.append(now, bar, log, form);
      pane.append(box);
      setText(settings, t('Assistant settings'));
      setText(send, t('Send'));
      input.placeholder = t('Ask the assistant, for example: show the hosts');
      input.setAttribute('aria-label', t('Message to the assistant'));
      settings.addEventListener('click', () => host.openSettings());
      const turns: Turn[] = [];
      let busy = false;
      let ready = false;
      const line = (who: 'you' | 'model' | 'did' | 'fail', text: string): void => {
        const p = el(`<p class="fn-own-line is-${who}"></p>`);
        setText(p, text);
        log.append(p);
        log.scrollTop = log.scrollHeight;
      };
      const paint = (s: ProvidersState): void => {
        const e = s.providers.list.find((x) => x.id === s.providers.active);
        ready = s.assistant.enabled && !!e && !!e.model;
        setText(now, !s.assistant.enabled ? t('The assistant is off. Turn it on in Assistant settings.')
          : !e ? t('No provider is chosen yet. Choose one in Assistant settings.')
            : !e.model ? t('The provider has no model chosen yet. Choose one in Assistant settings.')
              : tf('Answers come from {provider} ({model}).', { provider: e.kind === 'custom' ? e.name : t(e.name), model: e.model }));
        setHidden(form, !s.assistant.enabled);
        setDisabled(send, busy || !ready);
      };
      document.addEventListener(PROVIDERS_EVENT, (ev) => paint((ev as CustomEvent<ProvidersState>).detail));
      providersApi.get().then(paint).catch((err: unknown) => setText(now, err instanceof Error ? err.message : String(err)));
      const ask = async (text: string): Promise<void> => {
        const commands = host.commands();
        if (!commands) return;
        turns.push({ role: 'user', content: text });
        line('you', text);
        for (let round = 0; round < MAX_ROUNDS; round++) {
          const reply = await providersApi.turn(turns, tools(commands));
          turns.push({ role: 'assistant', content: reply.text, ...(reply.tool_calls.length ? { tool_calls: reply.tool_calls } : {}) });
          if (reply.text) line('model', reply.text);
          if (!reply.tool_calls.length) return;
          for (const call of reply.tool_calls) {
            const cmd = commands.get(call.name);
            const ran = !!cmd && !LEFT_OUT.has(call.name) && commands.run(call.name);
            if (cmd) line(ran ? 'did' : 'fail', tf(ran ? 'Ran {command}.' : 'Could not run {command} now.', { command: t(commands.label(cmd)).replace(/\.\.\.$/, '') }));
            turns.push({ role: 'tool', tool_call_id: call.id, content: ran ? 'done' : 'not available now' });
          }
        }
      };
      form.addEventListener('submit', (ev) => {
        ev.preventDefault();
        const text = input.value.trim();
        if (!text || busy || !ready) return;
        input.value = '';
        busy = true;
        setDisabled(send, true);
        void ask(text)
          .catch((err: unknown) => line('fail', err instanceof Error ? err.message : String(err)))
          .finally(() => { busy = false; setDisabled(send, !ready); });
      });
      input.addEventListener('keydown', (ev) => { if (ev.key === 'Enter' && !ev.shiftKey) { ev.preventDefault(); form.requestSubmit(); } });
    },
  };
}

const toBase = (typed: string): string => {
  let a = typed.trim().replace(/\/+$/, '');
  if (a && !/^https?:\/\//i.test(a)) a = `http://${a}`;
  return a && !/\/v1$/.test(a) ? `${a}/v1` : a;
};
const shown = (base: string): string => base.replace(/\/v1$/, '');

/** Android: Ollama on a computer on the network, or in Termux on this device, by its address. The address becomes the
 *  Ollama provider's; its models are listed, and Use makes one the assistant's. */
export function ollamaTab(openSettings: () => void): DockAppTab {
  return {
    id: 'ollama-address',
    label: 'Ollama',
    icon: mark('ollama-address', 'ollama'),
    mount: (pane) => {
      const box = el('<div class="fn-own"></div>');
      const form = el<HTMLFormElement>('<form class="fn-own-address"><label for="fn-ollama-address"></label><input id="fn-ollama-address" class="cv-input" type="url" inputmode="url" autocomplete="off" spellcheck="false" dir="ltr" placeholder="http://192.168.1.20:11434"><button type="submit" class="cv-btn"></button></form>');
      const address = q<HTMLInputElement>(form, 'input');
      const show = q<HTMLButtonElement>(form, 'button');
      const say = el('<p class="cv-note" aria-live="polite"></p>');
      const list = el('<div class="fn-own-list"></div>');
      const settings = el<HTMLButtonElement>('<button type="button" class="cv-btn"></button>');
      const bar = el('<div class="fn-own-buttons"></div>');
      bar.append(settings);
      box.append(form, say, list, bar);
      pane.append(box);
      setText(q(form, 'label'), t('Server address'));
      setText(show, t('Show its models'));
      setText(say, t('Ollama on a computer on your network, or in Termux on this device, is reached by its address.'));
      setText(settings, t('Assistant settings'));
      settings.addEventListener('click', openSettings);
      const rows = new Map<string, { row: HTMLElement; use: HTMLButtonElement }>();
      let state: ProvidersState | null = null;
      const paint = (models: string[]): void => {
        const keep = new Set(models);
        for (const [m, r] of rows) if (!keep.has(m)) { r.row.remove(); rows.delete(m); }
        const e = state?.providers.list.find((x) => x.id === 'ollama');
        for (const m of models) {
          let r = rows.get(m);
          if (!r) {
            const row = el('<div class="fn-own-row"><span class="fn-own-name mono"></span><button type="button" class="cv-btn"></button></div>');
            setText(q(row, '.fn-own-name'), m);
            const use = q<HTMLButtonElement>(row, 'button');
            use.addEventListener('click', () => void choose(m));
            r = { row, use };
            rows.set(m, r);
            list.append(row);
          }
          const on = state?.providers.active === 'ollama' && e?.model === m;
          setText(r.use, on ? t('In use') : t('Use'));
          setDisabled(r.use, on);
        }
      };
      const save = async (change: (s: ProvidersState) => ProvidersState['providers'], enable = false): Promise<void> => {
        const s = state ?? await providersApi.get();
        const next = await providersApi.save(change(s), enable ? { enabled: true } : s.assistant);
        state = next;
        providersChanged(next);
      };
      const choose = async (model: string): Promise<void> => {
        try {
          await save((s) => ({ active: 'ollama', list: s.providers.list.map((x) => (x.id === 'ollama' ? { ...x, model } : x)) }), true);
          paint([...rows.keys()]);
          setText(say, tf('The assistant now answers with {model}.', { model }));
        } catch (err) {
          setText(say, err instanceof Error ? err.message : String(err));
        }
      };
      const check = async (): Promise<void> => {
        const base = toBase(address.value);
        if (!base) return;
        setDisabled(show, true);
        setText(say, tf('Asking Ollama at {address}.', { address: shown(base) }));
        try {
          await save((s) => ({ ...s.providers, list: s.providers.list.map((x) => (x.id === 'ollama' ? { ...x, base_url: base } : x)) }));
          const models = (await providersApi.models('ollama')).models.map((m) => m.id);
          address.value = shown(base);
          paint(models);
          setText(say, models.length ? t('Choose the model the assistant uses.') : tf('Ollama at {address} has no models yet. Run ollama pull there, then show its models again.', { address: shown(base) }));
        } catch {
          setText(say, tf('Nothing answers at {address}. Start Ollama there, or change the address.', { address: shown(base) }));
        } finally {
          setDisabled(show, false);
        }
      };
      form.addEventListener('submit', (ev) => { ev.preventDefault(); void check(); });
      providersApi.get().then((s) => {
        state = s;
        const e = s.providers.list.find((x) => x.id === 'ollama');
        if (e && !address.value) address.value = shown(e.base_url);
      }).catch(() => undefined);
    },
  };
}

const TERMUX_AGENTS: ReadonlyArray<{ bin: string; label: string }> = [
  { bin: 'claude', label: 'Claude Code' },
  { bin: 'codex', label: 'Codex' },
  { bin: 'opencode', label: 'OpenCode' },
  { bin: 'grok', label: 'Grok Build' },
];

/** Android: Claude Code, Codex, OpenCode and Grok Build run inside Termux. Only the ones Termux reports are listed;
 *  without Termux, its permission or allow-external-apps, the two setup steps show instead. */
export function termuxTab(): DockAppTab {
  return {
    id: 'termux',
    label: t('Termux agents'),
    icon: mark('termux', 'termux'),
    mount: (pane) => {
      const box = el('<div class="fn-own"></div>');
      const say = el('<p class="cv-note" aria-live="polite"></p>');
      const allow = el<HTMLButtonElement>('<button type="button" class="cv-btn"></button>');
      const steps = el('<ol class="fn-own-steps"><li><span></span> </li><li><span></span> <code>echo allow-external-apps=true &gt;&gt; ~/.termux/termux.properties &amp;&amp; termux-reload-settings</code></li></ol>');
      const [one, two] = Array.from(steps.querySelectorAll<HTMLElement>('li > span'));
      one.after(allow);
      setText(one, t('Allow FormNET to run commands in Termux.'));
      setText(two, t('In Termux, run this line once, then check again:'));
      setText(allow, t('Allow'));
      setHidden(steps, true);
      const list = el('<div class="fn-own-list"></div>');
      const rows = TERMUX_AGENTS.map((a) => {
        const row = el('<div class="fn-own-row" hidden><span class="fn-own-name"></span><button type="button" class="cv-btn"></button></div>');
        setText(q(row, '.fn-own-name'), a.label);
        const start = q<HTMLButtonElement>(row, 'button');
        setText(start, t('Start'));
        start.addEventListener('click', () => { void termuxRun(a.bin).then((ok) => { if (!ok) setText(say, tf('{program} could not be started in Termux.', { program: a.label })); }); });
        list.append(row);
        return { a, row };
      });
      const again = el<HTMLButtonElement>('<button type="button" class="cv-btn"></button>');
      setText(again, t('Check again'));
      const bar = el('<div class="fn-own-buttons"></div>');
      bar.append(again);
      box.append(say, steps, list, bar);
      pane.append(box);
      const check = async (): Promise<void> => {
        setText(say, t('Looking for Termux.'));
        const st = await termuxState();
        if (!st.installed) {
          setHidden(steps, true);
          for (const { row } of rows) setHidden(row, true);
          setText(say, t('Claude Code, Codex, OpenCode and Grok Build run on this device inside Termux. Install Termux from F-Droid or GitHub, then check again.'));
          return;
        }
        setDisabled(allow, st.permission);
        if (!st.permission) {
          setHidden(steps, false);
          setText(say, t('Termux is installed. Two steps let FormNET start agents in it:'));
          return;
        }
        setText(say, t('Asking Termux which agents it has.'));
        const got = await termuxCheck();
        if (!got.ok) {
          setHidden(steps, false);
          setText(say, t('Termux did not answer. The second step below may be missing.'));
          return;
        }
        setHidden(steps, true);
        for (const { a, row } of rows) setHidden(row, !got.found.includes(a.bin));
        setText(say, got.found.length ? t('Agents start in a new Termux session. Each one asks you to sign in the first time.') : t('Termux has none of Claude Code, Codex, OpenCode or Grok Build yet. Install one inside Termux, then check again.'));
      };
      allow.addEventListener('click', () => void termuxAllow().then(() => check()));
      again.addEventListener('click', () => void check());
      void check();
    },
  };
}
