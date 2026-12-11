# Jazz Radio 구현 보고서

최종 인도본은 `dist/jazzradio-1.8.1-reviewed`다. 아래 `final` 폴더는 이전 단계 기록이며 인도 대상으로 사용하지 않는다. 2026-10-29 부모의 단일 수정 재검토, 배포 체크섬 확인, 격리 설치, 실제 재생 및 비로그인 경로 검증까지 완료했다. 상세 결과는 browser-verification.md와 final-review.md를 따른다.

## 독립 검토 후 단일 수정 wave

수정 코드 검토용 커밋은 `3046265d34b24458bd82598f04382ed8496ff28b`이며 코드 변경은 internal/web/web.go 5줄과 두 회귀 테스트뿐이다. 새 패키지는 `D:/Documents/ChatGPT/ModuDock-Go/dist/jazzradio-1.8.1-reviewed`에 생성 완료했고 Windows 코어 SHA256은 `17A3B00A7621420B2EF10A5519332ECA3514C3BDA7C6F47D6A8402A378734665`다. reviewed 출력은 더 변경하지 않는다. 부모의 scoped 재검토만 별도 진행한다.

기준 deb3f97. Minor 1건은 ServeMux의 escaped-segment 매칭과 일반 정적 처리기의 decoded URL.Path 정규화 차이로 `/jazzradio%2fstyle.css`가 인증/활성 라우트를 거치지 않는 문제다. 정적 JS/CSS 범위이며 API 변경은 없다. 실패 회귀 테스트→일반 정적 처리기의 정규화된 jazzradio 경로 차단→Go 관련 테스트→새 `dist/jazzradio-1.8.1-reviewed` 생성/해시 검증→커밋 순서로 진행한다. 기존 final 폴더와 프론트/엔진/DSM README는 변경하지 않는다.

실패 증거. `go test ./internal/web ./internal/core -run 'TestFrontendCannotServeReservedRadioAssets|TestRadioEncodedAssetsCannotBypassGuards' -count=1`은 양쪽 패키지 FAIL이었다. `/jazzradio%2fstyle.css`는 비로그인/활성/비활성 모두 `want 404 got 200 radio style`로 실패했고, decoder vendor 경로·대소문자 인코딩·인코딩된 dot-segment·HEAD도 노출을 재현했다. 일반 정적 처리기에서 `path.Clean(r.URL.Path)`의 이름이 `jazzradio` 또는 `jazzradio/` 하위면 404로 중단하는 가드만 추가했다.

첫 GREEN. `go test ./internal/web ./internal/core -run 'TestFrontend|TestMissingBuild|TestRadio' -count=1` 통과(web 1.237s / core 25.649s). 인코딩 우회는 모두 404이고 정상 `/jazzradio/style.css`의 비로그인 401 / 인증·활성 200 / 비활성 404는 유지했다. Go 전체 비캐시 회귀와 reviewed 재패키징을 이어서 실행 중이다. 기존 82개 프론트 및 원본 5 suite/브라우저 증거는 이전 빌드에 대한 것이며, 이번 수정은 정적 경로 차단만 다루므로 재실행하지 않는다.

최종 결과. `go test ./... -count=1` 전체 통과(core 100.671s). `go run ./scripts/package-jazzradio --output dist/jazzradio-1.8.1-reviewed` 성공. PowerShell `Get-FileHash -Algorithm SHA256`로 SHA256SUMS의 12개 파일과 manifest의 ZIP digest 3개가 모두 일치했다. `.NET ZipFile.OpenRead`로 3개 플랫폼 ZIP의 실행파일/라이선스, 대응 소스 253개 entry를 검사했으며 source ZIP의 수정된 web.go/두 회귀 테스트/DSM README가 작업 파일과 정확히 일치했다. `.tools/.git/data/.env/node_modules`는 포함되지 않았다. Linux ELF machine 62/183 확인, Windows `version` 실행은 `dev-jazzradio-1.8.1`로 성공했다. 배포 README는 기존 final과 해시가 같고, 기존 final Windows 코어는 원래 `7B0417B8338C4FDEF63C69FE86F4725EEE9AE76C177C99C4C7BEDC8DCC07ED03`를 유지한다.

