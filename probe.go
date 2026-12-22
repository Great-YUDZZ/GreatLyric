package main

import "os"

func stdinRead(buf []byte) (int, error) {
	return os.Stdin.Read(buf)
}

func deref(b *bool) any {
	if b == nil {
		return "nil"
	}
	return *b
}

// probeJS is injected into the YouTube Music window. It reads the Media Session
// metadata and the <video> element, then posts a compact JSON payload to Go via
// WebKitGTK's script message handler. All DOM access is guarded because the page
// is untrusted and may change at any time.
const probeJS = `(function () {
  var TOKEN = '__GL_TOKEN__';
  var post = function (payload) {
    try {
      window.webkit.messageHandlers.external.postMessage('greatlyric:' + TOKEN + ':' + JSON.stringify(payload));
      return true;
    } catch (e) { return false; }
  };

  // Boot diagnostic: proves the message channel works before anything else.
  var boot = {
    kind: 'boot',
    href: location.href,
    hasWails: typeof window._wails,
    hasWebkit: typeof window.webkit
  };
  try {
    boot.handlers = window.webkit && window.webkit.messageHandlers ? Object.keys(window.webkit.messageHandlers) : [];
  } catch (e) { boot.handlers = ['err:' + e]; }
  post(boot);

  if (window.__greatlyricProbe) {
    if (window.__greatlyricTick) { window.__greatlyricTick(); }
    return;
  }
  window.__greatlyricProbe = true;
  window.__greatlyricToken = TOKEN;

  var send = function (payload) {
    if (!post(payload)) { window.__greatlyricSendError = 'post failed'; }
  };

  var first = function (selectors) {
    for (var i = 0; i < selectors.length; i++) {
      var el = document.querySelector(selectors[i]);
      if (el) { return [selectors[i], el]; }
    }
    return [null, null];
  };

  var playSels = ['#play-pause-button', 'ytmusic-player-bar #play-pause-button', 'tp-yt-paper-icon-button.play-pause-button'];
  var nextSels = ['ytmusic-player-bar yt-icon-button.next-button', '.next-button', '#next-button'];
  var prevSels = ['ytmusic-player-bar yt-icon-button.previous-button', '.previous-button', '#previous-button'];

  window.__greatlyricTick = function () {
    var v = document.querySelector('video');
    var ms = navigator.mediaSession;
    var md = ms && ms.metadata;
    var art = null;
    if (md && md.artwork && md.artwork.length) {
      art = md.artwork[md.artwork.length - 1].src;
    }
    var ps = first(playSels), ns = first(nextSels), pr = first(prevSels);
    send({
      kind: 'state',
      title: md ? md.title : null,
      artist: md ? md.artist : null,
      album: md ? md.album : null,
      cover: art,
      durationSec: v ? v.duration : 0,
      positionSec: v ? v.currentTime : 0,
      playing: v ? !v.paused : (ms ? ms.playbackState === 'playing' : false),
      playbackState: ms ? ms.playbackState : '',
      pageTitle: document.title,
      selectors: { play: ps[0], next: ns[0], prev: pr[0] },
      wailsRuntime: typeof window._wails,
      goBindings: typeof window.go,
      ts: Date.now()
    });
  };

  var video = function () { return document.querySelector('video'); };
  var title = function () {
    var ms = navigator.mediaSession;
    return ms && ms.metadata ? ms.metadata.title : '';
  };

  window.__greatlyricControl = function (action) {
    var pair = null;
    if (action === 'playpause') { pair = first(playSels); }
    else if (action === 'next') { pair = first(nextSels); }
    else if (action === 'prev') { pair = first(prevSels); }

    var v0 = video();
    var beforePaused = v0 ? v0.paused : null;
    var beforeTitle = title();
    var clicked = false;
    if (pair && pair[1]) {
      var target = pair[1].querySelector ? (pair[1].querySelector('button') || pair[1]) : pair[1];
      target.click();
      clicked = true;
    }

    setTimeout(function () {
      var fallback = '';
      var changed;
      if (action === 'playpause') {
        var v1 = video();
        changed = v1 ? v1.paused !== beforePaused : false;
      } else {
        changed = title() !== beforeTitle;
      }
      // Only fall back to shortcuts when the click had no effect.
      if (clicked && !changed) {
        fallback = action === 'playpause' ? 'space' : (action === 'next' ? 'shift+n' : 'shift+p');
        var key = action === 'playpause' ? ' ' : (action === 'next' ? 'N' : 'P');
        var keyCode = action === 'playpause' ? 32 : (action === 'next' ? 78 : 80);
        document.dispatchEvent(new KeyboardEvent('keydown', {
          key: key, code: action === 'playpause' ? 'Space' : 'Key' + key,
          keyCode: keyCode, which: keyCode, shiftKey: action !== 'playpause', bubbles: true, cancelable: true
        }));
        setTimeout(report, 600);
        return;
      }
      report();

      function report() {
        var v2 = video();
        send({
          kind: 'control', action: action, ok: clicked, selector: pair ? pair[0] : '',
          reason: clicked ? '' : 'element not found', fallback: fallback,
          beforePaused: beforePaused, afterPaused: v2 ? v2.paused : null,
          titleChanged: title() !== beforeTitle
        });
      }
    }, action === 'playpause' ? 400 : 900);
  };

  window.__greatlyricTick();
  setInterval(window.__greatlyricTick, 500);
})();`

// domScanJS lists candidate player buttons so selectors are chosen from real
// evidence instead of guesses. It uses the token installed by probeJS.
const domScanJS = `(function () {
  var post = function (p) {
    try { window.webkit.messageHandlers.external.postMessage('greatlyric:' + window.__greatlyricToken + ':' + JSON.stringify(p)); } catch (e) {}
  };
  var out = [];
  var seen = [];
  var add = function (e) {
    if (!e || seen.indexOf(e) !== -1 || out.length >= 120) { return; }
    seen.push(e);
    out.push({
      tag: e.tagName,
      id: e.id || '',
      cls: (e.className || '').toString().slice(0, 100),
      label: e.getAttribute('aria-label') || '',
      title: e.getAttribute('title') || ''
    });
  };
  var bar = document.querySelector('ytmusic-player-bar');
  var roots = bar ? [bar] : [document];
  roots.forEach(function (root) {
    var els = root.querySelectorAll('button, tp-yt-paper-icon-button, yt-icon-button, [role="button"]');
    for (var i = 0; i < els.length; i++) { add(els[i]); }
  });
  // Also list anything whose id hints at transport controls, anywhere.
  var hinted = document.querySelectorAll('[id*="next"], [id*="previous"], [id*="play-pause"], [id*="pause"], [id*="shuffle"], [id*="repeat"]');
  for (var j = 0; j < hinted.length; j++) { add(hinted[j]); }
  post({ kind: 'dom', href: location.href, items: out, playerBar: !!bar });
})();`

// e5JS checks whether the untrusted page can reach Go bindings.
const e5JS = `(function () {
  var post = function (p) {
    try { window.webkit.messageHandlers.external.postMessage('greatlyric:' + window.__greatlyricToken + ':' + JSON.stringify(p)); } catch (e) {}
  };
  var out = { kind: 'e5' };
  try {
    out.hasWails = typeof window._wails;
    out.hasGo = typeof window.go;
    out.keys = window._wails ? Object.keys(window._wails) : [];
    out.href = location.href;
  } catch (e) { out.error = String(e); }
  post(out);
})();`
