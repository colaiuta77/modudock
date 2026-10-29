// 밝은 테마와 어두운 테마에서 시각화 모드 라벨의 실제 브라우저 대비를 검증한다.
import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {createRequire} from "node:module";
const require=createRequire(import.meta.url);
const {chromium}=require(process.env.PLAYWRIGHT_PATH || "C:/Users/JSH/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright");
const browser=await chromium.launch({headless:true,channel:"msedge"});
try {
 const page=await browser.newPage();
 await page.setContent('<div class="jazzradio-app"><div class="jazzradio-visualizer"><button class="jazzradio-visualizer-label jazzradio-visualizer-mode">Live Spectrum</button></div></div>');
 await page.addStyleTag({content:readFileSync(new URL("../frontend/public/jazzradio/style.css",import.meta.url),"utf8")});
 const luminance=rgb=>rgb.map(v=>v/255).map(v=>v<=.04045?v/12.92:((v+.055)/1.055)**2.4).reduce((sum,v,i)=>sum+v*[.2126,.7152,.0722][i],0);
 for(const foreground of ["#171717","#fafafa"]){
  await page.locator(".jazzradio-app").evaluate((el,color)=>el.style.setProperty("--foreground",color),foreground);
  const {rgb,opacity}=await page.locator(".jazzradio-visualizer-label").evaluate(el=>{const style=getComputedStyle(el);return {rgb:style.color.match(/[\d.]+/g).slice(0,3).map(Number),opacity:Number(style.opacity)}});
  // 캔버스 상단의 밝은 테마 합성 배경과 원본 tube·particle 배경이다.
  for(const background of [[59,60,67],[21,18,27],[0,0,0]]){
   const ink=rgb.map((v,i)=>v*opacity+background[i]*(1-opacity));
   const a=luminance(ink),b=luminance(background),ratio=(Math.max(a,b)+.05)/(Math.min(a,b)+.05);
   assert(ratio>=4.5,`Mode label contrast ${ratio.toFixed(2)}:1 below 4.5:1 for ${foreground} on ${background}`);
  }
 }
 console.log("PASS mode label contrast >= 4.5:1 in both themes and three visualizer backgrounds.");
} finally {await browser.close()}