빌드는 수정 코드 커밋 직전에 수행했으므로 Go VCS 표시는 deb3f97+modified이며 source ZIP과 커밋 3046265의 수정 코드는 일치한다. 패키징 뒤 코드 변경은 없다. 이전 브라우저 실재생·PCM/82개 프론트/원본 5 suite 증거를 이번 reviewed 빌드에서 재실행한 것으로 주장하지 않는다. NAS/Linux 실행·iOS 실기기·원격 게시도 하지 않았다. 부모 관리 progress.md/final-review.md는 이 수정 커밋과 문서 커밋에서 제외한다.

상태. 구현·최종 패키지 생성·자동 검증·격리 Windows 설치를 마쳤다. 컨트롤러의 최종 패키지 UI 검증도 통과했으며 독립 코드 검토는 별도 진행 항목이다.

최종 패키지 준비. `D:/Documents/ChatGPT/ModuDock-Go/dist/jazzradio-1.8.1-final`을 사용한다. 기존 nas-upload 출력은 수정하지 않았다. 최종 Windows 실행파일로 새 `.tools/jazzradio-final-install-f597c7574901413ca9ae3ef479c3795e` 데이터 디렉터리에 로컬 설치했고 `Installed jazzradio 1.8.1. Settings and plugin data preserved.`를 확인했다. 컨트롤러가 별도 격리 미리보기에서 아래 최종 UI 검증을 수행하고 서버를 종료했다.

컨트롤러 CUA 증거. 밝은 테마 모드명 대비, Radio Swiss Jazz 실제 재생/아트워크, 어두운 테마, 390px 화면의 가로 넘침 없음, 모바일 개요 이동 후 미니 플레이어/접기, 로그아웃 후 audio 0개/float 0개를 확인했다. 같은 인증 코어의 PCM 진단에서 실제 Swiss 스트림 93,184 bytes→245,376 samples, 주파수 최대 247/파형 75~184/Context running을 확인했고 console error/warn은 없었다. 실기기 검증은 아니다. 이 브라우저 검증본은 DSM README 재패키징 전 복사본으로, 실행 소스는 같지만 Go VCS metadata가 현재 최종본과 달랐다. 현재 최종 Windows 바이너리의 `go version -m`은 `vcs.revision=1f526c89c86ff17b9f7086545967f44266797a27`을 확인했고, 컨트롤러가 현재 체크섬 확정본을 짧게 재실행할 예정이다. 최종 출력은 더 이상 변경하지 않는다.

20:38 KST 재개. 기존 구현 커밋 38e9ab9/6a6f521과 미커밋 iOS 정리·패키저를 보존해 이어받았다. iOS 디코더 로딩 중 종료 테스트 4/4 GREEN을 확인했다. 밝은 테마 모드 라벨 대비는 새 실제 Chromium 계산색 테스트에서 1.63:1 RED를 확인했고 생성기의 라벨 색/불투명도만 변경해 양쪽 테마·3종 배경 모두 4.5:1 이상 GREEN을 확인했다. 전체 Go/프론트/원본 5 suite를 재실행 중이다. 최종 패키지는 별도 dist/jazzradio-1.8.1-final로 생성하며 부모 관리 progress.md는 구현 커밋에서 제외한다.

컨트롤러 상태 응답. 20:23 KST 기준 서버/플러그인/프론트 구현 및 원본 5종 테스트는 완료, 패키징 도구 구현·단위 테스트도 통과했다. 전체 프론트/코어 최종 회귀를 확인하고 코어 3종+플러그인 3종을 곧 빌드한다. 차단 없음. 이 하위 세션에 send_message 협업 도구가 노출되지 않아 이 파일로 중간 상태를 남긴다. 미리보기 서버는 시작하지 않았다.
기준 커밋 e1e2da7, 원본 95d5a8f07c4b399c056db53fbcb66c097998acfa v1.8.1.

백엔드 구현 커밋은 `38e9ab9`다. 코어 relay/플러그인/공유 metadata/network 범위는 독립 검토 가능하다. 기존 `resources:read`라는 새 scope를 사용하지 않고 기존 `plugins:read`로 통일했으며 토큰 RED→GREEN으로 확인했다. 프론트 커밋은 전체 재검증 직후 생성한다.

