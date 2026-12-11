import { dataApi } from '../../api-data';
import type { Status } from '../../types';
import { el, setHidden, setText } from '../dom';
import { onLanguage, t } from '../i18n';
import { note } from './capture';

/** Preferences > General > About: FormNET's version (the server's, which the build stamps), and the licence text of every third-party component FormNET ships
 *  (THIRD-PARTY-NOTICES.txt, embedded in the server and read from GET /api/notices once, when first shown). */
export class AboutSection {
  readonly el = el('<div class="cv-panel-section cv-about"></div>');
  private readonly version = el('<p class="cv-about-version" translate="no" data-no-i18n dir="ltr"></p>');
  private readonly button = el<HTMLButtonElement>('<button class="cv-btn" type="button" aria-expanded="false"></button>');
  private readonly text = el('<pre class="cv-setup-lines cv-notices" translate="no" data-no-i18n tabindex="0" dir="ltr"></pre>');
  private loaded = false;

  constructor() {
    const paint = (): void => setText(this.button, t('Third-Party Notices...'));
    paint();
    onLanguage(paint);
    setHidden(this.text, true);
    this.button.addEventListener('click', () => void this.toggle());
    this.el.append(this.version, note('The licence texts of the third-party software FormNET ships.'), this.button, this.text);
  }

  refresh(status: Status | null): void {
    setText(this.version, status?.version ? `FormNET ${status.version}` : 'FormNET');
  }

  private async toggle(): Promise<void> {
    if (!this.loaded) {
      try {
        setText(this.text, await dataApi.notices());
        this.loaded = true;
      } catch {
        setText(this.text, t('The third-party notices could not be read.'));
      }
    }
    const open = this.text.hidden;
    setHidden(this.text, !open);
    this.button.setAttribute('aria-expanded', String(open));
  }
}
