// 실제 MP3와 WASM 디코더로 PCM 진단 페이지의 분석값과 중단 동작을 검증한다.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require(process.env.PLAYWRIGHT_PATH || 'C:/Users/JSH/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright');
const fixture = fs.readFileSync(process.env.MP3_FIXTURE_PATH || path.join(__dirname, '../.jazzradio-ios-probe/radio-swiss-jazz-128k.mp3'));
(async () => {
  const browser = await chromium.launch({ headless:true,channel:'msedge',args:['--mute-audio'] });
  try {
    const page = await browser.newPage({viewport:{width:390,height:844}});
    const errors = [];
    page.on('pageerror', e => errors.push(e.message));
    await page.route('http://jazzradio.test/**', route => {
      const query = new URL(route.request().url()).searchParams;
      if (query.has('decoder')) return route.fulfill({contentType:'application/javascript; charset=utf-8',body:fs.readFileSync(path.join(__dirname,'vendor/mpg123-decoder.min.js'))});
      if (query.has('stream')) return route.fulfill({contentType:'audio/mpeg',body:fixture});
      return route.fulfill({contentType:'text/html; charset=utf-8',body:fs.readFileSync(path.join(__dirname,'pcm_probe.html'))});
    });
    await page.goto('http://jazzradio.test/api/media/dashboard/widgets/jazzradio/data?type=general&pcm_test=1');
    await page.locator('#start').click();
    await page.waitForFunction(() => document.getElementById('result').textContent.startsWith('실제 PCM 분석 확인'), {timeout:14000});
    const result = await page.locator('#result').textContent();
    assert(Number(result.match(/주파수 최대 (\d+)/)[1]) > 0);
    const wave = result.match(/파형 (\d+)~(\d+)/);
    assert(Number(wave[2])-Number(wave[1]) > 4);
    assert(await page.locator('#start').isEnabled());
    await page.locator('#start').click();
    await page.waitForTimeout(350);
    await page.locator('#stop').click();
    await page.waitForFunction(() => !document.getElementById('start').disabled);
    assert(await page.locator('#stop').isDisabled());
    assert(await page.evaluate(() => active === null), 'probe must release its active session');
    assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), 'probe must fit a phone viewport');
    assert.deepEqual(errors, []);
    console.log('PASS: real MP3/WASM/PCM analysis, bounded playback, restart, stop, cleanup and phone layout\n'+result);
  } finally { await browser.close(); }
})().catch(error => {console.error(error);process.exitCode=1;});
