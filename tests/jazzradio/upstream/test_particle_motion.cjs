// 입자 이동의 화면 분포와 독립 방향 및 본문·미니 좌표 일치를 검증한다.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const source = fs.readFileSync(`${__dirname}/script.js`, 'utf8');
const init = source.slice(source.indexOf('const particles ='), source.indexOf('const particleSprites ='));
const draw = source.slice(source.indexOf('function drawParticles('), source.indexOf('function tubeLayout('));
let seed = 17;
const math = Object.create(Math);
math.random = () => ((seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0) / 4294967296);
const render = new Function('Math', `${init}
  const particleSprites = [0,1,2,3,4,5,6,7];
  let particleTime;
  ${draw}
  return (time, connected, width = 1200, height = 180, motion = time, energy = .3, pulse = 0) => {
    particleTime = time;
    particles.forEach(p => { p.motion = motion; p.energy = energy; p.pulse = pulse; });
    const points = [];
    points.sizes = [];
    const ctx = {save(){},restore(){},fillRect(){},beginPath(){},moveTo(){},lineTo(){},stroke(){},
      drawImage(sprite,x,y,w,h) { if (sprite !== 7) { points.push([(x+w/2)/width,(y+h/2)/height]); points.sizes.push(w); } }};
    drawParticles(ctx,width,height,1,null,false,true,connected);
    return points;
  };`)(math);
for (const connected of [true, false]) {
  const fixed = render(0, connected, 1200, 180, 0);
  const tilted = render(12, connected, 1200, 180, 0);
  for (const axis of [0, 1]) {
    const shifts = tilted.map((p, i) => Math.abs(p[axis] - fixed[i][axis]));
    assert(Math.max(...shifts) > .005 && Math.max(...shifts) < .12, 'both axes must rotate gently even with independent drift frozen');
  }
  const small = render(3, connected, 1200, 180, 0, .05);
  const big = render(3, connected, 1200, 180, 0, .8);
  const attack = render(3, connected, 1200, 180, 0, .8, .6);
  assert(big.sizes[0] > small.sizes[0] * 3.5, 'dot size must clearly respond to music');
  assert(attack.sizes[0] > big.sizes[0] * 1.15, 'audio attack must add a visible dot pulse');
  for (const time of [0, 17.45, 34.9, 70, 180, 600]) {
    const points = render(time, connected);
    for (const axis of [0, 1]) {
      const coords = points.map(p => p[axis]);
      assert(Math.max(...coords) - Math.min(...coords) > .8, 'particle field must not collapse along a shared rotation axis');
      assert(coords.every(Number.isFinite), 'positions must remain finite');
    }
    const mini = render(time, connected, 340, 80);
    mini.forEach((p, i) => p.forEach((v, axis) => assert(Math.abs(v - points[i][axis]) < 1e-10)));
  }
  const a = render(10, connected), b = render(11, connected);
  for (const axis of [0, 1]) {
    const positive = b.filter((p, i) => p[axis] > a[i][axis]).length;
    assert(positive > a.length * .2 && positive < a.length * .8, 'particles must move in independent directions');
  }
}
assert.notDeepEqual(render(10, true), render(10, false), 'modes must have distinct motion pacing');
console.log('PASS: independent particle motion, 10-minute spread, main/mini coordinates, distinct pacing');

const update = source.slice(source.indexOf('function updateParticles('), source.indexOf('function drawParticles('));
const simulate = new Function(`${init}
  ${update}
  return (level, fps = 60) => {
    particles.forEach(p => { p.motion = p.energy = p.pulse = 0; });
    const values = level === null ? null : new Uint8Array(128).fill(level);
    for (let frame = 0; frame < fps * 5; frame++) updateParticles(1 / fps, values, true);
    const moving = {...particles[0]};
    updateParticles(1, values, false);
    const paused = {...particles[0]};
    for (let frame = 0; frame < fps; frame++) updateParticles(1 / fps, null, true);
    return {moving, paused, released: {...particles[0]}};
  };`)();
const quiet = simulate(10), loud = simulate(220), missing = simulate(null);
assert(loud.moving.motion < 3, 'independent drift must remain subdued');
assert(loud.moving.motion > quiet.moving.motion * 4, 'music must drive motion, not just particle size');
assert(missing.moving.motion < quiet.moving.motion && missing.moving.energy === 0, 'missing analysis must not manufacture beats');
assert.deepEqual(loud.paused, loud.moving, 'paused particles must not advance');
assert(loud.released.energy < .01 && loud.released.pulse < .01, 'audio response must decay after silence');
assert(Math.abs(simulate(220, 30).moving.motion / simulate(220, 120).moving.motion - 1) < .05, 'motion must be frame-rate independent');
console.log('PASS: audio-driven speed, silence decay, no fake beats, pause and frame-rate independence');
