// 배포 엔진을 원본 브라우저·FFT·PCM 회귀 테스트로 검증한다.
import {readFileSync,writeFileSync,mkdirSync,mkdtempSync,cpSync,readdirSync} from "node:fs";
import {spawnSync} from "node:child_process";
import {fileURLToPath} from "node:url";
import {resolve,join} from "node:path";
import assert from "node:assert/strict";
const root=fileURLToPath(new URL("../",import.meta.url));
const scratch=join(root,".tools");mkdirSync(scratch,{recursive:true});
const stage=mkdtempSync(join(scratch,"jazzradio-tests-"));
cpSync(join(root,"frontend/public/jazzradio"),stage,{recursive:true});
let source=readFileSync(join(stage,"script.js"),"utf8");
assert(source.includes("export default function mountJazzRadio(root, storageNamespace) {"));
source=source.replace("export default function mountJazzRadio(root, storageNamespace) {","(function () { const root = document.getElementById('jazzradio-app'); const storageNamespace = ''; ");
source=source.trimEnd().replace(/\}$/, "})();");
writeFileSync(join(stage,"script.js"),source);
const requested=process.argv.slice(2);
const tests=readdirSync(join(root,"tests/jazzradio/upstream")).filter(name=>name.endsWith(".cjs")&&(!requested.length||requested.includes(name)));
assert(tests.length,"no matching tests");
for(const name of tests){
 let test=readFileSync(join(root,"tests/jazzradio/upstream",name),"utf8").replaceAll("__BookOasisJazzRadioPlayer","__ModuDockJazzRadioPlayer").replaceAll("/api/media/dashboard/widgets/jazzradio/data","/api/v1/jazzradio/data").replaceAll("**/api/media/dashboard/**","**/api/v1/jazzradio/**");
 test=test.replace("require('C:/Users/JSH/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright')","require(process.env.PLAYWRIGHT_PATH || 'C:/Users/JSH/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/node_modules/playwright')");
 writeFileSync(join(stage,name),test);
 console.log(`Running ${name} against shipped engine`);
 const result=spawnSync(process.execPath,[join(stage,name)],{stdio:"inherit",timeout:180000,env:process.env});
 if(result.error)throw result.error;
 assert.equal(result.status,0,`${name} failed; evidence at ${stage}`);
}
console.log(`PASS ${tests.length} original regression suites. Evidence: ${stage}`);
