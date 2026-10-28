# 콘솔 계정 메뉴·표시 설정 Design QA

## Findings

- [P2, 해결됨] 320px 모바일 서랍에서 하단 계정 메뉴가 오른쪽으로 잘렸다. 데스크톱용 right 위치가 좁은 서랍에도 적용된 것이 원인이다. 모바일 메뉴를 top 위치로 변경했다. 수정 후 메뉴 경계 left22/right262px가 320px 뷰포트 안에 들어오며 비밀번호 변경과 로그아웃을 모두 읽고 선택할 수 있다.
- [P2, 해결됨] 저장소 쓰기 실패 시 이전 전역 접기 값이 다른 계정에도 이전될 수 있었다. 이전 key 제거를 설정 저장과 분리하고, 삭제까지 차단된 경우 현재 탭의 소비 여부를 기억한다. 회귀 테스트에서 저장·삭제 실패 후 두 번째 계정은 기본 펼침 상태로 시작한다.
- 남아 있는 P0/P1/P2 차이는 없다. 폰트·프리셋 선택 제외, 기존 ModuDock 브랜드·Precision 유지, 역할 표시와 한국어 문구는 승인된 제품 제약이다.

## 비교 대상과 증거

- Source visual truth. 사용자 첨부 `codex-clipboard-bec13970-cdfa-48d8-bf6b-653570ed5f9c.png`(393×576px), `codex-clipboard-8f42f273-e8d6-4f8a-9891-67d2f263e23c.png`(581×194px), 전체 상단바·사이드바 참조 이미지 2개.
- 원본 경로는 `C:/Users/JSH/AppData/Local/Temp/` 아래의 위 파일이다. 원본은 저장소에 복사하지 않았다.
- Implementation. `http://127.0.0.1:17441/`, 사용자 데이터와 분리한 preview-admin 검증 계정. Vite 개발 서버와 기존 v0.2.0 API를 loopback에서 사용했다.
- 구현 캡처는 `.tools/console-preferences-evidence/`에 보관한다. 전체 화면은 `console-preferences-final.png`, `console-account-light.png`, `console-account-dark.png`이다. 상세 비교는 `console-preferences-detail.png`, 수정 후 모바일은 `console-account-mobile-dark.png`, `console-preferences-mobile-dark.png`이다.
- 전체 비교. 라이트 설정 패널·계정 메뉴 상태에서 원본과 구현 이미지를 같은 도구 입력에 함께 열어 배치·위계·메뉴 항목을 비교했다.
- 상세 비교. 설정 패널 중심 393×640 CSS px 화면과 원본 설정 패널을 함께 비교했다. 계정 메뉴는 원본의 상세 이미지와 읽을 수 있는 전체 구현 캡처를 함께 비교했다.
- 구현 viewport는 1440×900, 1920×500/600, 768×800, 390×844, 320×740 CSS px를 사용했다. 상세 패널은 393×640이다. 브라우저 devicePixelRatio는 1이었다.
- 저장된 전체 캡처는 1425×891px, 상세 캡처는 378×616px이다. IAB 캡처와 CSS viewport의 크기가 일치하지 않으므로 픽셀 단위 일치율을 주장하지 않는다. 원본은 전체 viewport를 알 수 없는 영역 캡처이다. 리샘플링·생성 이미지 보정 없이 구조·가독성·제품 제약을 기준으로 비교했다.

## 필수 Fidelity Surface

- 폰트·타이포그래피. 기존 Inter/Noto Sans KR/시스템 fallback을 유지했다. 메뉴 12px, 보조 역할 10px, 설정 제목 14px로 기존 Precision 위계를 따른다. 긴 계정명은 줄바꿈 대신 말줄임하고, 좁은 상단바에서는 아바타만 표시한다. 참조의 Geist 선택은 사용자 요청으로 제외했다.
- 간격·배치. 좌측 하단 계정 행과 우측 팝업, 상단의 아이콘 토글·설정·테마·계정 순서를 적용했다. 설정은 세그먼트 선택과 전체 너비 초기화 버튼으로 구성했다. 접힌 브랜드 정렬도 중앙으로 맞췄다.
- 색상·토큰. 라이트는 기존 Precision, 다크는 의미별 surface/foreground/border/status 토큰으로 전환된다. 메뉴 포털도 문서 루트의 토큰을 상속한다. 로그 전용 색과 QR 흰 배경은 유지했다. 시각적으로 가독성을 확인했으며 자동 WCAG 대비 측정은 수행하지 않았다.
- 이미지·아이콘. 기존 ModuDock Anchor 로고와 Lucide를 유지한다. 계정 아바타는 실제 사용자 이름의 첫 글자로 표시하며 참조의 이니셜 아바타 역할에 대응한다. 외부 브랜드·사진·장식 자산을 복제하거나 새 래스터 이미지를 만들지 않았다.
- 문구·내용. 비밀번호 변경·로그아웃 동작과 현재 계정/역할을 명시한다. 테마·레이아웃 설명은 한국어로 통일하고 계정별 브라우저 저장 범위를 설명한다. 프리셋·폰트 선택은 표시하지 않는다.

