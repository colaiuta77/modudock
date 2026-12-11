# 콘솔 표시 설정 결정 기록

- 2026-10-28. 첨부 이미지처럼 하단/상단 계정 메뉴, 아이콘 토글, 테마·dashboard layout 설정을 요청받았다. Go 프로젝트 HEAD1ebf25b, worktree clean을 확인했다.
- 사용자가 브라우저 계정별 저장과 테마 모드·레이아웃만 구현을 선택했다. 서버 저장·프리셋·폰트 선택은 제외한다.
- Product Design image-to-code를 사용하며 참조 이미지의 배치와 동작을 적용한다. 새 프로젝트 대신 기존 React/Vite/Precision/radix-ui를 재사용한다. 저장된 Product Design context는 preflight에서 없음을 확인했다.
- 기존 PasswordPage는 PUT /auth/password 후 세션을 폐기한다. 이를 재사용하며 MFA/Passkey·백엔드 인증은 바꾸지 않는다.
- 전역 접기 key를 첫 계정에 1회 이전하고 이후 계정 ID별로 격리한다. 새 계정이 다른 계정 설정을 상속하지 않는지 테스트한다.
- 사용자가 설계를 승인했다. 구현 계획을 docs/superpowers/plans/2026-10-28-console-preferences.md에 기록하고 테스트 우선으로 진행한다. GitHub 게시·릴리스는 별도 확인한다.
- 설정 훅 테스트 9개를 구현 전 실패/구현 후 통과로 확인했다. 전체 프론트 테스트 57개도 통과했다. 읽기·쓰기 차단은 현재 탭 상태와 안내로 처리하며 이전 key는 계정 설정 저장 성공 후 제거한다.
- 공통 계정 메뉴와 표시 설정 패널을 기존 Radix로 구현했다. Console은 user.id별로 새로 마운트하고 비밀번호 변경은 기존 PasswordPage를 재사용한다. 저장 key는 modudock-go-display:<user.id>이다.
- 독립 검토에서 저장 실패 시 중복 이전을 발견했다. 이전 key 제거를 저장 성공과 분리하고 삭제 차단 시 탭 메모리로 소비 여부를 기억하도록 수정했다. 해당 회귀 테스트 RED→GREEN을 확인했다. 모든 저장 변경이 차단되면 브라우저 재시작 이후 영구 기억은 불가능하며 안내에 따라 현재 탭만 지원한다.
- 브라우저 QA에서 320px 모바일 서랍의 계정 팝업 잘림을 발견해 모바일은 위쪽으로 열도록 수정했다. 포커스 복원·서랍 유지·뷰포트 경계를 재검증했다.
- 최종 npm --prefix frontend test는64/64, npm --prefix frontend run build와 git diff --check는 통과했다. 브라우저 오류는 없었다. 최종 검증과 범위 제외는 루트 design-qa.md에 기록했다.
- 백엔드·인증 정책·서버 데이터·의존성은 변경하지 않았다. 프론트 빌드만 생성했으며 GitHub push, NAS 업로드, 실행파일/컨테이너 릴리스는 수행하지 않았다.