프론트 구현 커밋 `6a6f521`도 검토 가능하다. 패키지 3개 플랫폼 빌드가 20:27 KST에 완료됐다. 자체 종료 경계 점검 중 iOS 디코더 로딩 도중 로그아웃하면 원본의 script/12초 타이머가 남는 것을 새 테스트로 재현해 최소 정리 어댑터를 추가 중이다. 따라서 최종 패키지는 이 회귀 수정 후 다시 빌드한 폴더를 사용한다.

## 현재 확인한 증거

- Baseline `.tools/go/bin/go.exe test ./...` 전체 통과.
- Baseline `npm --prefix frontend test` 10 files / 78 tests 통과.
- Go 프로토콜/ICY/고정 방송국/네트워크 경계/앨범 캐시 테스트를 먼저 추가해 undefined API로 RED를 확인했고, 구현 후 `.tools/go/bin/go.exe test ./internal/jazzradio ./plugins/jazzradio` 통과.
- 코어 인증 중계/자산/로그아웃·비활성화·연결 취소/동시 연결 제한 테스트를 먼저 추가해 미구현 필드로 RED를 확인했고, `go test ./internal/core -run TestRadio -count=1` 통과.
- 기존 `plugins:read` 토큰 테스트는 403으로 RED, 라우트 scope 수정 후 200으로 GREEN.
- 프론트 수명주기 3개 테스트를 먼저 추가해 미구현 컴포넌트로 RED 확인. `npm --prefix frontend test -- src/JazzRadioWorkspace.test.tsx` 3/3 통과. 실제 엔진을 사용해 메뉴 이동·재진입·사용자별 볼륨·로그아웃·비활성화·늦은 응답 취소·진단 링크를 확인했다. 테스트 환경의 Canvas 및 media 메서드만 대체했다.
- `npm --prefix frontend run build` 통과. public/script.js를 번들에 정상 포함. 기존 메인 청크가 500 kB를 소폭 초과하는 Vite 경고가 있으며 추후 최종 빌드 결과를 다시 기록한다.
- `MP3_FIXTURE_PATH=D:/Documents/bookoasis-plugin/.jazzradio-ios-probe/radio-swiss-jazz-128k.mp3 node scripts/test-jazzradio.mjs` 원본 5 suite 모두 통과. 실 MP3/WASM/PCM 출력·분석 타임스탬프 일치, iOS 재생 수명주기, LP 노이즈, 미니/재마운트, 오류 정리, 입자 10분 분포, 실제 FFT 16 fixtures 최대 byte 오차 0, 8종 모드 및 stereo/mono 경로를 검증했다.
- 원본 브라우저 증거 폴더 `.tools/jazzradio-tests-FW7Q3M`. 테스트만 임시 복사본에서 실행했고 원본/MP3는 수정하지 않았다.
- PCM 진단은 고정 API 절대경로를 쓰지 않고 현재 페이지 경로 `location.pathname`에 stream query를 붙이며 decoder도 상대 query다. `/api/v1/jazzradio/data?pcm_test=1`에서 제공되므로 모두 인증된 ModuDock 경로를 사용한다. 원본 PCM probe 테스트도 ModuDock URL로 치환해 통과했다.

## 최종 검증 결과

