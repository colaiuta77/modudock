// 메뉴 이동 중 라디오를 유지하고 로그아웃·비활성화 시 모든 자원을 해제한다.
import {useEffect,useRef,useState} from "react";
import {request,type Plugin} from "./api";
import {ErrorBox} from "./common";
import type mountJazzRadio from "../public/jazzradio/script.js";
import "../public/jazzradio/style.css";

export function JazzRadioWorkspace({userId,visible,revision}:{userId:string;visible:boolean;revision:number}){
 const host=useRef<HTMLDivElement>(null),player=useRef<ReturnType<typeof mountJazzRadio>|null>(null);
 const [opened,setOpened]=useState(visible),[enabled,setEnabled]=useState(false),[error,setError]=useState("");
 useEffect(()=>{if(visible)setOpened(true)},[visible]);
 useEffect(()=>{
  if(!opened)return;
  const controller=new AbortController();
  request<Plugin>("/plugins/jazzradio",{signal:controller.signal}).then(plugin=>{if(!controller.signal.aborted){setEnabled(plugin.state==="active");setError(plugin.state==="active"?"":"Jazz Radio 플러그인이 비활성화되어 있습니다.")}}).catch(()=>{if(!controller.signal.aborted){setEnabled(false);setError("Jazz Radio 플러그인을 확인할 수 없습니다.")}});
  return ()=>controller.abort();
 },[opened,revision,userId]);
 useEffect(()=>{
  if(!enabled||!host.current)return;
  const controller=new AbortController(),element=host.current;
  fetch("/jazzradio/index.html",{credentials:"same-origin",signal:controller.signal}).then(response=>{if(!response.ok)throw new Error("플레이어를 불러올 수 없습니다.");return response.text()}).then(async html=>{
   const {default:mountJazzRadio}=await import("../public/jazzradio/script.js");
   if(controller.signal.aborted)return;
   element.innerHTML=html;
   player.current=mountJazzRadio(element.querySelector<HTMLElement>("#jazzradio-app")!,`modudock.jazzradio.${encodeURIComponent(userId)}.`);
  }).catch(()=>{if(!controller.signal.aborted)setError("플레이어를 불러올 수 없습니다. 새로고침해 주세요.")});
  return ()=>{controller.abort();player.current?.destroy();player.current=null;element.replaceChildren()};
 },[enabled,userId]);
 useEffect(()=>{player.current?.syncVisibility()},[visible]);
 return <section hidden={!visible} aria-label="Jazz Radio 작업 공간"><ErrorBox message={error}/><div ref={host}/>{visible&&<p className="muted small">Jazz Radio v1.8.1 · <a href="/jazzradio/SOURCE.md" target="_blank" rel="noreferrer">출처·라이선스</a></p>}</section>;
}
