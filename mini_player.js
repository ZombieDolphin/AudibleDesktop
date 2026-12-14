// SPDX-License-Identifier: MIT
// Copyright (c) 2026 zombiedolphin
// Invoke only the official Cloud Player's transport controls. No audio data is
// accessed and no page navigation, player reload, or media extraction occurs.
function (action) {
  const state = {previous:false, back:false, toggle:false, forward:false,
    next:false, playing:false, known:false, sent:false};
  if (!/(^|\.)audible\.(ca|com)$/i.test(location.hostname) || location.protocol !== 'https:') return state;
  const ids = {miniPrevious:'previous-section', miniBack:'skip-back',
    miniToggle:'play', miniForward:'skip-forward', miniNext:'next-section'};
  const names = {miniPrevious:/^(previous (chapter|section)|chapitre précédent|section précédente)$/i,
    miniBack:/^(rewind|skip back|jump back|backward|reculer|retour|revenir|recul)\b/i,
    miniToggle:/^(play|pause|lecture|lire|mettre en pause|reprendre la lecture)$/i,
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
    if (hints.some(s => /^(pause|mettre en pause|pause-fill)$/i.test(s))) {state.known=true;state.playing=true;}
    else if (hints.some(s => /^(play|lecture|lire|reprendre la lecture|play-fill)$/i.test(s))) {state.known=true;}
    else if (media && typeof media.paused==='boolean') {state.known=true;state.playing=!media.paused && !media.ended;}
    else if (navigator.mediaSession && ['playing','paused'].includes(navigator.mediaSession.playbackState)) {
      state.known=true;state.playing=navigator.mediaSession.playbackState==='playing';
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
