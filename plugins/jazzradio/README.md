# ModuDock Jazz Radio 1.8.1 로컬 설치

이 폴더는 NAS로 올릴 파일을 준비한 것이며 GitHub 게시나 NAS 적용을 수행하지 않았다.
일반 JSON 플러그인 ZIP만으로는 동작하지 않는다. 함께 제공된 새 코어에 프론트 엔진과 인증 중계가 들어 있으므로 **코어와 플러그인을 함께 적용**한다.

## 포함 파일

- `modudock-linux-amd64`, `modudock-linux-arm64`, `modudock-windows-amd64.exe`. 해당 CPU/OS의 코어만 사용한다.
- `jazzradio-linux-amd64.zip`, `jazzradio-linux-arm64.zip`, `jazzradio-windows-amd64.zip`. 해당 CPU/OS의 플러그인만 사용한다.
- `modudock.json`, `SHA256SUMS`, `LICENSE`, 제3자 고지, `modudock-jazzradio-source.zip`.
- `install.sh`. 기존 ModuDock 설치 스크립트의 변경 없는 복사본. 기존 설치 업데이트에는 운영자가 기존 설치 절차를 따른다.

## 기존 NAS 적용 순서

이 사용자의 알려진 DSM 설치는 코어 `/volume1/modudock/bin/modudock`, 설정 `/volume1/modudock/config/config.yaml`, 데이터 `/volume1/modudock/data`, OS 계정 `modudock`, 서비스 `modudock.service`다. 아래 예시의 경로·서비스·계정이 실제 설치와 다르면 먼저 확인하고 바꾼다. `/tmp`는 noexec이므로 실행파일을 그곳에서 실행하지 않는다. 업로드 예시는 `/volume1/modudock/upload/jazzradio`다.

최소 설치·검증 업로드 파일은 **해당 플랫폼 코어 1개, 같은 플랫폼 플러그인 ZIP 1개, `modudock.json`, `README.md`, `SHA256SUMS`의 5개**다. AGPL 대응 소스 ZIP과 라이선스/고지도 함께 보관하고 서비스 이용자에게 제공한다. `install.sh`는 기존 설치 업데이트에 필요하지 않다. `SHA256SUMS` 전체 검사는 목록의 모든 파일을 올린 경우만 사용한다. 최소 파일만 올렸다면 아래처럼 그 세 설치 파일만 골라 검사한다.

```sh
cd /volume1/modudock/upload/jazzradio
# SHA256SUMS도 함께 올린 경우. arm64 NAS는 아래 두 amd64 파일명을 arm64로 바꾼다.
awk '$2 == "modudock-linux-amd64" || $2 == "jazzradio-linux-amd64.zip" || $2 == "modudock.json"' SHA256SUMS | sha256sum -c -
# 폴더 전체를 업로드했을 때만 다음 전체 검사를 실행한다.
# sha256sum -c SHA256SUMS
```

DSM 기존 설치 적용 예시는 다음 순서다. 먼저 `uname -m`과 `systemctl cat modudock.service`로 CPU와 실제 실행 경로/계정을 확인한다. `config check`의 data_dir가 `/volume1/modudock/data`인지도 확인한다. 아래는 amd64이며 arm64이면 업로드 코어/ZIP 두 파일명을 바꾼다. 서비스 중지부터 시작까지 운영자가 직접 실행하며, 새 계정이나 새 데이터 디렉터리를 만들지 않는다.

```sh
cd /volume1/modudock/upload/jazzradio
chmod 755 ./modudock-linux-amd64
sudo -u modudock ./modudock-linux-amd64 config check --config /volume1/modudock/config/config.yaml --field data_dir
sudo systemctl stop modudock.service
radio_backup="/volume1/modudock/backup/jazzradio-$(date +%Y%m%d-%H%M%S)"
sudo install -d -m 700 "$radio_backup"
sudo cp -a /volume1/modudock/bin/modudock /volume1/modudock/config /volume1/modudock/data "$radio_backup/"
sudo -u modudock ./modudock-linux-amd64 plugin install --config /volume1/modudock/config/config.yaml --manifest ./modudock.json --archive ./jazzradio-linux-amd64.zip
sudo install -m 755 -o modudock ./modudock-linux-amd64 /volume1/modudock/bin/modudock
sudo systemctl start modudock.service
sudo systemctl status modudock.service --no-pager
```

명령 하나라도 실패하면 다음 단계로 넘어가지 않는다. OS 계정 `modudock`이 업로드 폴더를 읽고 코어를 실행할 권한이 있어야 하며, 기존 서비스의 그룹/권한 요구가 있으면 유지한다. 실패 복구는 서비스를 중지하고 위 백업의 코어·config·data를 함께 복원한 뒤 시작한다. 이 문서는 로컬 준비/안내만 제공하며 NAS에서 명령을 실행하지 않았다.

