/**
 * Tiny WebAudio chime for incoming alerts. We synthesize the tones in
 * the browser instead of shipping an audio file — keeps the bundle
 * small and lets us pick a tone per side without juggling assets.
 *
 *   playAlertChime('BUY')   → ascending two-tone (C5 → E5)
 *   playAlertChime('SELL')  → descending two-tone (E5 → C5)
 *   playAlertChime()        → ascending (default)
 *
 * Browsers block AudioContext until the page sees a user gesture
 * (click / key). We lazy-init on first call and swallow errors before
 * that gesture happens — the alert UI still works, just without sound,
 * and subsequent calls play normally.
 */

const C5 = 523.25;
const E5 = 659.25;

let audioCtx = null;
function ctx() {
  if (audioCtx) return audioCtx;
  const Ctor = window.AudioContext || window.webkitAudioContext;
  if (!Ctor) return null;
  try {
    audioCtx = new Ctor();
  } catch {
    return null;
  }
  return audioCtx;
}

function chime(notes) {
  const ac = ctx();
  if (!ac) return;
  // Resume from a suspended state if the user has now interacted with
  // the page (Safari + Chrome both start contexts suspended until then).
  if (ac.state === 'suspended') {
    ac.resume().catch(() => {});
  }

  const now = ac.currentTime;
  const noteDur = 0.12;
  const gap = 0.02;

  notes.forEach((freq, i) => {
    const start = now + i * (noteDur + gap);
    const end = start + noteDur;

    const osc = ac.createOscillator();
    const gain = ac.createGain();
    osc.type = 'sine';
    osc.frequency.setValueAtTime(freq, start);

    // Quick attack + smooth decay; keeps the sound polite.
    gain.gain.setValueAtTime(0.0001, start);
    gain.gain.exponentialRampToValueAtTime(0.18, start + 0.01);
    gain.gain.exponentialRampToValueAtTime(0.0001, end);

    osc.connect(gain).connect(ac.destination);
    osc.start(start);
    osc.stop(end + 0.05);
  });
}

export function playAlertChime(side) {
  const notes = side === 'SELL' ? [E5, C5] : [C5, E5];
  try {
    chime(notes);
  } catch {
    // Audio is non-essential. Never let it break the alert flow.
  }
}