## 동작과 반응형 검증

- 상단/하단 계정 메뉴, 비밀번호 화면 이동, Escape 닫기와 trigger 포커스 복원을 확인했다. 실제 비밀번호 변경은 수행하지 않고 통합 테스트로 기존 세션 폐기 정책을 검증했다.
- 모바일 Sheet 안의 메뉴는 Sheet보다 위에 표시된다. Escape는 메뉴만 닫고 서랍은 유지하며, 화면 이동 시 서랍은 닫힌다.
- 320px 설정 팝업 경계 left12/right293px, 390px 상단 계정 메뉴 경계 left123/right363px로 넘침이 없었다. 320/390/768px에서 문서 scrollWidth가 viewport보다 크지 않았다.
- 1920px에서 가운데 정렬 page 폭1510px, 전체 너비에서는 사용 가능한 main 폭을 채우는 것을 확인했다.
- Inset 왼쪽8px, Floating 왼쪽16px와 그림자, 기본 가장자리 Sidebar를 확인했다. Icon 접기는64px 레일이며, Offcanvas 접기는 display:none/hidden과 main margin-left0px로 확인했다.
- scrollY462px에서 Sticky header top0px, Scroll header top-462px로 실제 스크롤 차이를 확인했다.
- 다크 선택 후 reload에도 유지된다. System의 OS 테마 변경 반영과 listener 해제는 단위 테스트로 검증했다.
- 브라우저 console error/warn 조회 결과는 빈 배열이었다.

## 비교 이력과 검증 명령

1. 초기 데스크톱 비교에서 승인된 Precision/브랜드 제약 외 배치 차이는 없었다. 모바일 서랍 비교에서 P2 메뉴 잘림을 발견해 결과를 blocked로 유지했다.
2. 모바일 위치를 top으로 수정하고 동일한 320×740 화면에서 다시 캡처했다. 모든 항목과 경계가 보이는 `console-account-mobile-dark.png`를 확인했다.
3. 저장 실패 이전 문제를 독립 코드 검토에서 발견했다. 재현 테스트의 RED를 확인하고 수정 후 GREEN과 전체64개 통과를 확인했다.
4. 최종 라이트 전체/상세 비교에서 실행 가능한 P0/P1/P2 차이가 남지 않았다.

- `npm --prefix frontend test`. 8개 파일, 64개 테스트 통과.
- `npm --prefix frontend run build`. TypeScript와 Vite 프로덕션 빌드 통과.
- `git diff --check`. 통과.
- 독립 검토는 프론트 범위만 읽기 전용으로 수행했다. 검토자 환경에서는 sandbox EPERM으로 테스트를 재실행하지 못했으며, 위 명령은 주 작업자가 실제 로컬 환경에서 실행해 확인했다.

## Open Questions / Follow-up Polish

- 미해결 제품 선택이나 보류된 P3 항목은 없다.
- 실제 NAS·Linux 서버 배포, Docker 이미지·새 네이티브 실행파일 생성, Safari/Firefox 검증은 이번 프론트 로컬 구현 범위에서 제외했다. OS 테마 설정 자체는 변경하지 않았다.

## Implementation Checklist

- [x] 계정 메뉴와 기존 비밀번호/로그아웃 연결.
- [x] 계정별 저장·저장 오류·초기화·legacy 이전 검증.
- [x] 테마 모드·모든 레이아웃 선택·모바일/키보드 동작 검증.
- [x] 원본/구현 전체 및 상세 비교, 수정 후 재캡처.
- [x] 전체 테스트·빌드·독립 검토.

final result: passed

---

# 추가 검증. 설정 가로 탭·연결 표시 제거·푸터 정리

## Findings와 비교 이력

- [P2, 해결됨] 좁은 화면의 설정 탭에 가로 스크롤바가 나타나면 기본36px 목록 안에서 버튼 높이가13px로 줄어21px line-height의 글자가 잘렸다. 설정 목록만 height:auto, 버튼 height32px로 지정했다. 같은320×740 CSS px 화면에서 목록55px, 버튼32px, 모든 탭의 clientHeight≥lineHeight, 본문 가로 넘침 없음으로 재검증했다.
- 남은 P0/P1/P2 또는 보류된 P3 항목은 없다. SFPanel의 브랜드·폰트·카드 모양·보안 카드 순서를 복사하지 않고 기존 Precision과 기능을 유지하는 것은 요청 범위에 따른 차이이다.

