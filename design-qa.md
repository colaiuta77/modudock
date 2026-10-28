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
