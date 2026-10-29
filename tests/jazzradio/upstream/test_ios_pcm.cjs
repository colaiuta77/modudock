// 실제 MP3의 단일 PCM 출력·분석 동기와 iOS 재생 수명주기를 검증한다.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const http = require('node:http');
const { chromium } = require('C:/Users/JSH/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const fixture = fs.readFileSync(process.env.MP3_FIXTURE_PATH || path.join(__dirname, '../.jazzradio-ios-probe/radio-swiss-jazz-128k.mp3'));
const interval = Number(process.env.MP3_CHUNK_MS || 64) * 16;
const requests = [];
let failure = false, stalled = false, origin;
const stations = ['radio-swiss-jazz', 'jazz24', 'relaxingjazz'].map(id => ({ id, name: id, stream_url: `https://radio.test/${id}`, relay_url: `/data?stream=1&station=${id}` }));
const server = http.createServer((req, res) => {
  const url = new URL(req.url, origin);
  if (url.searchParams.has('stream')) {
    const record = { station: url.searchParams.get('station'), closed: false }; requests.push(record);
    if (failure === 'pending') { res.on('close', () => { record.closed = true; }); return; }
    if (failure === 'mime') { res.writeHead(200, { 'Content-Type': 'text/html' }); res.end('not audio'); record.closed = true; return; }
    if (failure) { res.writeHead(503); res.end(); record.closed = true; return; }
    res.writeHead(200, { 'Content-Type': 'audio/mpeg' });
    let offset = 0;
    const send = () => { if (stalled) return; res.write(fixture.subarray(offset, offset + 16384)); offset = (offset + 16384) % fixture.length; };
    send(); const timer = setInterval(send, interval);
    res.on('close', () => { record.closed = true; clearInterval(timer); }); return;
  }
  if (url.searchParams.has('decoder')) { res.setHeader('Content-Type', 'application/javascript; charset=utf-8'); res.end(fs.readFileSync(path.join(__dirname, 'vendor/mpg123-decoder.min.js'))); return; }
  if (url.pathname.includes('/api/')) { res.setHeader('Content-Type', 'application/json'); res.end(JSON.stringify({ success: true, version: 'test', stations })); return; }
  res.end('<html><head></head><body></body></html>');
});

(async () => {
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve)); origin = `http://127.0.0.1:${server.address().port}`;
  const browser = await chromium.launch({ channel: 'msedge', headless: true, args: ['--mute-audio'] });
  try {
    const page = await browser.newPage(); const errors = [], nativeRequests = [];
    let releaseDecoder;
    const decoderGate = new Promise(resolve => { releaseDecoder = resolve; });
    await page.route('**/*decoder=1', async route => { await decoderGate; await route.continue(); });
    page.on('pageerror', error => errors.push(error.message));
    await page.route('https://radio.test/**', route => { nativeRequests.push(route.request().url()); return route.abort(); });
    await page.goto(origin);
    const hasAudioSession = process.env.IOS_AUDIO_SESSION !== 'unsupported';
    await page.evaluate(supported => {
      Object.defineProperty(navigator, 'userAgent', { value: 'iPhone Safari' });
      Object.defineProperty(navigator, 'audioSession', { configurable: true, value: supported ? { type: 'auto', state: 'active' } : undefined });
      window.contextSessionTypes = [];
      window.contexts = []; window.sources = []; window.outputGains = [];
      const NativeContext = window.AudioContext;
      window.AudioContext = new Proxy(NativeContext, { construct(Target, args) {
        contextSessionTypes.push(navigator.audioSession?.type);
        const ctx = new Target(...args); contexts.push(ctx);
        const create = ctx.createBufferSource.bind(ctx);
        ctx.createBufferSource = () => {
          const source = create(), record = { source, context: ctx }; sources.push(record);
          const start = source.start.bind(source), stop = source.stop.bind(source);
          const connectSource = source.connect.bind(source);
          source.connect = destination => { record.gain = destination; return connectSource(destination); };
          source.start = (at, ...rest) => { record.at = at; record.buffer = source.buffer; record.loop = source.loop; return start(at, ...rest); };
          source.stop = at => { record.stopAt = at; return stop(at); };
          return source;
        };
        return ctx;
      } });
      const connect = AudioNode.prototype.connect;
      AudioNode.prototype.connect = function(destination, ...rest) {
        if (this instanceof GainNode && destination === this.context.destination) outputGains.push(this);
        return connect.call(this, destination, ...rest);
      };
    }, hasAudioSession);
    await page.addStyleTag({ content: fs.readFileSync(path.join(__dirname, 'style.css'), 'utf8') });
    await page.evaluate(html => { document.body.innerHTML = html; }, fs.readFileSync(path.join(__dirname, 'index.html'), 'utf8'));
    const code = fs.readFileSync(path.join(__dirname, 'script.js'), 'utf8');
    await page.addScriptTag({ content: code });
    await page.waitForFunction(() => !!window.__BookOasisJazzRadioPlayer);
    await page.evaluate(stations => window.__BookOasisJazzRadioPlayer.setStations(stations), stations);
    const diagnostic = () => page.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics());
    const live = () => page.waitForFunction(() => {
      const e = window.__BookOasisJazzRadioPlayer, d = e.getDiagnostics();
      return e.getState().playing && d.analysisStatus === 'live' && d.frequencyPeak > 0;
    }, null, { timeout: 10000 }).catch(async error => {
      console.log(await diagnostic(), await page.evaluate(() => ({ state: window.__BookOasisJazzRadioPlayer.getState(), contexts: contexts.map(c => [c.state, c.currentTime]), sources: sources.length })), errors);
      throw error;
    });
    await page.locator('#jazzradio-play').click();
    if (hasAudioSession) assert.equal(await page.evaluate(() => contextSessionTypes[0]), 'playback', 'iOS must select a music session before creating its AudioContext so the silent switch does not mute it');
    await page.waitForTimeout(200);
    assert.deepEqual(nativeRequests, [], 'iOS must use one relay stream, never a second native stream');
    await page.locator('#jazzradio-play').click();
    assert.equal(await page.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().waiting), false, 'the loading pause button must cancel a pending decoder startup');
    await page.locator('#jazzradio-play').click();
    releaseDecoder();
    await live();
    assert.equal(requests.length, 1, 'only the latest play may fetch audio when shared decoder loading finishes');
    assert.equal((await diagnostic()).playbackRoute, 'pcm');
    assert.equal((await diagnostic()).mediaAttached, false);
    assert(await page.evaluate(() => sources.some(s => !s.loop && s.buffer && outputGains.length)), 'decoded PCM must be scheduled to a real output gain');

    // 실제 음악 출력 경로에 분석기를 연결해 무음 분기가 아님을 확인한다.
    const audible = await page.evaluate(async () => {
      const gain = outputGains.at(-1), tap = gain.context.createAnalyser(); gain.connect(tap);
      const data = new Uint8Array(tap.fftSize);
      let span = 0;
      for (let i = 0; i < 12; i++) { await new Promise(r => setTimeout(r, 30)); tap.getByteTimeDomainData(data); span = Math.max(span, Math.max(...data) - Math.min(...data)); }
      gain.disconnect(tap); return span;
    });
    assert(audible > 4, 'actual music output must contain decoded audio, not a muted analysis branch');

    for (const station of stations) {
      await page.evaluate(id => window.__BookOasisJazzRadioPlayer.selectStation(id, true), station.id);
      await live();
      const observations = await page.evaluate(async () => {
        const rows = [], began = performance.now();
        while (performance.now() - began < 3200) {
          const e = window.__BookOasisJazzRadioPlayer, d = e.getDiagnostics();
          const source = sources.find(s => !s.loop && s.stopAt === undefined && s.at <= d.pcmAnalysisTime && s.at + s.buffer.duration > d.pcmAnalysisTime);
          let match = null;
          if (source) {
            const b = source.buffer, end = 1 + Math.floor((d.pcmAnalysisTime - source.at) * b.sampleRate);
            if (end >= 256 && end <= b.length) {
              const left = b.getChannelData(0), right = b.getChannelData(Math.min(1, b.numberOfChannels - 1));
              const values = Array.from({ length: 256 }, (_, i) => Math.max(0, Math.min(255, Math.floor(128 * (1 + (left[end - 256 + i] + right[end - 256 + i]) / 2)))));
              match = d.waveMin === Math.min(...values) && d.waveMax === Math.max(...values);
            }
          }
          rows.push({ live: d.analysisStatus === 'live', match, buffer: d.pcmBufferedMs });
          await new Promise(r => setTimeout(r, 25));
        }
        return rows;
      });
      assert(observations.filter(r => !r.live).length <= 1, `${station.id}: batch delivery must keep continuous audio and visuals`);
      const compared = observations.filter(r => r.match !== null);
      assert(compared.length > 40 && compared.every(r => r.match), `${station.id}: visualization must use exactly the PCM samples scheduled at its output timestamp`);
      assert(observations.every(r => r.buffer <= 2600));
      assert(await page.evaluate(() => {
        const gain = outputGains.at(-1), chunks = sources.filter(s => !s.loop && s.gain === gain);
        return chunks.length > 3 && chunks.slice(1).every((s, i) => Math.abs(s.at - chunks[i].at - chunks[i].buffer.duration) < 1e-8);
      }), `${station.id}: successive audio buffers must neither overlap nor have artificial gaps`);
      console.log(`PASS ${station.id}: ${compared.length} matching output/visual sample windows, continuous batch delivery`);
    }

    await page.locator('#jazzradio-control-disc').click();
    assert((await diagnostic()).noiseActive);
    await page.locator('#jazzradio-control-disc').click();
    assert.equal((await diagnostic()).noiseActive, false);
    assert.equal((await diagnostic()).contextState, 'running', 'LP off must preserve the shared music context');
    const count = requests.length;
    await page.evaluate(() => { document.querySelector('#jazzradio-app').hidden = true; window.__BookOasisJazzRadioPlayer.syncFloatVisibility(); });
    await page.addScriptTag({ content: code }); await live();
    assert.equal(requests.length, count, 'mini player/remount must share the same music connection');
    await page.locator('.jrfp-disc').click();
    await page.evaluate(() => {
      Object.defineProperty(document, 'hidden', { configurable: true, value: true }); document.dispatchEvent(new Event('visibilitychange'));
    });
    await page.waitForTimeout(1100);
    assert.equal(requests.length, count); assert(!requests.at(-1).closed, 'hiding the page must not explicitly stop PCM music');
    stalled = true; await page.waitForTimeout(3600);
    assert.equal(await page.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().playing), false);
    assert.equal((await diagnostic()).noiseActive, false, 'LP noise must stop with starved music even without visual animation frames');
    stalled = false;
    await page.waitForFunction(() => window.__BookOasisJazzRadioPlayer.getState().playing && window.__BookOasisJazzRadioPlayer.getDiagnostics().noiseActive);
    await page.evaluate(() => {
      Object.defineProperty(document, 'hidden', { configurable: true, value: false }); document.dispatchEvent(new Event('visibilitychange'));
    }); await live();
    await page.locator('.jrfp-disc').click();
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.pause());
    await page.waitForTimeout(100);
    assert(requests.every(r => r.closed));
    assert(await page.evaluate(() => sources.filter(s => !s.loop).every(s => s.stopAt !== undefined || s.at + s.buffer.duration < s.context.currentTime)), 'pause must stop every queued music source');
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.toggle()); await live();
    await page.evaluate(() => {
      const e = window.__BookOasisJazzRadioPlayer; e.selectStation('jazz24', true); e.selectStation('radio-swiss-jazz', true); e.pause();
    }); await page.waitForTimeout(300);
    assert(requests.every(r => r.closed));
    assert.equal(await page.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().playing), false);

    failure = true;
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.play());
    await page.waitForFunction(() => !!window.__BookOasisJazzRadioPlayer.getState().error);
    assert((await diagnostic()).pcmError.includes('503'));
    const failed = requests.length; await page.waitForTimeout(300); assert.equal(requests.length, failed, 'failure must not loop or start native audio');
    failure = false;
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.play()); await live();
    await page.evaluate(() => contexts.at(-1).suspend());
    await page.waitForTimeout(100);
    assert.equal(await page.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().playing), false);
    assert(requests.every(r => r.closed), 'OS context suspension must discard stale music and network state');
    await page.locator('.jrfp-play').click(); await live();
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.pause());
    failure = 'mime';
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.play());
    await page.waitForFunction(() => !!window.__BookOasisJazzRadioPlayer.getState().error);
    assert((await diagnostic()).pcmError.includes('오디오'));
    failure = 'pending';
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.play());
    await page.waitForFunction(() => window.__BookOasisJazzRadioPlayer.getState().error.includes('12초'), null, { timeout: 14000 });
    await page.waitForTimeout(100);
    assert(requests.every(r => r.closed), 'connection timeout must close the pending request');
    failure = false;
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.play()); await live();
    if (hasAudioSession) {
      assert.equal(await page.evaluate(() => navigator.audioSession.type), 'playback', 'pause, resume and channel changes must keep the music session');
      await page.evaluate(() => window.__BookOasisJazzRadioPlayer.stop());
      assert.equal(await page.evaluate(() => navigator.audioSession.type), 'auto', 'stop must restore the previous page audio session');
      await page.evaluate(() => window.__BookOasisJazzRadioPlayer.play()); await live();
      await page.evaluate(() => { navigator.audioSession.type = 'transient'; });
    }
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.destroy()); await page.waitForTimeout(100);
    if (hasAudioSession) assert.equal(await page.evaluate(() => navigator.audioSession.type), 'transient', 'destroy must preserve a session type changed by another component');
    assert(requests.every(r => r.closed));
    assert(await page.evaluate(() => contexts.every(ctx => ctx.state === 'closed')));
    if (hasAudioSession) {
      await page.evaluate(() => {
        Object.defineProperty(navigator.audioSession, 'type', { get: () => 'auto', set: () => { throw new DOMException('Session setting denied', 'NotSupportedError'); } });
      });
      await page.addScriptTag({ content: code });
      await page.evaluate(stations => { const e = window.__BookOasisJazzRadioPlayer; e.setStations(stations); e.play(); }, stations);
      await live();
      await page.evaluate(() => window.__BookOasisJazzRadioPlayer.destroy());
      await page.waitForTimeout(100);
      assert(requests.every(r => r.closed));
      assert(await page.evaluate(() => contexts.every(ctx => ctx.state === 'closed')), 'an unsupported session setting must not break playback or cleanup');
    }
    assert.deepEqual(errors, []); assert.deepEqual(nativeRequests, []);
    console.log('PASS: real single-stream PCM output, timestamp synchronization, buffering, pause/resume, station cancellation, LP, mini/remount/hidden, HTTP failure and cleanup');
  } finally { await browser.close(); await new Promise(resolve => server.close(resolve)); }
})().catch(error => { console.error(error); process.exitCode = 1; });
