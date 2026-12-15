import { PROVIDERS_EVENT, providersApi, providersChanged, type ProviderEntry, type ProvidersState } from '../../api-providers';
import { el, setDisabled, setHidden, setText, setValue } from '../dom';
import { onLanguage, t } from '../i18n';
import { tf, toggleRow, type Row } from './controls';
import { labelled, SayLine, trNote } from './traffic-common';

/** Preferences > Assistant: the family's providers setting (CONTRACTS.md C2) and the assistant's switch, off until the
 *  person turns it on. One provider is chosen at a time; its address (Ollama, LM Studio and your own), model and key are
 *  edited below it. The key is written only: the field says whether one is kept and where, never what it is. Built once;
 *  paint() patches it from what the server answers. */
export class ProvidersSection {
  readonly el = el('<div class="cv-panel-section fn-providers"></div>');
  private readonly toggle: Row<boolean>;
  private readonly pick = el<HTMLSelectElement>('<select class="cv-input"></select>');
  private readonly name = el<HTMLInputElement>('<input class="cv-input" type="text" spellcheck="false" autocomplete="off" maxlength="80">');
  private readonly base = el<HTMLInputElement>('<input class="cv-input" type="text" spellcheck="false" autocomplete="off" dir="ltr" inputmode="url">');
  private readonly model = el<HTMLInputElement>('<input class="cv-input" type="text" spellcheck="false" autocomplete="off" dir="ltr" list="fn-provider-models">');
  private readonly models = el<HTMLDataListElement>('<datalist id="fn-provider-models"></datalist>');
  private readonly key = el<HTMLInputElement>('<input class="cv-input" type="password" autocomplete="new-password" spellcheck="false" dir="ltr">');
  private readonly list = el<HTMLButtonElement>('<button type="button" class="cv-btn cv-btn-ghost"></button>');
  private readonly saveKey = el<HTMLButtonElement>('<button type="button" class="cv-btn cv-btn-ghost"></button>');
  private readonly dropKey = el<HTMLButtonElement>('<button type="button" class="cv-btn cv-btn-ghost"></button>');
  private readonly apply = el<HTMLButtonElement>('<button type="button" class="cv-btn cv-btn-ghost"></button>');
  private readonly addOwn = el<HTMLButtonElement>('<button type="button" class="cv-btn cv-btn-ghost"></button>');
  private readonly dropOwn = el<HTMLButtonElement>('<button type="button" class="cv-btn cv-btn-ghost cv-btn-danger"></button>');
  private readonly nameRow: HTMLElement;
  private readonly where = el('<p class="cv-note fn-prov-where" role="status"></p>');
  private readonly say = new SayLine();
  private state: ProvidersState | null = null;
  private shownIds = '';
  private editing = '';