다른 경로의 일반 설치 순서는 다음과 같다.

1. `uname -m`으로 CPU를 확인한다. x86_64는 amd64, aarch64는 arm64다. 서버를 중지한 뒤 기존 실행파일·설정·데이터 디렉터리를 백업한다. 계정/MFA/세일 데이터와 설정 경로를 바꾸지 않는다.
2. 위 안내에 따라 전체 업로드 또는 선택 파일 체크섬을 검증한다. 기존 서비스 계정으로만 작업한다.
3. 서버가 중지된 상태에서 기존 config 경로를 사용해 아래를 실행한다. 예시는 amd64이며 경로는 실제 설치에 맞춘다.

```sh
chmod 755 ./modudock-linux-amd64
./modudock-linux-amd64 plugin install --config /실제/설치/modudock.yaml --manifest ./modudock.json --archive ./jazzradio-linux-amd64.zip
```

4. 같은 플랫폼 코어를 기존 실행 위치로 교체하고 실행권한/서비스 계정을 유지한 뒤 기존 서비스 설정으로 서버를 시작한다. 로그인 후 Jazz Radio 메뉴에서 직접 재생한다. 새로고침 시 자동 재생하지 않는다. 다른 메뉴로 이동하면 미니 플레이어가 이어지고 로그아웃/플러그인 비활성화 시 중단된다.
5. 재생 진단에서 버전과 분석 상태를 확인하고 필요하면 별도 5초 PCM 진단을 실행한다. iPhone/iPad에서는 실제 기기의 소리·무음 스위치·잠금 화면도 확인한다. 실패 시 서버를 중지하고 백업한 코어/데이터를 복원한다.

manifest의 GitHub URL은 형식 검증용 예정 경로이며 업로드된 릴리스가 아니다. 이번 배포는 `plugin install --manifest ... --archive ...`만 사용한다. 원격 설치·업데이트 버튼으로 이 패키지를 받으려 하지 않는다.

## 로컬 Windows 검증

```powershell
.\modudock-windows-amd64.exe plugin install --data-dir .\radio-test-data --manifest .\modudock.json --archive .\jazzradio-windows-amd64.zip
.\modudock-windows-amd64.exe admin create --data-dir .\radio-test-data --username admin
.\modudock-windows-amd64.exe serve --data-dir .\radio-test-data --listen 127.0.0.1:18080
```

일반 사용자 계정·기존 데이터와 분리된 새 테스트 디렉터리만 사용한다. 실제 운영 데이터에 이 예시를 그대로 적용하지 않는다.

## 유지한 기능과 네트워크

3개 방송국, ICY 곡/이전 정보와 iTunes 앨범, 8종 비주얼라이저, 스테레오 VU/앰프 LED, LP 노이즈, 이동/접기 미니 플레이어, 사용자별 저장, iOS 단일 MP3/PCM 출력·분석을 유지한다. 데스크톱은 원본처럼 방송국에 직접 연결하고 iOS/PCM 진단은 인증된 코어 중계를 사용한다.
중계는 고정 방송국만 허용하며 HTTPS/공인 DNS IP/공식 redirect를 검증한다. 서버당 8개 동시 스트림, 20초 무응답 제한, 세션/플러그인 상태는 최대 1초 주기로 재검증한다. 메타데이터 8초, 이전 정보 최대 120초, 앨범 정상 1시간/실패 10분 캐시를 플러그인 데이터 폴더에 보관한다. 앨범 조회 실패는 재생을 막지 않는다.

## 소스와 라이선스

원본 https://github.com/colaiuta77/jazzradio 의 95d5a8f07c4b399c056db53fbcb66c097998acfa, v1.8.1, AGPL-3.0.
mpg123-decoder 1.0.3 및 mpg123/puff 고지는 vendor 디렉터리에 보존한다. ModuDock 수정 대응 소스는 함께 제공된 소스 ZIP에 있다. 수정본을 다른 사용자에게 제공하거나 네트워크 서비스로 제공할 때 해당 사용자에게 대응 소스도 제공한다. 실제 방송 MP3 테스트 샘플은 이 패키지에 포함하지 않는다.

재현 명령은 저장소 루트에서 `node scripts/port-jazzradio.mjs`, `node scripts/notices.mjs`, `npm --prefix frontend run build`, `go run ./scripts/package-jazzradio --output dist/새폴더` 순서다. Go가 PATH에 있어야 한다. 모든 출력은 로컬 파일이며 네트워크 게시를 수행하지 않는다.
