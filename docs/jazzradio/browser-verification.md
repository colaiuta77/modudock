# Jazz Radio 브라우저 검증

2026-10-29 KST. 운영 NAS가 아닌 격리 Windows 데이터와 127.0.0.1:17442에서 CUA로 확인했다.

## 확인 결과

- 초기 로컬 패키지를 실제 CLI로 설치하고 로그인 후 Jazz Radio 메뉴가 표시됐다.
- RelaxingJazz, Radio Swiss Jazz, Jazz24의 실제 방송 재생과 현재 곡·앨범 이미지를 확인했다. 마지막 확정본에서는 Jazz24의 `분석 live`, `Context running`이 표시됐다.
- 8종 모드를 순서대로 전환했다. Live Spectrum, Mirror Bars, Line Spectrum, Waveform, Vintage Amp, Amber Ribbon, Jazz Constellation, Particle Dance.
- LP 노이즈 토글과 강도 입력, 메뉴 이동 후 재생/미니 플레이어 유지, 재진입, 새 페이지 로딩 시 자동 재생 금지를 확인했다.
- 밝은 테마의 모드명 대비 문제를 발견해 수정했고, 수정 빌드에서 밝은/어두운 테마의 표시를 확인했다.
- 390px 너비에서 가로 넘침 없이 방송국 카드가 한 열로 배치됐고 미니 플레이어 접기가 동작했다.
- 로그아웃 후 DOM의 audio와 미니 플레이어 수가 각각 0이었다.
- 인증된 PCM 진단 페이지에서 실제 Swiss 방송 MP3 93,184바이트를 PCM 245,376샘플로 디코딩했다. 주파수 최대 247, 파형 75~184, Context running 결과를 확인했다.
- 확인한 재생/진단의 브라우저 error/warn 로그는 없었다.

## 배포 확정본

최종 Windows 코어 SHA-256은 `7b0417b8338c4fdef63c69fe86f4725eee9ae76c177c99c4c7bedc8dcc07ed03`이다. 복사본 해시를 대조한 후 실행해 로그인 유지·플러그인 화면·Jazz24 실제 재생·분석을 다시 확인했다. 초기 검증본과 다른 해시는 빌드의 Git revision 정보가 바뀐 것이며 확정본을 별도로 재확인했다.

SHA256SUMS 12개 항목을 부모 검증에서 모두 대조했다. `go test ./...`와 `npm --prefix frontend test`를 부모가 재실행해 Go 전체 및 프론트 11 files / 82 tests 통과를 확인했다.

화면 증거는 Codex 시각화 폴더의 `jazzradio-final-exact.jpg`, `jazzradio-final-desktop.jpg`, `jazzradio-pcm-proof.jpg`에 저장했다. 임시 서버와 이번 작업의 브라우저 탭은 종료했다.

## 정적 경로 보완 후 최종 인도본

`dist/jazzradio-1.8.1-reviewed`의 Windows SHA-256은 `17a3b00a7621420b2ef10a5519332eca3514c3bda7c6f47d6a8402a378734665`다. 부모가 해시를 대조하고 기존 격리 테스트 데이터에 새 manifest/ZIP으로 설치했으며 `Installed jazzradio 1.8.1. Settings and plugin data preserved.`를 확인했다.

이 정확한 실행파일에서 비로그인 정상 CSS 경로는 401, 인코딩 우회 경로는 404였다. 로그인된 브라우저에서는 정상 플레이어가 표시되고 Jazz24 실제 재생, John Coltrane 곡 정보, live 분석 및 Context running을 확인했다. 콘솔 error/warn은 없었다. 새 화면은 `jazzradio-reviewed.jpg`에 저장했다. SHA256SUMS 12개 항목도 다시 모두 대조했다. 임시 서버와 탭은 종료했다.

Go 전체 비캐시 테스트는 보완 커밋에 대해 구현자가 재실행해 통과했다. 프론트/엔진은 이번 보완에서 바뀌지 않았으므로 앞의 82개 단위 테스트와 5개 원본 suite 결과를 유지한다. 앞의 모든 모바일/PCM 기능 검증을 이 새 바이너리에서 전부 재수행한 것은 아니다.

## 최종 미검증 범위

iPhone/iPad 실물, 무음·잠금 화면, 장시간 청취, 실제 NAS/Linux 서비스 실행은 확인하지 않았다. 모바일 너비와 자동화 iOS 테스트는 실기기 검증을 대신하지 않는다. NAS 업로드와 GitHub 게시도 하지 않았다.