  constructor() {
    this.toggle = toggleRow('Turn on the assistant', (on) => this.save({ enabled: on }, on ? 'On.' : 'Off.'));
    this.pick.addEventListener('change', () => {
      const s = this.state;
      if (!s) return;
      this.editing = '';
      this.saveWith({ ...s.providers, active: this.pick.value }, 'Applied.');
    });
    this.list.addEventListener('click', () => this.listModels());
    this.saveKey.addEventListener('click', () => this.writeKey(this.key.value));
    this.dropKey.addEventListener('click', () => this.writeKey(''));
    this.apply.addEventListener('click', () => this.applyEntry());
    this.addOwn.addEventListener('click', () => this.addEntry());
    this.dropOwn.addEventListener('click', () => this.removeEntry());
    for (const n of [this.name, this.base, this.model]) {
      n.addEventListener('input', () => { this.editing = this.pick.value; });
      n.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); this.applyEntry(); } });
    }
    this.key.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); this.writeKey(this.key.value); } });
    const modelRow = el('<span class="cv-row-actions"></span>');
    modelRow.append(this.model, this.models, this.list);
    const keyRow = el('<span class="cv-row-actions"></span>');
    keyRow.append(this.key, this.saveKey, this.dropKey);
    this.nameRow = labelled('Name', this.name);
    const bar = el('<div class="cv-improve"></div>');
    bar.append(this.apply, this.addOwn, this.dropOwn);
    this.el.append(this.toggle.el,
      trNote('The assistant answers in a tab of the dock and runs FormNET\'s own menu commands for you, with the provider chosen here. It is off until you turn it on.'),
      labelled('Provider', this.pick), this.nameRow, labelled('Address', this.base), labelled('Model', modelRow), labelled('Key', keyRow),
      bar, this.say.el, this.where,
      trNote('OpenCode, OpenCode Go, Anthropic, OpenAI, xAI, Google, OpenRouter, Ollama, LM Studio, or any OpenAI-compatible provider of your own. The key goes only to the chosen provider\'s address.'));
    const words = (): void => {
      setText(this.list, t('List models'));
      setText(this.saveKey, t('Save key'));
      setText(this.dropKey, t('Remove key'));
      setText(this.apply, t('Apply'));
      setText(this.addOwn, t('Add your own provider'));
      setText(this.dropOwn, t('Remove this provider'));
      this.base.placeholder = 'https://example.com/v1';
      this.model.setAttribute('aria-label', t('Model'));
      this.key.setAttribute('aria-label', t('Key'));
      this.shownIds = '';
      this.paint(this.state);
    };
    words();
    onLanguage(words);
    document.addEventListener(PROVIDERS_EVENT, (e) => this.paint((e as CustomEvent<ProvidersState>).detail));
  }

  /** Reads the setting again; Preferences calls it when it opens. */
  refresh(): void {
    providersApi.get().then((s) => this.paint(s)).catch((err: unknown) => this.say.fail(err));
  }

  private entry(): ProviderEntry | undefined {
    return this.state?.providers.list.find((e) => e.id === this.pick.value);
  }

  private paint(s: ProvidersState | null): void {
    this.state = s;
    const off = !s;
    for (const n of [this.pick, this.name, this.base, this.model, this.key, this.list, this.saveKey, this.apply, this.addOwn] as const) setDisabled(n, off);
    if (!s) { setDisabled(this.dropKey, true); setDisabled(this.dropOwn, true); return; }
    this.toggle.set(s.assistant.enabled);
    const ids = s.providers.list.map((e) => `${e.id}=${e.name}`).join('|') + `|${t('Choose a provider')}`;
    if (ids !== this.shownIds) {
      this.shownIds = ids;
      this.pick.replaceChildren(new Option(t('Choose a provider'), ''), ...s.providers.list.map((e) => new Option(e.kind === 'custom' ? e.name : t(e.name), e.id)));
    }
    if (this.pick.value !== s.providers.active) this.pick.value = s.providers.active;
    const e = this.entry();
    const preset = s.presets.find((p) => p.id === e?.id);
    const own = e?.kind === 'custom';
    setHidden(this.nameRow, !own);
    setDisabled(this.base, !e || !(own || preset?.local));
    for (const n of [this.model, this.key, this.list, this.saveKey, this.apply] as const) setDisabled(n, !e);
    setDisabled(this.dropKey, !e || !s.has_key[e.id]);
    setDisabled(this.dropOwn, !own);
    if (this.editing !== this.pick.value) {
      setValue(this.name, e?.name ?? '');
      setValue(this.base, e?.base_url ?? '');
      setValue(this.model, e?.model ?? '');
    }
    this.key.placeholder = e && s.has_key[e.id] ? t('set (type to replace)') : preset?.local ? t('none needed') : t('none');
    const where = s.error ? s.error : s.keys.store === 'system' ? tf('Keys are kept in {store}.', { store: s.keys.backend }) : s.keys.store === 'file' ? t('Keys are kept in an encrypted file only you can read; its key is kept apart from it.') : '';
    setText(this.where, where);
  }

  private save(assistant: ProvidersState['assistant'], done: string): void {
    const s = this.state;
    if (!s) return;
    this.say.clear();
    providersApi.save(s.providers, assistant).then((n) => { this.paint(n); providersChanged(n); this.say.ok(done); }).catch((err: unknown) => { this.say.fail(err); this.paint(this.state); });
  }

  private saveWith(providers: ProvidersState['providers'], done: string): void {
    const s = this.state;
    if (!s) return;
    this.say.clear();
    providersApi.save(providers, s.assistant).then((n) => { this.editing = ''; this.paint(n); providersChanged(n); this.say.ok(done); }).catch((err: unknown) => { this.say.fail(err); this.paint(this.state); });
  }

  private applyEntry(): void {
    const s = this.state, e = this.entry();
    if (!s || !e) return;
    const next = { ...e, base_url: this.base.value.trim(), model: this.model.value.trim(), ...(e.kind === 'custom' ? { name: this.name.value.trim() } : {}) };
    this.saveWith({ ...s.providers, list: s.providers.list.map((x) => (x.id === e.id ? next : x)) }, 'Applied.');
  }

  private addEntry(): void {
    const s = this.state;
    if (!s) return;
    let n = 1;
    while (s.providers.list.some((e) => e.id === `custom-${n}`)) n++;
    const id = `custom-${n}`;
    const own: ProviderEntry = { id, kind: 'custom', name: tf('My provider {n}', { n: String(n) }), base_url: 'https://example.com/v1', model: '', key_ref: `provider:${id}` };
    this.saveWith({ active: id, list: [...s.providers.list, own] }, 'Added. Set its address, model and key.');
  }

  private removeEntry(): void {
    const s = this.state, e = this.entry();
    if (!s || e?.kind !== 'custom') return;
    void providersApi.setKey(e.id, '').catch(() => undefined).then(() => this.saveWith({ active: '', list: s.providers.list.filter((x) => x.id !== e.id) }, 'Removed.'));
  }

  private writeKey(value: string): void {
    const e = this.entry();
    if (!e) return;
    this.say.clear();
    providersApi.setKey(e.id, value.trim())
      .then((n) => { this.key.value = ''; this.paint(n); providersChanged(n); this.say.ok(value.trim() ? 'The key was saved.' : 'The key was removed.'); })
      .catch((err: unknown) => this.say.fail(err));
  }

  private listModels(): void {
    const e = this.entry();
    if (!e) return;
    this.say.clear();
    setDisabled(this.list, true);
    providersApi.models(e.id)
      .then((r) => {
        this.models.replaceChildren(...r.models.map((m) => new Option(m.id, m.id)));
        this.say.ok(r.models.length ? 'Pick a model from the list in the Model field.' : 'The provider listed no models; type the model name.');
        this.model.focus();
      })
      .catch((err: unknown) => this.say.fail(err))
      .finally(() => setDisabled(this.list, false));
  }
}