## 비교 대상과 캡처

- Source visual truth. `C:/Users/JSH/AppData/Local/Temp/codex-clipboard-0fe5e4f1-373c-482d-a336-576bbf2f4f27.png`(706×638px)의 설정 페이지와 가로 메뉴 구조, `codex-clipboard-fe34b079-5c3d-4d7b-82ad-9b1440fc4a44.png`(2549×139px)의 기존 푸터, 연결 표시·설정 하위 메뉴의 나머지 첨부 이미지이다.
- 푸터·사이드바 원본은 변경 전 상태이다. 이를 그대로 복제하는 것이 아니라 사용자의 삭제·재배치 요청을 비교 기준으로 적용했다.
- 구현 캡처는 `.tools/settings-navigation-evidence/`에 저장했다. 전체 계정 보안은 `settings-navigation-desktop-final.png`(1425×1531px), 탭·사이드바·푸터를 한 화면에서 확인하는 상태는 `settings-navigation-overview.png`(1440×1000px)이다.
- 상세·반응형 캡처는 `settings-navigation-mobile.png`, `settings-footer-mobile.png`, `settings-footer-mobile-dark.png`이다. 원본 설정/푸터와 구현 이미지를 같은 도구 입력에 함께 열어 전체 구조 및 읽을 수 있는 탭·계정·푸터 영역을 비교했다. 모바일 푸터는320px 화면에서 별도로 확대 없이 확인했다.
- CSS viewport는1440×1000, 320×740, 390×844, 768×844px이며 devicePixelRatio는1이다. 원본은 영역 캡처여서 원래 viewport/DPR은 알 수 없다. IAB 전체 페이지 캡처는 viewport와 픽셀 크기가 일부 다르므로 리샘플링이나 픽셀 일치율 없이 구조·가독성 기준으로 평가했다.

## Fidelity Surface

- 폰트. 기존 Precision 글꼴과 크기·굵기 위계를 유지했다. 새 탭은14px/21px 글자이며 고정32px 버튼 안에서 잘리지 않는다. 역할과 푸터는 기존 보조 텍스트 위계를 따른다.
- 간격·배치. 설정 버튼 하나만 사이드바에 남기고 본문 H1 설정 아래에 가로 탭을 배치했다. 기존 화면과 탭 간격24px, 좁은 화면은 목록 내부 스크롤이며 페이지 전체는 넘치지 않는다. 연결 표시와 관련 빈 공간·접기용 화살표는 제거했다.
- 색상·토큰. 기존 Precision의 muted/background/foreground 및 활성 탭 그림자를 그대로 사용했다. 다크에서도 포커스·탭·푸터 텍스트와 아이콘을 확인했다. 자동 색 대비 검사는 수행하지 않았다.
- 이미지·아이콘. GitHub 공식 Octicons mark-github-16.svg 한 개를 로컬 자산으로 사용했다. 실제 이미지 naturalWidth16을 확인했고 다크에서는 invert(1)로 흰 아이콘을 표시한다. 새 폰트·이미지 생성·패키지·CDN은 없다. MIT 고지는 기존 notices 생성기에 포함했다.
- 문구. 라이선스, 접근성 이름 GitHub 소스 코드, /status에서 받은 현재 버전을 순서대로 제공한다. 설정 탭 이름은 기존 기능 이름을 유지한다.

## 기능·접근성 검증

- 관리자7개, 운영자3개, 조회자1개 탭과 기존403/401 처리, 보안 설정의 로그인 유지, 비밀번호 변경의 기존 로그아웃 정책을 테스트했다.
- 기본 계정 보안 진입, ArrowRight/Home/End 키보드 이동, 활성 탭/tabpanel 연결, 비활성 화면 언마운트를 확인했다. 모바일 마지막 탭 선택 시 목록 scrollLeft293px로 이동하고 선택한 탭이 화면 안에 보였다.
- 모바일 설정 진입은 Sheet를 닫는다. 기존 바로가기와 플러그인 자체 탭은 유지했다.
- 320/390/768px의 scrollWidth는 각각305/375/753px로 viewport보다 작았다. 수정 후 모든 설정 탭의 글자 높이가 확보됐다.
- 320px 푸터는 라이선스 x109.94–186.34, GitHub x200.34–226.34, 버전 x240.34–289px 순으로305px 본문 안에 배치됐다. 다크의 GitHub 아이콘과 버전도 보였다.
- 연결 상태 표시는 없지만 상태 조회 오류 ErrorBox는 유지하고 테스트했다. 버전은 package.json 대신 /status.version을 사용한다.
- 브라우저 error/warn 조회 결과는 빈 배열이다. 실제 사용자 계정·비밀번호·MFA 설정은 변경하지 않았다.

