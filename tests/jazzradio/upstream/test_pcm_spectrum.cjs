// 실제 플레이어의 PCM FFT를 브라우저 오디오 분석기와 여러 입력 조건에서 비교한다.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require(process.env.PLAYWRIGHT_PATH || 'C:/Users/JSH/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const source = fs.readFileSync(path.join(__dirname, 'script.js'), 'utf8');
const start = source.indexOf('function createSpectrum256(');
assert(start >= 0, 'The player must expose its actual createSpectrum256 helper for PCM spectrum verification.');
const end = source.indexOf('function storageGet(', start);
assert(end > start, 'The player FFT helper must precede storageGet.');
const helper = source.slice(start, end);

(async () => {
  const browser = await chromium.launch({ headless: true, channel: 'msedge', args: ['--mute-audio'] });
  try {
    const page = await browser.newPage();
    await page.addScriptTag({ content: helper });
    const results = await page.evaluate(async () => {
      const results = [];
      for (const sampleRate of [44100, 48000]) {
        for (const smoothing of [0, .35]) {
          for (const fixture of ['silence', 'bin10', '440hz', 'mix']) {
            const context = new OfflineAudioContext(1, sampleRate, sampleRate);
            const analyser = context.createAnalyser();
            analyser.fftSize = 256;
            analyser.minDecibels = -90;
            analyser.maxDecibels = -15;
            analyser.smoothingTimeConstant = smoothing;
            const buffer = context.createBuffer(1, sampleRate, sampleRate);
            const samples = buffer.getChannelData(0);
            for (let i = 0; i < samples.length; i++) {
              const time = i / sampleRate;
              if (fixture === 'bin10') samples[i] = .1 * Math.sin(2 * Math.PI * 10 * sampleRate / 256 * time);
              if (fixture === '440hz') samples[i] = .1 * Math.sin(2 * Math.PI * 440 * time);
              if (fixture === 'mix') samples[i] = .05 * Math.sin(2 * Math.PI * 440 * time) + .03 * Math.cos(2 * Math.PI * 1200 * time) + .02 * Math.sin(2 * Math.PI * 5000 * time);
            }
            const player = context.createBufferSource();
            player.buffer = buffer;
            player.connect(analyser);
            analyser.connect(context.destination);
            player.start();
            const suspended = context.suspend(.5);
            const rendering = context.startRendering();
            await suspended;
            const wave = new Float32Array(256);
            const expected = new Uint8Array(128);
            const actual = new Uint8Array(128);
            analyser.getFloatTimeDomainData(wave);
            analyser.getByteFrequencyData(expected);
            createSpectrum256()(wave, actual, smoothing);
            const differences = [...expected].map((value, i) => Math.abs(value - actual[i]));
            results.push({
              sampleRate, smoothing, fixture,
              maximumByteError: Math.max(...differences),
              nativePeak: Math.max(...expected), actualPeak: Math.max(...actual),
              peakBin: actual.indexOf(Math.max(...actual)),
            });
            await context.resume();
            await rendering;
          }
        }
      }
      return results;
    });
    assert.equal(results.length, 16);
    for (const result of results) {
      assert(result.maximumByteError <= 1, `Software FFT must match AnalyserNode bytes: ${JSON.stringify(result)}`);
      if (result.fixture === 'silence') assert.equal(result.actualPeak, 0, 'Silent PCM must produce an empty spectrum.');
      if (result.fixture === 'bin10') assert.equal(result.peakBin, 10, 'A coherent sine must retain its frequency bin.');
      if (result.fixture !== 'silence') assert(result.actualPeak > 0, 'Non-silent PCM must produce a measurable spectrum.');
    }
    console.log(`PASS: actual player FFT matches AnalyserNode across ${results.length} fixtures; maximum byte error ${Math.max(...results.map(result => result.maximumByteError))}`);
  } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exitCode = 1; });
