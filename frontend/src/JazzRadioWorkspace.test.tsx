// 원본 라디오 엔진의 메뉴 이동과 사용자별 상태 및 종료를 검증한다.
import {act,cleanup,fireEvent,render,screen,waitFor} from "@testing-library/react";
import {afterEach,beforeEach,expect,it,vi} from "vitest";
import {readFileSync} from "node:fs";
import {JazzRadioWorkspace} from "./JazzRadioWorkspace";

// 실제 비트맵 검증은 원본 브라우저 suite가 담당하며 여기서는 수명주기만 검증한다.
const html=readFileSync("../third_party/jazzradio/index.html","utf8").replace(/data:image\/png;base64,[^"]+/g,"");
let enabled=true;
const stations=[{id:"jazz24",name:"Jazz24",stream_url:"https://radio.test/live",relay_url:"/api/v1/jazzradio/data?stream=1&station=jazz24",quality:"MP3",icon:"fa-solid fa-music"}];
beforeEach(()=>{
 enabled=true;localStorage.clear();
 vi.spyOn(HTMLMediaElement.prototype,"load").mockImplementation(()=>{});
 vi.spyOn(HTMLMediaElement.prototype,"pause").mockImplementation(function(this:HTMLMediaElement){Object.defineProperty(this,"paused",{configurable:true,value:true});this.dispatchEvent(new Event("pause"))});
 vi.spyOn(HTMLMediaElement.prototype,"play").mockImplementation(function(this:HTMLMediaElement){Object.defineProperty(this,"paused",{configurable:true,value:false});this.dispatchEvent(new Event("playing"));return Promise.resolve()});
 vi.spyOn(HTMLCanvasElement.prototype,"getContext").mockReturnValue({createRadialGradient:()=>({addColorStop(){}}),fillRect(){}} as unknown as CanvasRenderingContext2D);
 vi.stubGlobal("fetch",vi.fn(async(path:string)=> path.endsWith("/plugins/jazzradio")?Response.json({id:"jazzradio",state:enabled?"active":"disabled"}):path==="/jazzradio/index.html"?new Response(html):Response.json({success:true,version:"1.8.1",stations,count:1,now_playing:null})));
});
afterEach(()=>{cleanup();vi.restoreAllMocks();vi.unstubAllGlobals()});
it("메뉴 이동과 재진입은 동일 엔진을 유지하고 로그아웃은 오디오와 미니 플레이어를 제거한다",async()=>{
 const view=render(<JazzRadioWorkspace userId="alice" visible revision={0}/>);
 await screen.findAllByText("Jazz24");
 const audio=document.querySelector<HTMLAudioElement>("#jazzradio-global-audio")!;
 expect(audio).toBeTruthy();expect(audio.play).not.toHaveBeenCalled();
 view.rerender(<JazzRadioWorkspace userId="alice" visible={false} revision={0}/>);
 expect(document.querySelector("#jazzradio-global-audio")).toBe(audio);
 view.rerender(<JazzRadioWorkspace userId="alice" visible revision={1}/>);
 await waitFor(()=>expect(document.querySelectorAll("#jazzradio-global-audio")).toHaveLength(1));
 expect(document.querySelector("#jazzradio-global-audio")).toBe(audio);
 expect(document.querySelector<HTMLAnchorElement>("[data-jazzradio-pcm-link]")?.href).toContain("/api/v1/jazzradio/data?type=general&pcm_test=1");
 view.unmount();expect(document.querySelector("#jazzradio-global-audio")).toBeNull();expect(document.querySelector("#jazzradio-float-player")).toBeNull();
});
it("볼륨·모드는 사용자별로 저장하고 비활성화는 엔진을 종료한다",async()=>{
 const view=render(<JazzRadioWorkspace userId="alice" visible revision={0}/>);await screen.findAllByText("Jazz24");
 const volume=document.querySelector<HTMLInputElement>("#jazzradio-volume")!;fireEvent.input(volume,{target:{value:"31"}});
 expect(localStorage.getItem("modudock.jazzradio.alice.jazzradio.volume")).toBe("31");
 enabled=false;view.rerender(<JazzRadioWorkspace userId="alice" visible revision={1}/>);
 await waitFor(()=>expect(document.querySelector("#jazzradio-global-audio")).toBeNull());
 view.unmount();enabled=true;
 render(<JazzRadioWorkspace userId="bob" visible revision={0}/>);await screen.findAllByText("Jazz24");
 expect(document.querySelector<HTMLInputElement>("#jazzradio-volume")?.value).toBe("70");
});
it("초기 로딩이 취소되면 늦은 응답으로 플레이어를 부활시키지 않는다",async()=>{
 let respond!:(response:Response)=>void;
 vi.stubGlobal("fetch",(path:string)=>path.endsWith("/plugins/jazzradio")?Promise.resolve(Response.json({state:"active"})):new Promise<Response>(resolve=>{respond=resolve}));
 const view=render(<JazzRadioWorkspace userId="alice" visible revision={0}/>);
 await waitFor(()=>expect(respond).toBeTruthy());view.unmount();await act(async()=>respond(new Response(html)));
 expect(document.querySelector("#jazzradio-global-audio")).toBeNull();
});

it("iOS 디코더 로딩 중 로그아웃도 스크립트와 오디오 컨텍스트를 정리한다",async()=>{
 vi.spyOn(navigator,"userAgent","get").mockReturnValue("iPhone Safari");
 const contexts:AudioContextStub[]=[];
 class AudioContextStub extends EventTarget{
  state="running";currentTime=0;destination={};
  constructor(){super();contexts.push(this)}
  resume(){return Promise.resolve()}
  close(){this.state="closed";return Promise.resolve()}
  createGain(){return {connect(){},disconnect(){},gain:{value:0,cancelScheduledValues(){},setValueAtTime(){},linearRampToValueAtTime(){}}}}
 }
 vi.stubGlobal("AudioContext",AudioContextStub);
 const view=render(<JazzRadioWorkspace userId="alice" visible revision={0}/>);await screen.findAllByText("Jazz24");
 fireEvent.click(document.querySelector("#jazzradio-play")!);
 expect(document.querySelector('script[src*="decoder=1"]')).toBeTruthy();
 view.unmount();
 expect(document.querySelector('script[src*="decoder=1"]')).toBeNull();
 expect(contexts.every(context=>context.state==="closed")).toBe(true);
});