## 실행한 검증과 제한

- `npm --prefix frontend test`. 8개 파일,69개 테스트 통과.
- `npm --prefix frontend run build`. TypeScript와 Vite 프로덕션 빌드 통과.
- `node scripts/notices.mjs`. 280개 섹션 생성, GitHub Octicons MIT 고지 포함 확인.
- `node --check scripts/precision-check.mjs`, `git diff --check`. 통과.
- 독립 읽기 전용 코드 검토에서 회귀·보안·요구사항 위반을 발견하지 못했다. 실제 화면 검증은 주 작업자가 수행했다.
- Playwright CLI 스크립트는 실행하지 않았다. 같은 브라우저 기하·키보드 검사는 in-app browser에서 수행했고 스크립트의 구문만 검사했다. NAS 배포·새 Linux 실행파일/이미지 빌드는 수행하지 않았다.

## Implementation Checklist

- [x] 연결 표시와 설정 하위 메뉴 제거.
- [x] 기존 Precision 가로 탭 및 권한·기능 보존.
- [x] 푸터 라이선스/GitHub/버전과 라이선스 고지.
- [x] 모바일 잘림 수정 후 재캡처·비교.
- [x] 전체 테스트·빌드·독립 검토.

final result: passed

---

# 추가 검증. 사용자 제공 ModuDock 로고·파비콘

- Source visual truth는 사용자 지정 modudock-assets의 preview.png, logo/modudock-logo-1024.png(1024×180px), 원본 가로/심볼 SVG와 웹 아이콘이다. 이 경로와 선택 이유는 docs/branding/plan.md에 기록했다.
- 가로 SVG viewBox는232 118 1600 282, 심볼은240 126 318 265이다. 모든 원본9개를 바이트 그대로 복사했고 SHA-256 및 배포 빌드 해시가 일치한다. 생성·트레이싱·폰트 재작성은 수행하지 않았다.
- 원본 가로 로고와 실제 데스크톱/로그인 캡처를 같은 입력에 함께 열어 도형·글자·색·비율을 비교했다. 구현은 object-fit:contain으로 가로 로고176×36px, 심볼36×36px, 모바일 상단110×26px, 모바일 로그인265×60px 상자에 비율을 유지한다. 원본과 viewport 크기가 달라 픽셀 일치율은 주장하지 않는다.
- 로고 글꼴은 제공 SVG 윤곽 그대로이고 나머지 UI의 Precision 타이포그래피는 유지했다. 브랜드 옆 Go는 제거했고 페이지 제목·모바일·푸터도 ModuDock으로 통일했다. 새 아이콘·이미지를 생성하거나 기존 브랜드를 근사하지 않았다.
- 다크는 원본 안내에 따라 흰 로고 바탕을 사용한다. 심볼 그라데이션은 원본 색을 그대로 유지한다. 간격과 로고 위계는 펼침/접힘/모바일/로그인에서 확인했고 잘림이나 가로 넘침은 없었다.
- 브라우저 CSS viewport1440×900 및320×740px, DPR1에서 검증했다. IAB 일부 캡처는 기본1280×720px 상태를 담고 있으므로 비교는 실측 레이아웃과 읽을 수 있는 로고 영역 기준이다. 캡처는 .tools/branding-evidence/의 branding-desktop-light.png, branding-desktop-dark.png, branding-collapsed.png, branding-mobile-menu-dark.png, branding-mobile-light.png, branding-login-mobile-light.png이다.
- 이미지 complete/naturalWidth, 제목, ICO/SVG favicon·Apple Touch·manifest head 연결을 확인했다. 실제 정적 자산10개는 HTTP200과 올바른 MIME 유형으로 응답한다. 브라우저 error/warn은 없다.
- 새 테스트4개의 RED→GREEN을 확인했다. 전체73개, 프론트 프로덕션 빌드, git diff --check가 통과했고 독립 검토에 actionable finding은 없었다.
- 남은 P0/P1/P2 또는 보류된 P3 항목은 없다. 실제 NAS 배포·브라우저 캐시 갱신·iOS/Android 홈 화면 설치는 검증하지 않았다. 개발용 빌드 누락503 안내는 백엔드 비변경 범위이다.
- 검증이 끝나면 임시 미리보기는 종료해 다음 npm ci 빌드에 네이티브 모듈 잠금을 남기지 않는다.

final result: passed
