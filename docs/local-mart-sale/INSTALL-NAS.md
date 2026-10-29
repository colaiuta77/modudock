# 오늘의 세일 로컬 패키지 설치

2026-10-29 로컬 검증본. 코어 버전 `dev-sale-20261029`, 플러그인 버전 `1.0.0`.

## 업로드 파일

로컬 `dist/nas-local-mart-sale-20261029` 폴더의 다음 4개 파일을 NAS의 `/volume1/modudock/packages/local-mart-sale`에 업로드합니다.

- `modudock-linux-amd64`
- `modudock.json`
- `local-mart-sale-linux-amd64.zip`
- `SHA256SUMS`

Dockerfile, compose.yaml, 소스, node_modules는 필요 없습니다. config.yaml과 기존 데이터는 교체하지 않습니다. 현재 실행파일에는 이 플러그인의 공개 API와 전용 UI가 없으므로 **코어 바이너리도 함께 교체**해야 합니다.

## 적용

아래는 DSM 기본 설치 루트 `/volume1/modudock`, 서비스 계정 `modudock` 기준입니다. 먼저 `systemctl cat modudock`과 config.yaml의 실제 경로를 확인합니다. 다르면 모든 경로를 맞춰 변경합니다. root 셸에서 한 단계씩 실행하고 오류가 있으면 다음 단계로 넘어가지 않습니다.

**기존 Python 게시 이력을 가져오려면 서비스 재시작 전에 README.md의 가져오기 절차를 수행하세요. 새 플러그인 화면을 먼저 열면 빈 DB가 생겨 가져오기가 거부됩니다.**

```bash
cd /volume1/modudock/packages/local-mart-sale
sha256sum -c SHA256SUMS
```

모두 `OK`인 경우 진행합니다.

```bash
systemctl stop modudock
stamp=$(date +%Y%m%d-%H%M%S)
mkdir -p /volume1/modudock/backups
cp -p /volume1/modudock/bin/modudock /volume1/modudock/backups/modudock-$stamp
tar -czf /volume1/modudock/backups/data-before-sale-$stamp.tar.gz -C /volume1/modudock data config
```

백업에 성공하고 저장 공간이 충분한지 확인한 뒤 교체합니다.

```bash
install -m 0755 -o root -g root modudock-linux-amd64 /volume1/modudock/bin/modudock.new
/volume1/modudock/bin/modudock.new version
mv /volume1/modudock/bin/modudock.new /volume1/modudock/bin/modudock
chmod 0755 /volume1/modudock/packages /volume1/modudock/packages/local-mart-sale
chmod 0644 modudock.json local-mart-sale-linux-amd64.zip
su -s /bin/sh -c '/volume1/modudock/bin/modudock plugin install --config /volume1/modudock/config/config.yaml --manifest /volume1/modudock/packages/local-mart-sale/modudock.json --archive /volume1/modudock/packages/local-mart-sale/local-mart-sale-linux-amd64.zip' modudock
```

`Installed local-mart-sale 1.0.0`이 출력되어야 합니다. 기존 게시 이력을 옮길 경우 지금 README.md의 가져오기를 먼저 수행합니다. 새로 시작한다면 바로 다음 명령을 실행합니다.

```bash
systemctl start modudock
systemctl status modudock --no-pager
journalctl -u modudock -n 50 --no-pager
```

브라우저 강력 새로고침 후 `오늘의 세일` 메뉴가 나타납니다. `매장·알림 설정`에서 기존 매장 ID와 FCM 주제 및 서버의 Firebase 서비스 계정 파일 경로를 입력합니다. 기본값은 FCM 비활성입니다. JSON 개인 키는 업로드 패키지나 Git에 넣지 않습니다.

## 주의 사항

- 이 패키지는 로컬 배포용이며 GitHub 자동 업데이트로 배포되지 않았습니다.
- 기존 Android 도메인을 유지하면 공개 API 경로도 그대로 사용할 수 있습니다. 원문은 `content_text`에서 조회합니다.
- 초안을 저장하면 해당 글은 다시 게시할 때까지 공개 조회에서 숨겨집니다. 행사일이 미래여도 게시 버튼은 즉시 게시/알림을 처리합니다.
- 전송 결과가 불명확하면 자동으로 다시 보내지 않습니다. 중복 알림을 피하려고 앱의 실제 수신 여부를 확인해야 합니다.
- 문제 발생 시 서비스를 중지한 뒤 백업 바이너리와 백업 데이터를 함께 복원합니다. 기존 데이터 폴더를 삭제하지 말고 별도 보존한 상태에서 복원하세요.