- `go test ./...` 및 패키지 생성 후 `go test ./... -count=1` 통과. cmd/modudock, core, jazzradio 공유 코드/플러그인, sale, web, 양쪽 패키저 모두 성공했다. 비캐시 core 전체는 123.478초에 종료했다.
- `npm --prefix frontend test` 통과. 11 files / 82 tests. 이어받은 디코더 로딩 중 로그아웃 테스트를 포함한다.
- `npm --prefix frontend run build` 통과. TypeScript + Vite, 메인 454.29 kB / 엔진 48.86 kB, 청크 크기 경고 없음.
- `node scripts/test-jazzradio-theme.mjs` 통과. 실제 Chromium CSS 계산색 기준 밝은/어두운 foreground와 3종 시각화 배경의 모드명 대비가 모두 4.5:1 이상이다. 수정 전 동일 검사는 1.63:1로 실패했다.
- `MP3_FIXTURE_PATH=D:/Documents/bookoasis-plugin/.jazzradio-ios-probe/radio-swiss-jazz-128k.mp3 node scripts/test-jazzradio.mjs` 최종 배포 엔진 5/5 suites 통과. 증거 `.tools/jazzradio-tests-EEl35E`. iOS 세 방송국 PCM 출력/분석 시간창 각각 120/122/119개 일치, 원본 16 FFT fixtures 최대 byte 오차 0, 8개 모드·LP·mini/재마운트·입자·오류 정리 통과.
- `node scripts/notices.mjs`로 280개 고지 section을 생성했다. `go run ./scripts/package-jazzradio --output dist/jazzradio-1.8.1-final`로 세 플랫폼 플러그인 ZIP과 코어, manifest, 소스 ZIP, 고지, 설치 안내, SHA256SUMS를 생성했다.
- PowerShell `Get-FileHash -Algorithm SHA256`로 SHA256SUMS의 12개 파일 전부 일치, manifest의 ZIP digest 3개 전부 일치를 확인했다. Linux 코어 ELF machine 62(amd64)/183(arm64)를 확인했다.
- `.NET ZipFile.OpenRead`로 소스 ZIP 250개 entry에 생성기/패키저/테스트/DSM README/원본 라이선스가 있고 `.tools/.git/data/.env/node_modules`가 없음을 확인했다. 소스 ZIP의 설치 안내와 배포 README가 동일함도 확인했다.
- 최종 Windows 코어 `version`은 `dev-jazzradio-1.8.1`, 격리 `plugin install --data-dir ... --manifest ... --archive ...`는 성공했다. 운영 계정·데이터와 네트워크 배포는 사용하지 않았다.

구현 후속 수정 커밋은 `1f526c8`이며 디코더 종료 정리·라벨 대비·대비 회귀 테스트만 포함한다. 패키저와 설치 안내/기록은 별도 논리 단위로 커밋한다. 부모 관리 `docs/jazzradio/progress.md`는 건드리거나 커밋하지 않는다.

DSM 설치 README는 `/volume1/modudock/bin/modudock`, `/volume1/modudock/config/config.yaml`, `/volume1/modudock/data`, `modudock.service`, OS 계정 `modudock`을 명시한다. `/tmp` noexec, 실제 경로 확인, 서비스 중지→백업→동일 OS 계정으로 로컬 설치→코어 교체→시작 순서, 최소 5개 설치·검증 파일, 전체/선택 체크섬 검증 차이를 안내했다. GitHub URL은 미게시 예정 경로이고 로컬 archive 설치만 사용한다.

## 컨트롤러 후속 확인 및 미검증 범위

- 독립 코드 검토. 최종 패키지의 실제 ModuDock UI 브라우저 재확인은 위 컨트롤러 증거로 통과했다. 초기 패키지 실제 재생/곡·이미지/8모드/LP/mini 검증은 부모 기록 `progress.md`에도 있다.
- iPhone/iPad 실기기, 무음·잠금 화면, 장시간 외부 방송 안정성은 확인하지 않았다. 자동화 iOS 경로는 실제 MP3/decoder/WASM을 사용했으나 물리 기기 증거가 아니다.
- Linux 두 CPU는 교차 빌드와 ELF 검사까지 확인했고 실제 NAS/Linux 실행·서비스 재시작은 하지 않았다. NAS 업로드·GitHub push/릴리스도 하지 않았다.

## 이전 중간 기록

프론트 최종 재검증. `npm --prefix frontend test` 11 files / 81 tests 통과. `npm --prefix frontend run build` 통과, 엔진 지연 로딩으로 메인 JS 454.29 kB와 엔진 48.74 kB로 분리되어 앞의 500 kB 경고도 사라졌다. 이전 실패 1건은 수명주기 테스트에서 대용량 앰프 PNG 반복 파싱으로 5초 timeout이었고, 실제 이미지 검증은 원본 브라우저 suite에 남겨둔 채 해당 단위 테스트에서만 이미지 데이터를 제외했다.

위 중간 기록 이후 전체 회귀·패키징·격리 설치·컨트롤러 최종 UI 검증을 마쳤다. 독립 코드 검토만 별도 진행한다.
