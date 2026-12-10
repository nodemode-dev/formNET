import { approvalApi, type ApprovalAnswer, type ApprovalEvent, type ApprovalRequest } from '../api-approvals';
import { Dialog } from './dialogs';
import { el, q, setHidden, setText } from './dom';
import { t } from './i18n';
import { tf } from './panels/controls';

/** What each action does, in a sentence that names who asks. */
const SAYS: Record<ApprovalRequest['action'], string> = {
  clear_flows: '{client} asks to clear the recording. Every flow kept now is dropped, in this window too, and it cannot be undone.',
  set_interception: '{client} asks to change HTTPS interception. This changes the proxy for every program using it and is kept for the next start.',
  set_passthrough: '{client} asks to replace the passthrough list. This changes the proxy for every program using it and is kept for the next start.',
  export_har: '{client} asks to export a HAR file into FormNET\'s exports folder. Secrets are redacted in it, and the file names what was redacted.',
};

/** The detail row each action shows: its label and how the value is read from the request. */
const DETAIL: Record<ApprovalRequest['action'], { label: string; value: (r: ApprovalRequest) => string }> = {
  clear_flows: { label: 'Flows', value: (r) => String(r.flows ?? 0) },
  set_interception: { label: 'HTTPS interception', value: (r) => r.mode ?? '' },
  set_passthrough: { label: 'Passthrough hosts', value: (r) => (r.patterns?.length ? r.patterns.join(', ') : t('none')) },
  export_har: { label: 'File', value: (r) => r.file_name ?? '' },
};

/** FormNET's own question before an agent acts through formnet mcp: one at a time, oldest first. It is built once and
 *  its text patched for each question; Deny has the focus, so Return alone never allows. Allow once lets this one call
 *  act; Always lets this action act without asking until FormNET stops. Closing it denies. A question answered
 *  elsewhere, run out or withdrawn closes it without an answer. */
class ApprovalDialog extends Dialog {
  private readonly says = el<HTMLElement>('<p class="cv-note fn-approval-says"></p>');
  private readonly rows = el<HTMLElement>('<dl class="fn-approval-rows"><dt></dt><dd class="mono" translate="no" dir="ltr"></dd><dt></dt><dd class="mono" translate="no" dir="ltr"></dd></dl>');
  private readonly note = el<HTMLElement>('<p class="cv-note"></p>');
  private readonly deny: HTMLButtonElement;
  private queue: ApprovalRequest[] = [];
  private shown: ApprovalRequest | null = null;
  private answering = false;

  constructor() {
    super('Allow this agent request?', 460);
    this.addClass();
    this.body.append(this.says, this.rows, this.note);
    this.deny = this.button('Deny', 'ghost', () => this.answer('deny'));
    this.button('Always for this tool', 'ghost', () => this.answer('always'));
    this.button('Allow once', 'danger', () => this.answer('once'));
    this.onClose = () => { if (this.shown && !this.answering) this.answer('deny'); };
  }

  private addClass(): void { q<HTMLElement>(this.scrim, '.cv-dialog').classList.add('fn-approval-dlg'); }

  /** Replaces the queue with what the server holds, keeping the question showing when it still waits. */
  load(list: readonly ApprovalRequest[]): void {
    this.queue = [...list].sort((a, b) => (a.asked < b.asked ? -1 : 1));
    if (this.shown && !this.queue.some((r) => r.id === this.shown?.id)) this.dismiss();
    this.next();
  }

  event(e: ApprovalEvent): void {
    if (e.type === 'approval.asked' && e.pending && !this.queue.some((r) => r.id === e.id)) this.queue = [...this.queue, e.pending];
    if (e.type === 'approval.done') {
      this.queue = this.queue.filter((r) => r.id !== e.id);
      if (this.shown?.id === e.id) this.dismiss();
    }
    this.next();
  }

  private next(): void {
    if (this.shown || this.answering) return;
    const r = this.queue[0];
    if (!r) return;
    this.shown = r;
    this.paint(r);
    this.open(this.deny);
  }

  private paint(r: ApprovalRequest): void {
    const client = r.client || t('An agent');
    setText(this.says, tf(SAYS[r.action], { client }));
    const [l1, v1, l2, v2] = Array.from(this.rows.children) as HTMLElement[];
    const d = DETAIL[r.action];
    setText(l1, t(d.label));
    setText(v1, d.value(r));
    const filters = Object.entries(r.filters ?? {}).map(([k, v]) => `${k}=${v}`).join(', ');
    const showFilters = r.action === 'export_har';
    setText(l2, showFilters ? t('Filters') : '');
    setText(v2, showFilters ? filters || t('none') : '');
    setHidden(l2, !showFilters);
    setHidden(v2, !showFilters);
    setText(this.note, t('Not answered, the request is denied after 90 seconds. Always lets this tool act without asking until FormNET stops.'));
  }

  /** Closes the question without answering it; the next one, if any, follows. */
  private dismiss(): void {
    this.answering = true;
    this.shown = null;
    this.close();
    this.answering = false;
  }

  private answer(reply: ApprovalAnswer): void {
    const r = this.shown;
    if (!r) return;
    this.queue = this.queue.filter((x) => x.id !== r.id);
    this.dismiss();
    // An answer that arrives after the question was answered elsewhere or ran out changes nothing; the agent was told.
    approvalApi.answer(r.id, reply).catch(() => undefined).finally(() => this.next());
  }
}

let dialog: ApprovalDialog | null = null;

/** The page's side of the questions: built once, fed by the stream's approval events and by the list on each connect. */
export const approvals = {
  event(e: ApprovalEvent): void { (dialog ??= new ApprovalDialog()).event(e); },
  refresh(): void {
    approvalApi.list()
      .then((r) => (dialog ??= new ApprovalDialog()).load(r.pending ?? []))
      .catch(() => undefined);   // a lost session is reported by the stream; the next connect lists them again
  },
};
