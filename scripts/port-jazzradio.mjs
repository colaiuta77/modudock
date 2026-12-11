// 고정 원본을 보존하며 API·저장 키·아이콘만 ModuDock 실행 자산으로 변환한다.
import {readFileSync,writeFileSync,mkdirSync,cpSync} from "node:fs";
import {createRequire} from "node:module";
import assert from "node:assert/strict";
const source=new URL("../third_party/jazzradio/",import.meta.url);
const target=new URL("../frontend/public/jazzradio/",import.meta.url);
mkdirSync(target,{recursive:true});
const require=createRequire(new URL("../frontend/package.json",import.meta.url));
const React=require("react"),{renderToStaticMarkup}=require("react-dom/server"),icons=require("lucide-react");
let script=readFileSync(new URL("script.js",source),"utf8");
function replace(before,after){assert(script.includes(before),`Upstream anchor missing: ${before.slice(0,60)}`);script=script.replace(before,after)}
replace("(function () {","// 원본 Jazz Radio 오디오·Canvas·PCM 엔진을 ModuDock에 연결한다.\nexport default function mountJazzRadio(root, storageNamespace) {");
replace("  const root = document.getElementById('jazzradio-app');\n", "");
replace("__BookOasisJazzRadioPlayer","__ModuDockJazzRadioPlayer");
replace("/api/media/dashboard/widgets/jazzradio/data?type=general","/api/v1/jazzradio/data?type=general");
replace("window.localStorage.getItem(key)","window.localStorage.getItem(storageNamespace + key)");
replace("window.localStorage.setItem(key, String(value))","window.localStorage.setItem(storageNamespace + key, String(value))");
replace("    let decoderPromise = null;","    let decoderPromise = null;\n    let cancelDecoder = null;");
replace("        const script = document.createElement('script');","        const script = document.createElement('script');\n        let finished = false;\n        cancelDecoder = () => finish(new DOMException('Player disposed', 'AbortError'));");
replace("        function finish(error) {\n          window.clearTimeout(timeout);","        function finish(error) {\n          if (finished) return;\n          finished = true;\n          cancelDecoder = null;\n          script.onload = script.onerror = null;\n          window.clearTimeout(timeout);");
replace("      disposed = true;","      disposed = true;\n      if (cancelDecoder) cancelDecoder();");
replace("  function loadStations() {","  const mountRequest = new AbortController();\n  function loadStations() {");
replace("return fetch(DATA_URL, { credentials: 'same-origin', cache: 'no-store' })","return fetch(DATA_URL, { credentials: 'same-origin', cache: 'no-store', signal: mountRequest.signal })");
replace("        engine.setStations(data.stations, data.version);","        if (!mountRequest.signal.aborted) engine.setStations(data.stations, data.version);");
replace("        console.error('[jazzradio] station load failed:', error);","        if (mountRequest.signal.aborted) return;\n        console.error('[jazzradio] station load failed:', error);");
replace("BookOasis를 새로고침", "ModuDock을 새로고침");
replace("  loadStations();\n})();",`  loadStations();
  return {
    syncVisibility: () => engine.syncFloatVisibility(),
    destroy: () => {
      mountRequest.abort();
      if (root.__jazzradioDetach) root.__jazzradioDetach();
      engine.destroy();
      if (window[GLOBAL_KEY] === engine) delete window[GLOBAL_KEY];
    },
  };
}`);
writeFileSync(new URL("script.js",target),script);
for(const name of ["index.html","pcm_probe.html","LICENSE","vendor"]){cpSync(new URL(name,source),new URL(name,target),{recursive:true})}
let css="/* 원본 라디오 레이아웃과 Precision 테마·Lucide 아이콘을 연결한다. */\n"+readFileSync(new URL("style.css",source),"utf8");
css+=`\n.jazzradio-app{padding:0;color:var(--foreground);--text-primary:var(--foreground);--primary-color:var(--primary)}
.jazzradio-hero,.jazzradio-player,.jazzradio-card{background:var(--card);border-color:var(--border);box-shadow:var(--shadow-sm);border-radius:var(--radius)}
.jazzradio-hero{border-top:3px solid var(--primary)}
.jazzradio-card:hover,.jazzradio-card.active{background:var(--accent);border-color:var(--primary)}
.jazzradio-play{background:var(--primary);color:var(--primary-foreground)}
.jazzradio-hero-note,.jazzradio-card-icon{background:var(--muted);color:var(--foreground)}
.jazzradio-visualizer-label{color:#f4f4f5;opacity:.88}
.jazzradio-app .fa-solid,#jazzradio-float-player .fa-solid{display:inline-block;width:1em;height:1em;vertical-align:-.125em;background:currentColor;mask:var(--jazz-icon) center/contain no-repeat;-webkit-mask:var(--jazz-icon) center/contain no-repeat}
`;
const mapping={radio:"Radio",'mug-hot':"Coffee",'mountain-sun':"MountainSnow",music:"Music",play:"Play",pause:"Pause",'compact-disc':"Disc3",'volume-low':"Volume1",'volume-high':"Volume2",'wave-square':"AudioLines",'chevron-right':"ChevronRight",'chevron-left':"ChevronLeft",'up-down-left-right':"Move",xmark:"X",'circle-info':"Info",'rotate':"RotateCw",'arrows-rotate':"RefreshCw"};
mapping['headphones-simple']="Headphones";
for(const [name,icon]of Object.entries(mapping)){assert(icons[icon],icon);const svg=renderToStaticMarkup(React.createElement(icons[icon],{size:24,stroke:"black"}));css+=`.fa-${name}{--jazz-icon:url("data:image/svg+xml,${encodeURIComponent(svg)}")}\n`}
writeFileSync(new URL("style.css",target),css);
console.log("Jazz Radio 1.8.1 assets generated from pinned upstream; original source unchanged.");
