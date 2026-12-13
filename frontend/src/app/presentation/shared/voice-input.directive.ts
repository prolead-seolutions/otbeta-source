import { AfterViewInit, Directive, ElementRef, NgZone, OnDestroy, Renderer2, inject } from '@angular/core';

interface SpeechRecognitionAlternativeLike {
  transcript: string;
}

interface SpeechRecognitionResultLike {
  isFinal: boolean;
  0: SpeechRecognitionAlternativeLike;
}

interface SpeechRecognitionEventLike {
  resultIndex: number;
  results: ArrayLike<SpeechRecognitionResultLike>;
}

interface SpeechRecognitionInstanceLike {
  continuous: boolean;
  interimResults: boolean;
  lang: string;
  onresult: ((event: SpeechRecognitionEventLike) => void) | null;
  onerror: ((event: { error?: string }) => void) | null;
  onend: (() => void) | null;
  start(): void;
  stop(): void;
}

type SpeechRecognitionCtor = new () => SpeechRecognitionInstanceLike;

@Directive({
  selector:
    'textarea[ngModel], input[ngModel]:not([type="date"]):not([type="file"]):not([type="checkbox"]):not([type="password"]):not([type="hidden"])',
  standalone: true
})
export class VoiceInputDirective implements AfterViewInit, OnDestroy {
  private static activeStopFn: (() => void) | null = null;

  private readonly elRef = inject(ElementRef<HTMLInputElement | HTMLTextAreaElement>);
  private readonly renderer = inject(Renderer2);
  private readonly zone = inject(NgZone);

  private micBtn: HTMLButtonElement | null = null;
  private recognition: SpeechRecognitionInstanceLike | null = null;
  private listening = false;
  private baseValue = '';
  private finalTranscript = '';

  ngAfterViewInit(): void {
    const el = this.elRef.nativeElement;
    if (el.dataset['noVoice'] === 'true') {
      return;
    }
    const parent = el.parentNode;
    if (!parent) {
      return;
    }

    const wrapper = this.renderer.createElement('div') as HTMLDivElement;
    this.renderer.addClass(wrapper, 'voice-input-wrapper');
    if (el.tagName.toLowerCase() === 'textarea') {
      this.renderer.addClass(wrapper, 'voice-textarea-wrapper');
    }

    this.renderer.insertBefore(parent, wrapper, el);
    this.renderer.appendChild(wrapper, el);
    this.renderer.addClass(el, 'voice-enabled-control');

    const btn = this.renderer.createElement('button') as HTMLButtonElement;
    this.renderer.setAttribute(btn, 'type', 'button');
    this.renderer.addClass(btn, 'voice-mic-btn');
    this.renderer.setAttribute(btn, 'title', 'Speak into this field (Speech-to-Text)');
    this.renderer.setAttribute(btn, 'aria-label', 'Speak into this field');
    btn.innerHTML = `<svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><line x1="12" x2="12" y1="19" y2="22"/></svg>`;

    this.renderer.listen(btn, 'click', (ev: Event) => {
      ev.preventDefault();
      ev.stopPropagation();
      this.toggleListening();
    });

    this.renderer.appendChild(wrapper, btn);
    this.micBtn = btn;
  }

  private getSpeechCtor(): SpeechRecognitionCtor | null {
    const win = window as unknown as {
      SpeechRecognition?: SpeechRecognitionCtor;
      webkitSpeechRecognition?: SpeechRecognitionCtor;
    };
    return win.SpeechRecognition ?? win.webkitSpeechRecognition ?? null;
  }

  private toggleListening(): void {
    if (this.listening) {
      this.stopListening();
      return;
    }

    const Ctor = this.getSpeechCtor();
    if (!Ctor) {
      window.alert('Speech-to-text is not supported in this browser. Please use Chrome or Edge.');
      return;
    }

    if (VoiceInputDirective.activeStopFn) {
      VoiceInputDirective.activeStopFn();
    }

    const el = this.elRef.nativeElement;
    this.baseValue = el.value.trim();
    this.finalTranscript = '';

    const rec = new Ctor();
    rec.continuous = true;
    rec.interimResults = true;
    rec.lang = 'en-US';

    rec.onresult = (event: SpeechRecognitionEventLike) => {
      this.zone.run(() => {
        let interim = '';
        let newlyFinal = '';
        for (let i = event.resultIndex; i < event.results.length; i++) {
          const chunk = event.results[i][0]?.transcript ?? '';
          if (event.results[i].isFinal) {
            newlyFinal += chunk + ' ';
          } else {
            interim += chunk;
          }
        }
        if (newlyFinal) {
          this.finalTranscript = (this.finalTranscript + ' ' + newlyFinal).trim();
        }
        const spoken = [this.finalTranscript, interim.trim()].filter(Boolean).join(' ');
        const separator = this.baseValue ? (el.tagName.toLowerCase() === 'textarea' ? '\n' : ' ') : '';
        el.value = spoken ? `${this.baseValue}${separator}${spoken}` : this.baseValue;
        el.dispatchEvent(new Event('input', { bubbles: true }));
      });
    };

    rec.onerror = () => {
      this.zone.run(() => this.stopListening());
    };

    rec.onend = () => {
      this.zone.run(() => this.resetButtonState());
    };

    this.recognition = rec;
    this.listening = true;
    VoiceInputDirective.activeStopFn = () => this.stopListening();
    if (this.micBtn) {
      this.renderer.addClass(this.micBtn, 'listening');
      this.renderer.setAttribute(this.micBtn, 'title', 'Stop dictation');
    }
    rec.start();
  }

  private stopListening(): void {
    if (this.recognition) {
      try {
        this.recognition.stop();
      } catch {
        // Ignore already-stopped recognition errors
      }
      this.recognition = null;
    }
    this.resetButtonState();
  }

  private resetButtonState(): void {
    this.listening = false;
    if (VoiceInputDirective.activeStopFn) {
      VoiceInputDirective.activeStopFn = null;
    }
    if (this.micBtn) {
      this.renderer.removeClass(this.micBtn, 'listening');
      this.renderer.setAttribute(this.micBtn, 'title', 'Speak into this field (Speech-to-Text)');
    }
  }

  ngOnDestroy(): void {
    this.stopListening();
  }
}
