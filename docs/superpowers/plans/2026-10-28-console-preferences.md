# Console Preferences Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox syntax for tracking.

**Goal:** 기존 콘솔에 공통 계정 메뉴와 계정별 브라우저 표시 설정을 구현한다.

**Architecture:** React 상태와 localStorage로 표시 설정만 관리한다. 기존 Radix 메뉴·팝오버와 PasswordPage를 재사용하고 의미별 Precision 토큰으로 테마를 전환한다. 백엔드와 인증 정책은 바꾸지 않는다.

**Tech Stack:** React 19, TypeScript, Vite 8, Tailwind CSS, Radix UI, Lucide, Vitest.

**Spec:** docs/superpowers/specs/2026-10-28-console-preferences-design.md

## Global Constraints

- 현재 브라우저의 계정 ID별 저장. 서버 동기화 없음.
- 기본값 system, centered, sticky, sidebar, icon, expanded.
- 폰트·프리셋·새 의존성·백엔드 변경 없음.
- Centered 최대 1510px, Icon 레일 64px. 모바일은 항상 서랍.
- 비밀번호 변경 후 기존 세션 폐기 정책 유지.
- 로컬 구현과 커밋만 수행. GitHub 게시·릴리스 제외.

## Review Focus

- 저장소 차단/잘못된 JSON은 로그인과 화면 사용을 막지 않아야 한다.
- 이전 전역 접기 설정은 첫 계정에만 이전되고 다른 계정에 전파되지 않아야 한다.
- System 테마는 OS 변경을 따르고 포털 메뉴에도 적용되어야 한다.
- Offcanvas 숨김 시 메뉴가 키보드 탐색에 남지 않아야 한다.
- 모바일에서 설정 팝오버와 계정 메뉴가 뷰포트 밖으로 잘리지 않아야 한다.

---

### Task 1: 계정별 설정 상태와 테마

**Files:** Create frontend/src/display-preferences.ts, frontend/src/display-preferences.test.tsx.

**Interfaces:** DisplayPreferences has theme(light/dark/system), pageLayout(centered/full), navbar(sticky/scroll), sidebarStyle(inset/sidebar/floating), collapseMode(icon/offcanvas), collapsed(boolean). useDisplayPreferences(userId: string) returns {preferences, update(patch), reset, storageError}. storage key is modudock-go-display:<userId>.

- [ ] Write tests for defaults, persistence, account isolation, legacy migration, invalid values, blocked storage, live system theme, reset.
- [ ] Run npm test -- src/display-preferences.test.tsx and observe missing implementation failure.
- [ ] Implement validation, migration, guarded storage and root theme listener with cleanup.
- [ ] Run targeted tests. Expected all pass.
- [ ] Commit as feat(ui): add account-scoped display preferences.

### Task 2: 공통 계정 메뉴와 표시 설정 UI

**Files:** Create frontend/src/ConsoleControls.tsx. Modify frontend/src/App.tsx, frontend/src/App.test.tsx, frontend/src/styles.css, frontend/src/precision.css.

**Interfaces:** AccountMenu consumes User, compact/sidebar flags, onPassword/onLogout. ThemeMenu and PreferencesPanel consume Task 1 hook's preferences/update/reset/storageError. Console owns the hook and exposes preferences through shell data attributes.

- [ ] Add failing integration tests for both account menus, password view, logout, layout choices/reset and offcanvas nav removal.
- [ ] Run npm test -- src/App.test.tsx. Expected new tests fail because controls are missing.
- [ ] Add shared Radix dropdown/popover controls, topbar and password view; remove old bottom collapse/logout buttons.
- [ ] Connect semantic dark tokens, centered/full width, sticky/scroll, three sidebar styles and icon/offcanvas behavior with mobile drawer unchanged.
- [ ] Update existing collapse/logout tests for new behavior and old precision-check script selectors.
- [ ] Run npm test and npm run build. Expected all pass and build exit 0.
- [ ] Commit as feat(ui): add account menus and console appearance controls.

### Task 3: 브라우저 검증과 독립 검토

**Files:** Update docs/console-preferences/checklist.md, context-notes.md and design-qa.md.

- [ ] Use local preview with in-app browser to verify desktop/mobile, light/dark/system, menu placement, keyboard, layout and overflow.
- [ ] Compare focused source and implementation screenshots; record evidence and limits in design-qa.md.
- [ ] Request one fresh code review; fix important findings with regression tests.
- [ ] Run npm test, npm run build and git diff --check. Expected all pass.
- [ ] Commit verification records and report exact checks, no push or release.
