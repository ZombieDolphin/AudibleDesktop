// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
// Invoke only the official Cloud Player's transport controls. No audio data is
// accessed and no page navigation, player reload, or media extraction occurs.
function (action, repairIcon = false) {
  const state = {previous:false, back:false, toggle:false, forward:false,
    next:false, playing:false, known:false, sent:false};
  if (!/(^|\.)audible\.(ca|com)$/i.test(location.hostname) || location.protocol !== 'https:') return state;
  const overlayId = 'audible-desktop-transport-glyph';
  const ids = {miniPrevious:'previous-section', miniBack:'skip-back',
    miniToggle:'play', miniForward:'skip-forward', miniNext:'next-section'};
  const names = {miniPrevious:/^(previous (chapter|section)|chapitre précédent|section précédente)$/i,
    miniBack:/^(rewind|skip back|jump back|backward|reculer|retour|revenir|recul)\b/i,
    miniToggle:/^(play(?: audiobook| audio| playback)?|pause(?: audiobook| audio| playback)?|lecture|lire|mettre en pause|reprendre la lecture|reanudar|reproducir|pausar|재생|일시정지|일시 정지|再生|一時停止|播放|暂停|繼續播放|暫停)$/i,
    miniForward:/^(skip forward|jump forward|fast forward|forward|avancer|avance)\b/i,
    miniNext:/^(next (chapter|section)|chapitre suivant|section suivante)$/i};
  const buttons = [...document.querySelectorAll('adbl-icon-button,button,[role="button"]')];
  const inner = el => el?.shadowRoot?.querySelector('button,[role="button"]');
  const usable = el => !!el && !el.disabled && !el.hasAttribute('disabled') &&
    el.getAttribute('aria-disabled') !== 'true' && !el.hidden &&
    el.getClientRects().length > 0 && getComputedStyle(el).visibility !== 'hidden' &&
    (!inner(el) || (!inner(el).disabled && inner(el).getAttribute('aria-disabled') !== 'true'));
  const label = el => [el.getAttribute('aria-label'),el.getAttribute('title'),
    inner(el)?.getAttribute('aria-label'),inner(el)?.getAttribute('title')].filter(Boolean);
  const find = key => {
    const exact = buttons.find(el => el.getAttribute('data-testid') === ids[key] && usable(el));
    if (exact) return exact;
    if (key === 'miniToggle') {
      const pause = buttons.find(el => el.getAttribute('data-testid') === 'pause' && usable(el));
      if (pause) return pause;
    }
    return buttons.find(el => usable(el) && label(el).some(s => names[key].test(s.trim())));
  };
  const controls = Object.fromEntries(Object.keys(ids).map(k => [k,find(k)]));
  state.previous=!!controls.miniPrevious; state.back=!!controls.miniBack;
  state.toggle=!!controls.miniToggle; state.forward=!!controls.miniForward;
  state.next=!!controls.miniNext;
  const toggle = controls.miniToggle;
  if (toggle) {
    const media = document.getElementById('audible-player') || document.querySelector('audio');
    const icon = toggle.shadowRoot?.querySelector('adbl-icon') || toggle.querySelector('adbl-icon');
    const hints = [...label(toggle),icon?.getAttribute('name'),toggle.getAttribute('data-testid')==='pause'?'pause':''].filter(Boolean);
    if (hints.some(s => /^(pause(?: audiobook| audio| playback)?|mettre en pause|pause-fill|pausar|일시정지|일시 정지|一時停止|暂停|暫停)$/i.test(s))) {state.known=true;state.playing=true;}
    else if (hints.some(s => /^(play(?: audiobook| audio| playback)?|lecture|lire|reprendre la lecture|play-fill|reproducir|reanudar|재생|再生|播放|繼續播放)$/i.test(s))) {state.known=true;}
    else if (media && typeof media.paused==='boolean') {state.known=true;state.playing=!media.paused && !media.ended;}
    else if (navigator.mediaSession && ['playing','paused'].includes(navigator.mediaSession.playbackState)) {
      state.known=true;state.playing=navigator.mediaSession.playbackState==='playing';
    }
  }
  // Chromium's forced dark mode can erase the central Cloud Player glyph.
  // Paint a non-interactive, high-contrast replacement over the real control.
  // The original button retains its click target, focus, label and playback logic.
  // Never draw a guessed glyph or cover another dialog or an unrelated element.
  if (typeof document.createElement === 'function') {
    let overlay = document.getElementById(overlayId);
    const removeOverlay = () => { if (overlay) overlay.remove(); };
    if (!repairIcon || !toggle || !state.known) {
      removeOverlay();
    } else {
      const box = toggle.getBoundingClientRect();
      const size = Math.min(box.width, box.height);
      const x = box.left + box.width / 2, y = box.top + box.height / 2;
      const hit = document.elementFromPoint(x, y);
      if (size < 20 || size > 160 || !hit || !(hit === toggle || toggle.contains(hit))) {
        removeOverlay();
      } else {
        if (!overlay) {
          overlay = document.createElement('span');
          overlay.id = overlayId;
          overlay.setAttribute('aria-hidden', 'true');
          overlay.style.cssText = 'all:initial;position:fixed;display:grid;place-items:center;' +
            'pointer-events:none;z-index:2147483647;border-radius:50%;' +
            'background:#ff9900;color:#161616;color-scheme:only light;box-sizing:border-box;';
          const glyph = document.createElement('span');
          glyph.style.cssText = 'all:initial;display:block;width:46%;height:46%;' +
            'background:#161616;color-scheme:only light;pointer-events:none;';
          overlay.appendChild(glyph);
          document.documentElement.appendChild(overlay);
          // Hide stale geometry immediately during scrolling/resizing. The host
          // refreshes it from the live button on its next playback-state poll.
          const hide = () => { const el = document.getElementById(overlayId); if (el) el.style.visibility = 'hidden'; };
          if (!window.__audibleDesktopGlyphEvents) {
            window.__audibleDesktopGlyphEvents = true;
            window.addEventListener('resize', hide);
            window.addEventListener('scroll', hide, true);
          }
        }
        const diameter = size * 0.96;
        Object.assign(overlay.style, {left:`${x - diameter/2}px`,top:`${y - diameter/2}px`,
          width:`${diameter}px`,height:`${diameter}px`,visibility:'visible'});
        overlay.firstElementChild.style.clipPath = state.playing
          ? 'polygon(12% 0,40% 0,40% 100%,12% 100%,12% 0,60% 0,88% 0,88% 100%,60% 100%,60% 0)'
          : 'polygon(20% 0,95% 50%,20% 100%)';
      }
    }
  }
  if (Object.hasOwn(ids,action) && controls[action]) {
    // For open web components, click their native button so the site's own
    // event handler runs. Closed components still receive a normal host click.
    const target=inner(controls[action]) || controls[action];
    target.click(); state.sent=true;
  }
  return state;
}
