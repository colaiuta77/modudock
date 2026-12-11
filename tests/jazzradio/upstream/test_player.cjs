// 브라우저에서 실제 플러그인의 오디오 그래프와 수명주기를 검증한다.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require(process.env.PLAYWRIGHT_PATH || 'C:/Users/JSH/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');

(async () => {
  const browser = await chromium.launch({ headless: true, channel: 'msedge', args: ['--mute-audio'] });
  try {
    const page = await browser.newPage();
    const errors = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.route('**/api/media/dashboard/**', route => route.fulfill({ json: { success: true, stations: [{id:'test',name:'Test',stream_url:'https://radio.test/live', quality:'MP3'}], now_playing: null } }));
    await page.route('https://radio.test/**', route => route.fulfill({ status: 204 }));
    await page.goto('about:blank');
    await page.setContent('<html><head><style>body{margin:0;background:#10111b;font-family:Arial,sans-serif}*{box-sizing:border-box}</style></head><body></body></html>');
    await page.evaluate(() => {
      window.audioSessionReads = 0;
      Object.defineProperty(navigator, 'audioSession', { get() { window.audioSessionReads++; return { type: 'auto' }; } });
      const connections = window.connections = [];
      class AudioNode {
        constructor(kind) { this.kind = kind; this.frequencyBinCount = 128; this.fftSize = 256; }
        connect(other) { connections.push([this.kind, other.kind]); }
        disconnect() {}
        getByteFrequencyData(a) { a.fill(window.analysisSilent ? 0 : (window.analysisLevel ?? 130)); }
        getByteTimeDomainData(a) { a.forEach((_,i) => { a[i] = 128 + (window.analysisSilent ? 0 : Math.round(Math.sin(i) * 40)); }); }
      }
      window.AudioContext = class {
        constructor() { this.state = 'running'; this.destination = new AudioNode('destination'); }
        createMediaElementSource() { return new AudioNode('source'); }
        createAnalyser() { return new AudioNode('analyser'); }
        createChannelSplitter() { return new AudioNode('splitter'); }
        createChannelMerger() { return new AudioNode('merger'); }
        resume() { this.state = 'running'; return Promise.resolve(); }
        close() { this.state = 'closed'; return Promise.resolve(); }
        addEventListener() {}
        removeEventListener() {}
      };
      HTMLMediaElement.prototype.load = function () {};
      HTMLMediaElement.prototype.play = function () {
        Object.defineProperty(this, 'paused', { configurable: true, value: false });
        Object.defineProperty(this, 'readyState', { configurable: true, value: 4 });
        this.dispatchEvent(new Event('playing'));
        return Promise.resolve();
      };
      HTMLMediaElement.prototype.pause = function () {
        Object.defineProperty(this, 'paused', { configurable: true, value: true });
        this.dispatchEvent(new Event('pause'));
      };
      window.frameCount = 0;
      const raf = window.requestAnimationFrame.bind(window);
      window.requestAnimationFrame = callback => raf(time => { window.frameCount++; callback(time); });
      const canvasAPI = CanvasRenderingContext2D.prototype;
      for (const method of ['clearRect','drawImage','stroke']) {
        const original = canvasAPI[method];
        canvasAPI[method] = function (...args) {
          if (this.canvas.id === 'jazzradio-equalizer') {
            if (method === 'clearRect') window.particleProbe = { sizes: [], greenLinks: 0 };
            if (method === 'drawImage') window.particleProbe.sizes.push(args[3]);
            if (method === 'stroke' && /113,\s*229,\s*119/.test(this.strokeStyle)) window.particleProbe.greenLinks++;
          }
          return original.apply(this, args);
        };
      }
    });
    await page.addStyleTag({content: fs.readFileSync(path.join(__dirname,'style.css'),'utf8')});
    await page.evaluate(html => { document.body.innerHTML = html; }, fs.readFileSync(path.join(__dirname,'index.html'),'utf8'));
    await page.evaluate(source => new Function('pluginId','container',source)('jazzradio', document.body), fs.readFileSync(path.join(__dirname,'script.js'),'utf8'));
    await page.evaluate(() => {
      const e = window.__BookOasisJazzRadioPlayer;
      e.setStations([{id:'test',name:'Test',stream_url:'https://radio.test/live',quality:'MP3'}]);
      e.setVisualizerMode('tube');
    });
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.play());
    for (const width of [1280, 390]) {
      await page.setViewportSize({width,height:900});
      const sizes = [];
      for (const mode of ['spectrum','mirror','line','wave','tube','ribbon','constellation','particle']) {
        await page.evaluate(mode => window.__BookOasisJazzRadioPlayer.setVisualizerMode(mode), mode);
        await page.waitForTimeout(40);
        assert.equal(await page.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().visualizerMode), mode);
        sizes.push(await page.locator('.jazzradio-visualizer').evaluate(el => el.getBoundingClientRect().height));
      }
      assert(Math.max(...sizes) - Math.min(...sizes) < 1, 'main visualizer height must stay constant');
      const mainSizes = await page.evaluate(() => ['#jazzradio-control-disc','#jazzradio-play'].map(s => {
        const r = document.querySelector(s).getBoundingClientRect(); return [r.width,r.height];
      }));
      assert.deepEqual(mainSizes[0],mainSizes[1], 'main record and transport sizes must match');
      await page.evaluate(() => { document.querySelector('#jazzradio-app').hidden = true; });
      await page.waitForTimeout(800);
      const floatHeights = [];
      for (const mode of ['spectrum','tube','ribbon','constellation','particle']) {
        await page.evaluate(mode => window.__BookOasisJazzRadioPlayer.setVisualizerMode(mode), mode);
        floatHeights.push(await page.locator('#jazzradio-float-player').evaluate(el => el.getBoundingClientRect().height));
      }
      assert(Math.max(...floatHeights) - Math.min(...floatHeights) < 1, 'mini player height must stay constant');
      const floatSizes = await page.evaluate(() => ['.jrfp-disc','.jrfp-play'].map(s => {
        const r = document.querySelector(s).getBoundingClientRect(); return [r.width,r.height];
      }));
      assert.deepEqual(floatSizes[0],floatSizes[1], 'mini record and transport sizes must match');
      await page.evaluate(() => { document.querySelector('#jazzradio-app').hidden = false; });
    }
    await page.setViewportSize({width:1280,height:900});
    for (const mode of ['constellation','particle']) {
      await page.evaluate(mode => {
        window.analysisLevel = 10;
        window.__BookOasisJazzRadioPlayer.setVisualizerMode(mode);
      }, mode);
      await page.waitForTimeout(250);
      const quiet = await page.evaluate(() => ({
        sizes: particleProbe.sizes,
        links: particleProbe.greenLinks,
        image: document.querySelector('#jazzradio-equalizer').toDataURL(),
      }));
      assert(quiet.sizes.length >= 80, `${mode} must draw a dense particle field`);
      if (mode === 'constellation') assert(quiet.links > quiet.sizes.length, 'constellation must draw a dense green mesh');
      else assert.equal(quiet.links, 0, 'Particle Dance must have no connection lines');
      await page.evaluate(() => { window.analysisLevel = 220; });
      await page.waitForTimeout(600);
      const loud = await page.evaluate(() => ({sizes: particleProbe.sizes, image: document.querySelector('#jazzradio-equalizer').toDataURL()}));
      const average = sizes => sizes.reduce((a,b) => a + b, 0) / sizes.length;
      assert(average(loud.sizes) > average(quiet.sizes) * 1.5, `${mode} particle sizes must respond to audio`);
      assert.notEqual(loud.image, quiet.image, `${mode} must animate while playing`);
      await page.evaluate(() => window.__BookOasisJazzRadioPlayer.pause());
      await page.waitForTimeout(150);
      const stopped = await page.locator('#jazzradio-equalizer').evaluate(el => el.toDataURL());
      await page.waitForTimeout(120);
      assert.equal(await page.locator('#jazzradio-equalizer').evaluate(el => el.toDataURL()), stopped, `${mode} must freeze when paused`);
      await page.evaluate(() => window.__BookOasisJazzRadioPlayer.play());
    }
    await page.evaluate(() => { window.analysisLevel = 130; });
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.setVisualizerMode('tube'));
    assert(await page.evaluate(() => connections.some(([a,b]) => a === 'analyser' && b === 'destination') || connections.some(([a,b]) => a === 'merger' && b === 'destination')), 'analysis graph must reach audible output');
    await page.waitForTimeout(150);
    const litLed = await page.evaluate(() => {
      const c = document.querySelector('#jazzradio-equalizer');
      return Array.from(c.getContext('2d').getImageData(Math.round(c.width/2), Math.round((c.height - 396*Math.min(c.width/2004,c.height/396))/2 + 157*Math.min(c.width/2004,c.height/396)), 1, 1).data).slice(0,3).reduce((a,b)=>a+b,0);
    });
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.stop());
    await page.waitForTimeout(150);
    const darkLed = await page.evaluate(() => {
      const c = document.querySelector('#jazzradio-equalizer');
      return Array.from(c.getContext('2d').getImageData(Math.round(c.width/2), Math.round((c.height - 396*Math.min(c.width/2004,c.height/396))/2 + 157*Math.min(c.width/2004,c.height/396)), 1, 1).data).slice(0,3).reduce((a,b)=>a+b,0);
    });
    assert(litLed > darkLed + 100, 'stereo LED must visibly go dark when stopped');
    await page.locator('.jazzradio-visualizer').screenshot({path:path.join(__dirname,'preview-stopped.png')});
    const before = await page.evaluate(() => frameCount);
    await page.waitForTimeout(150);
    assert.equal(await page.evaluate(() => frameCount), before, 'stopped player must not animate');
    assert.equal(await page.locator('[data-jazzradio-power]').first().getAttribute('aria-pressed'), 'false');
    await page.locator('[data-jazzradio-power]').first().click();
    await page.waitForTimeout(100);
    assert.equal(await page.locator('[data-jazzradio-power]').first().getAttribute('aria-pressed'), 'true');
    await page.setViewportSize({width:1280,height:900});
    await page.screenshot({path:path.join(__dirname,'preview-desktop.png'),fullPage:true});
    await page.locator('.jazzradio-visualizer').screenshot({path:path.join(__dirname,'preview-vu.png')});
    for (const mode of ['mirror','ribbon','constellation','particle']) {
      await page.evaluate(mode => window.__BookOasisJazzRadioPlayer.setVisualizerMode(mode),mode);
      await page.waitForTimeout(100);
      await page.locator('.jazzradio-visualizer').screenshot({path:path.join(__dirname,`preview-${mode}.png`)});
    }
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.setVisualizerMode('tube'));
    await page.evaluate(() => { document.querySelector('#jazzradio-app').hidden = true; });
    await page.waitForTimeout(850);
    assert(await page.locator('#jazzradio-float-player').isVisible());
    assert.equal(await page.locator('.jrfp-mode').count(), 0);
    await page.locator('.jrfp-viz').focus();
    await page.keyboard.press('Enter');
    assert.equal(await page.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().visualizerMode), 'ribbon');
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.setVisualizerMode('tube'));
    await page.locator('#jazzradio-float-player').screenshot({path:path.join(__dirname,'preview-float.png')});
    await page.locator('#jazzradio-float-player [data-jazzradio-power]').click();
    await page.waitForTimeout(150);
    assert.equal(await page.locator('#jazzradio-float-player [data-jazzradio-power]').getAttribute('aria-pressed'), 'false');
    for (const mode of ['constellation','particle']) {
      await page.evaluate(mode => {
        window.__BookOasisJazzRadioPlayer.setVisualizerMode(mode);
        window.__BookOasisJazzRadioPlayer.play();
      }, mode);
      await page.waitForTimeout(150);
      await page.locator('#jazzradio-float-player').screenshot({path:path.join(__dirname,`preview-${mode}-mini.png`)});
    }
    await page.evaluate(() => { document.querySelector('#jazzradio-app').hidden = false; });
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.setVisualizerMode('tube'));
    assert(await page.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().playing));
    await page.setViewportSize({width:390,height:844});
    await page.screenshot({path:path.join(__dirname,'preview-mobile.png'),fullPage:true});
    assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'no horizontal overflow');
    for (const mode of ['spectrum','mirror','line','wave','tube','ribbon','constellation','particle']) {
      await page.evaluate(mode => window.__BookOasisJazzRadioPlayer.setVisualizerMode(mode), mode);
      await page.waitForTimeout(50);
      const size = await page.locator('#jazzradio-equalizer').boundingBox();
      assert(size.width > 0 && size.height > 0, `${mode} canvas must be visible`);
      if (mode === 'constellation' || mode === 'particle') {
        await page.locator('.jazzradio-visualizer').screenshot({path:path.join(__dirname,`preview-${mode}-mobile.png`)});
      }
    }
    await page.evaluate(() => { window.analysisSilent = true; });
    await page.waitForFunction(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().analysisStatus === 'unavailable');
    const diagnosticPanel = page.locator('[data-jazzradio-diagnostics]');
    assert.equal(await diagnosticPanel.count(), 1, 'diagnostics must have one expandable panel');
    assert(await diagnosticPanel.locator('summary').isVisible());
    assert.equal(await diagnosticPanel.getAttribute('open'), null, 'diagnostics must default to collapsed');
    assert(!(await page.locator('[data-jazzradio-analysis-note]').isVisible()), 'versions and sample values must be hidden until expanded');
    assert(!(await page.locator('.jazzradio-footnote').isVisible()), 'diagnostic explanations must also start hidden');
    assert(await diagnosticPanel.evaluate(el => el === document.querySelector('#jazzradio-app').lastElementChild), 'diagnostics must stay at the bottom');
    await diagnosticPanel.locator('summary').click();
    assert(await page.locator('[data-jazzradio-analysis-note]').isVisible());
    assert(await page.locator('.jazzradio-footnote').isVisible());
    assert((await page.locator('[data-jazzradio-analysis-note]').textContent()).includes('앱 1.8.1'), 'expanded diagnostics must include the app version on desktop too');
    assert.equal(await page.evaluate(() => window.audioSessionReads), 0, 'desktop playback and diagnostics must not access the iOS audio session');
    await page.evaluate(() => { window.__BookOasisJazzRadioPlayer.setVisualizerMode('constellation'); window.__BookOasisJazzRadioPlayer.setVisualizerMode('particle'); });
    assert.equal(await diagnosticPanel.getAttribute('open'), '', 'rendering must preserve the user-expanded state');
    await diagnosticPanel.locator('summary').press('Enter');
    assert(!(await page.locator('[data-jazzradio-analysis-note]').isVisible()), 'the native summary keyboard action must collapse diagnostics');
    assert(await page.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().vuLeft < .01), 'no invented VU motion when Safari supplies no samples');
    const fallbackImage = await page.locator('#jazzradio-equalizer').evaluate(el => el.toDataURL());
    await page.waitForTimeout(120);
    assert.notEqual(await page.locator('#jazzradio-equalizer').evaluate(el => el.toDataURL()), fallbackImage, 'particles must retain fallback animation with no analysis signal');
    const originalAudio = await page.evaluate(() => { window.remountAudio = window.__BookOasisJazzRadioPlayer.audio; return true; });
    assert(originalAudio);
    await page.evaluate(html => { document.querySelector('#jazzradio-app').outerHTML = html; }, fs.readFileSync(path.join(__dirname,'index.html'),'utf8'));
    await page.evaluate(source => new Function('pluginId','container',source)('jazzradio', document.body), fs.readFileSync(path.join(__dirname,'script.js'),'utf8'));
    assert(await page.evaluate(() => window.remountAudio === window.__BookOasisJazzRadioPlayer.audio), 'core view remount must retain the audio engine');
    assert.equal(await page.locator('[data-jazzradio-visualizer-mode-label]').textContent(), 'PARTICLE DANCE');
    await page.evaluate(() => window.__BookOasisJazzRadioPlayer.destroy());
    await page.waitForTimeout(100);
    const destroyed = await page.evaluate(() => frameCount);
    await page.waitForTimeout(100);
    assert.equal(await page.evaluate(() => frameCount), destroyed);
    assert.equal(await page.locator('#jazzradio-global-audio').count(), 0);
    assert.deepEqual(errors, []);
    // Real browser decoding and channel separation, without the AudioContext stub above.
    const real = await browser.newPage();
    const wav = Buffer.alloc(44 + 48000 * 4 * 3);
    wav.write('RIFF'); wav.writeUInt32LE(wav.length - 8, 4); wav.write('WAVEfmt ', 8);
    wav.writeUInt32LE(16,16); wav.writeUInt16LE(1,20); wav.writeUInt16LE(2,22);
    wav.writeUInt32LE(48000,24); wav.writeUInt32LE(192000,28); wav.writeUInt16LE(4,32); wav.writeUInt16LE(16,34);
    wav.write('data',36); wav.writeUInt32LE(wav.length - 44,40);
    for (let i = 0; i < 48000 * 3; i++) {
      wav.writeInt16LE(Math.round(Math.sin(i * 2 * Math.PI * 440 / 48000) * 14000),44+i*4);
      wav.writeInt16LE(Math.round(Math.sin(i * 2 * Math.PI * 220 / 48000) * 1400),46+i*4);
    }
    await real.route('http://jazzradio.test/**', route => route.fulfill({contentType:'text/html',body:'<!doctype html><html><body></body></html>'}));
    await real.goto('http://jazzradio.test/');
    await real.setContent(fs.readFileSync(path.join(__dirname,'index.html'),'utf8'));
    await real.addStyleTag({content: fs.readFileSync(path.join(__dirname,'style.css'),'utf8')});
    await real.addStyleTag({content:'body{background:#10111b;margin:0;font-family:Arial,sans-serif}*{box-sizing:border-box}'});
    await real.addScriptTag({content: fs.readFileSync(path.join(__dirname,'script.js'),'utf8')});
    await real.evaluate(src => {
      const e = window.__BookOasisJazzRadioPlayer;
      e.setStations([{id:'stereo',name:'Stereo test',stream_url:src,quality:'PCM'}]);
      e.setVisualizerMode('tube');
      e.audio.loop = true;
    },'data:audio/wav;base64,'+wav.toString('base64'));
    await real.locator('[data-jazzradio-power]').first().click();
    await real.waitForFunction(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().analysisStatus === 'live');
    await real.waitForTimeout(250);
    const diagnostics = await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics());
    assert(diagnostics.vuLeft > diagnostics.vuRight + .15, 'VU needles must reflect actual independent stereo levels');
    await real.locator('#jazzradio-control-disc').click();
    await real.waitForFunction(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().noiseActive);
    await real.waitForTimeout(200);
    const lowGain = await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().noiseGain);
    assert.equal(await real.locator('#jazzradio-control-disc').getAttribute('aria-pressed'), 'true');
    await real.locator('#jazzradio-noise-level').fill('65');
    assert.equal(await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().noiseLevel),65);
    await real.waitForTimeout(200);
    assert(await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().noiseGain) > lowGain);
    assert.equal(await real.evaluate(() => localStorage.getItem('jazzradio.noise.level')), '65');
    await real.screenshot({path:path.join(__dirname,'preview-noise.png'),fullPage:true});
    await real.evaluate(() => window.__BookOasisJazzRadioPlayer.audio.dispatchEvent(new Event('waiting')));
    assert.equal(await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().noiseActive),false);
    await real.evaluate(() => window.__BookOasisJazzRadioPlayer.audio.dispatchEvent(new Event('playing')));
    await real.evaluate(() => window.__BookOasisJazzRadioPlayer.pause());
    assert.equal(await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().noiseActive),false);
    await real.locator('#jazzradio-play').click();
    await real.waitForFunction(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().noiseActive);
    await real.evaluate(() => window.__BookOasisJazzRadioPlayer.setVolume(0));
    assert.equal(await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().noiseActive),false);
    await real.evaluate(() => window.__BookOasisJazzRadioPlayer.setVolume(70));
    await real.evaluate(() => { document.querySelector('#jazzradio-app').hidden = true; });
    await real.waitForTimeout(850);
    await real.locator('.jrfp-disc').click();
    assert.equal(await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().noiseEnabled),false);
    await real.locator('.jrfp-disc').click();
    await real.locator('#jazzradio-float-player').screenshot({path:path.join(__dirname,'preview-noise-mini.png')});
    await real.locator('.jrfp-disc').click();
    await real.evaluate(() => { document.querySelector('#jazzradio-app').hidden = false; });
    await real.locator('#jazzradio-control-disc').click();
    await real.waitForTimeout(6000);
    await real.locator('#jazzradio-noise-level').fill('65');
    await real.waitForTimeout(4500);
    assert(await real.locator('.jazzradio-noise').isVisible(), 'adjustment must restart the 10-second timeout');
    await real.waitForTimeout(5700);
    assert(await real.locator('.jazzradio-noise').isHidden(), 'main slider must auto-hide');
    assert(await real.locator('.jrfp-noise').evaluate(el => el.hidden), 'mini slider must auto-hide too');
    assert(await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().noiseActive), 'hiding controls must not stop the noise');
    await real.locator('#jazzradio-control-disc').click();
    await real.locator('#jazzradio-control-disc').click();
    assert(await real.locator('.jazzradio-noise').isVisible(), 'enabling noise must show controls again');
    await real.locator('#jazzradio-control-disc').click();
    const mono = Buffer.from(wav);
    mono.writeUInt16LE(1,22); mono.writeUInt32LE(96000,28); mono.writeUInt16LE(2,32);
    await real.evaluate(src => {
      const e = window.__BookOasisJazzRadioPlayer;
      e.setStations([{id:'mono',name:'Mono test',stream_url:src,quality:'PCM'}]);
      e.selectStation('mono',true);
    },'data:audio/wav;base64,'+mono.toString('base64'));
    await real.waitForTimeout(400);
    const monoLevels = await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics());
    assert(monoLevels.vuLeft > .1 && Math.abs(monoLevels.vuLeft - monoLevels.vuRight) < .05, 'mono must reach both channels');
    await real.evaluate(() => window.__BookOasisJazzRadioPlayer.stop());
    await real.waitForTimeout(100);
    assert.equal(await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getDiagnostics().vuLeft), 0);
    await real.evaluate(() => window.__BookOasisJazzRadioPlayer.destroy());
    await real.addScriptTag({content:fs.readFileSync(path.join(__dirname,'script.js'),'utf8')});
    assert.equal(await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().noiseLevel),65);
    assert.equal(await real.evaluate(() => window.__BookOasisJazzRadioPlayer.getState().noiseEnabled),false);
    console.log('PASS: 8 modes, particle audio response/mesh/fallback/pause/remount, responsive main/mini, LP noise and stereo/mono lifecycle');
  } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exitCode = 1; });
