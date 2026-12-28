> 여러 저장소를 함께 검토할 때 지적 사항과 호출 경로를 중국어 또는 영어로 볼 수 있습니다. 호출 경로는 기본적으로 접혀 있으며 미검증 경로는 파일 검토 상태와 별도로 표시됩니다. [`2.1.8-upstream.1.14.14`](../release-notes-2.1.8-upstream.1.14.14.md) · `npm install -g open-code-review-enhanced@upstream`
>
> `upstream` 버전에서는 각 저장소에 푸시한 `feature/order`와 `main`을 `/submit`에 한 번만 입력하세요. 프로젝트를 하나 선택하면 기존 방식으로 리뷰하고, 여러 개를 선택하면 한 세션에서 함께 리뷰합니다.

# Open Code Review Enhanced · 확장판

**AI 코드 리뷰 CLI에 중국어 사용 환경, 웹 작업 관리, 결과 추적 기능을 더합니다.**

`open-code-review-enhanced`는 [Alibaba Open Code Review](https://github.com/alibaba/open-code-review)를 기반으로 독립적으로 관리하는 포크입니다. 명령어는 `ocr`입니다. Git diff 리뷰, 전체 파일 검사, 모델 설정, 세션 기록은 상위 프로젝트에서 계승합니다.

[![npm](https://img.shields.io/npm/v/open-code-review-enhanced?label=npm&color=2563eb)](https://www.npmjs.com/package/open-code-review-enhanced)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/LICENSE)

[简体中文](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/README.md) · [日本語](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ja-JP.md) · [한국어](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ko-KR.md) · [Русский](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ru-RU.md)

## 이 포크에서 확장하고 개선한 내용

모든 기본 기능을 이 포크에서 새로 개발했다는 의미는 아닙니다.

| 분야 | 확장 내용 |
| --- | --- |
| 중국어 사용 환경 | 뷰어의 중국어／영어 전환, 중국어 CLI 가이드, 선택적으로 사용하는 중국어 리뷰 배경 템플릿. |
| 웹 리뷰 제출 | 저장소 주소, 저장 경로, 브랜치, 제출자, 추가 프롬프트로 작업 생성. 내부 HTTP Git 주소와 부모 디렉터리 아래 복제 지원. |
| 작업 관리 | 대기, 실행, 완료, 실패, 취소 상태와 진행률, 소요 시간, 실패 원인 표시. 취소, 삭제, 기존 정보를 채운 재제출 지원. |
| 결과 연결 | 작업에서 해당 세션으로 이동. 과거 세션에 잘못 연결되는 문제를 수정하고 세션／저장소 삭제 시 관련 작업 정리. |
| 발견 사항 처리 | 기존 수정됨／무시 표시를 상태별 필터와 개수로 확장. 심각도, 유형, 검색과 결합하고 전체 경로를 확인·복사. |
| 세션 비교 | 신규, 지속, 사라짐, 재검토되지 않음을 구분. 심각도와 유형에 따른 처리 우선순위 제시. |
| 보고서 | HTML 외에 Markdown 내보내기 추가. 세션 정보, 문제 위치, 코드 발췌 포함. |
| Git 작성자 정보 | 작성자 확인과 조회 실패 처리를 개선하고 모델의 중복 작성자 행과 번호 제목 제거. |
| 배포와 안정성 | Nginx 하위 경로의 링크·작업·진행률 요청, 대형 저장소 목록, 긴 텍스트, 큰 파일의 실패 정보 개선. |

‘사라짐’은 이번 리뷰에서 발견되지 않았다는 뜻이며 사람이 확인해야 합니다. 재검토에 실패한 파일은 수정 완료로 판정하지 않습니다. 표시는 브라우저에 저장되며 필터와 표시 상태가 내보내는 보고서의 문제를 제외하지 않습니다.

## 설치와 설정

Node.js ≥ 14, Git ≥ 2.41이 필요합니다. Windows, macOS, Linux의 x64／ARM64를 지원합니다.

```bash
npm install -g open-code-review-enhanced@latest
ocr --version
ocr config provider
ocr config model
ocr llm test
```

서비스 제공자, API key, 모델을 설정하세요. 다른 전역 패키지가 `ocr` 명령을 제공하면 충돌을 먼저 해결하세요. 정식 채널 `latest`는 `2.1.1`이며 테스트 채널 `test`는 별도로 유지됩니다.

### macOS（터미널）

Apple Silicon（ARM64）과 Intel（x64）을 지원합니다. npm은 실행 중인 Node.js 아키텍처에 맞는 바이너리를 선택합니다. [Node.js LTS](https://nodejs.org/en/download)（npm 포함）와 [Git](https://git-scm.com/downloads/mac)을 설치하세요. Homebrew가 있으면 다음 명령도 사용할 수 있습니다.

```bash
brew install node git
```

터미널을 다시 열고 확인, 설치, 실행합니다.

```bash
node --version
npm --version
git --version
npm install -g open-code-review-enhanced@latest
ocr --version
ocr viewer --addr 127.0.0.1:5483
```

업그레이드도 같은 `npm install -g open-code-review-enhanced@latest` 명령을 사용합니다. `EACCES` 오류가 나면 사용자 단위 Node.js 설치 또는 쓰기 가능한 npm 전역 디렉터리를 사용하세요. [npm 권한 오류 안내](https://docs.npmjs.com/resolving-eacces-permissions-errors-when-installing-packages-globally/)를 참고하세요.

### Windows（PowerShell）

x64와 ARM64를 지원하며 Node.js 아키텍처에 맞춰 선택합니다. [Node.js LTS](https://nodejs.org/en/download)와 [Git for Windows](https://git-scm.com/downloads/win)를 설치하세요. WinGet이 있으면:

```powershell
winget install --id OpenJS.NodeJS.LTS --exact --source winget
winget install --id Git.Git --exact --source winget
```

PowerShell을 닫았다가 다시 열고 실행하세요.

```powershell
node --version
npm.cmd --version
git --version
npm.cmd install -g open-code-review-enhanced@latest
ocr.cmd --version
ocr.cmd viewer --addr 127.0.0.1:5483
```

업그레이드도 `npm.cmd install -g open-code-review-enhanced@latest`를 실행합니다. `npm.cmd`／`ocr.cmd`는 실행 정책이 `npm.ps1`／`ocr.ps1`를 차단하는 문제를 피하므로 실행 정책을 바꿀 필요가 없습니다. 이후 `ocr` 명령도 `ocr.cmd`로 쓸 수 있습니다. 명령을 찾지 못하면 터미널을 다시 열고, `npm.cmd config get prefix`가 출력한 전역 디렉터리가 사용자 `PATH`에 포함되어 있는지 확인하세요.

### Linux

Node.js와 Git을 설치한 뒤 실행하세요.

```bash
npm install -g open-code-review-enhanced@latest
ocr --version
```

각 OS에서 [http://127.0.0.1:5483](http://127.0.0.1:5483)을 열 수 있습니다. 새로운 AI 리뷰를 시작하려면 먼저 모델을 설정하세요。

## 리뷰와 웹 작업 공간

Git 저장소 안에서 실행하세요. 브랜치, 경로, 세션 ID는 실제 값으로 바꾸세요.

```bash
ocr review --preview
ocr review
ocr review --default-prompt --background "Check authentication and error handling"
ocr review --from main --to feature-branch
ocr scan --path src
ocr viewer --addr 127.0.0.1:5483
```

[http://127.0.0.1:5483](http://127.0.0.1:5483)에서 작업을 제출하고 진행 상황과 결과를 확인합니다. 중국어 배경 템플릿은 `--default-prompt`로 명시적으로 활성화합니다. `ocr background-path`와 `--background-file`로 지정할 수도 있지만 두 옵션은 함께 사용할 수 없습니다. 둘 다 지정하지 않으면 확장판 배경 템플릿은 자동 적용되지 않습니다.

```bash
ocr session list
ocr session compare <before-session-id> <after-session-id>
ocr session export --format md -o review.md
ocr session export --format html -o review.html
```

내보낼 ID를 생략하면 현재 저장소의 최신 세션을 사용합니다. 웹에서도 비교, 내보내기, 삭제가 가능합니다.

## 네트워크·백그라운드·자동 시작

`--addr 127.0.0.1:5483`는 로컬 전용입니다. 다른 PC에서 접근하려면 `--addr 0.0.0.0:5483`로 시작하고 `http://서버의실제IP:5483`에 접속하세요. 현재 기본값은 `0.0.0.0:5483`이며, `0.0.0.0` 자체는 접속 주소가 아닙니다.

도메인이나 NAT 공인 IP에서 `403 forbidden host`가 나오면 `OCR_VIEWER_ALLOWED_HOSTS`에 접속 대상 서버 IP／도메인을 쉼표로 구분해 설정하고 재시작하세요. 이는 클라이언트 IP 제한이 아닌 HTTP Host 검사입니다. 스킴, 포트, 경로, CIDR, `*`는 넣지 마세요. 방화벽과 클라우드 보안 그룹에서도 신뢰하는 클라이언트의 TCP 5483 접근을 허용하세요. 공용 서비스는 인증 프록시나 VPN 뒤에 두세요.

```bash
export OCR_VIEWER_ALLOWED_HOSTS="192.168.1.20,review.example.com"
ocr viewer --addr 0.0.0.0:5483 --open=never
```

예제 IP／도메인은 실제 값으로 바꾸세요. Windows에서는:

```powershell
$env:OCR_VIEWER_ALLOWED_HOSTS = "192.168.1.20,review.example.com"
ocr.cmd viewer --addr 0.0.0.0:5483 --open=never
```

`--open=never`는 브라우저 자동 열기만 막으며 백그라운드로 전환하지 않습니다. Linux／macOS의 임시 백그라운드 실행:

```bash
mkdir -p "$HOME/.local/state/ocr-viewer"
export OCR_VIEWER_ALLOWED_HOSTS="192.168.1.20,review.example.com"
nohup ocr viewer --addr 0.0.0.0:5483 --open=never > "$HOME/.local/state/ocr-viewer/viewer.log" 2>&1 < /dev/null &
echo $! > "$HOME/.local/state/ocr-viewer/viewer.pid"
tail -f "$HOME/.local/state/ocr-viewer/viewer.log"
```

로그 조회 중 `Ctrl+C`는 서버를 멈추지 않습니다. 중지 전에 저장한 PID가 해당 OCR 프로세스인지 확인하세요. `nohup`은 재부팅 후 자동 실행을 제공하지 않습니다.

| OS | 지속 실행과 자동 시작 |
| --- | --- |
| Linux | systemd 사용자 서비스와 `systemctl --user enable --now ocr-viewer.service`, `sudo loginctl enable-linger "$(id -un)"`. linger를 켜면 로그인 없이 부팅 시 실행. |
| Windows | 임시 실행은 `Start-Process -WindowStyle Hidden`. 상시 실행은 작업 스케줄러의 ‘시작할 때’, ‘사용자 로그온 여부와 관계없이 실행’. 설정된 사용자와 필요한 자격 증명 사용. |
| macOS | `~/Library/LaunchAgents/com.ocr.viewer.plist`의 LaunchAgent, `RunAtLoad`／`KeepAlive`. 로그인 후 실행이며 로그인 전 시스템 서비스가 아닙니다. |

자동 시작 설정에도 `OCR_VIEWER_ALLOWED_HOSTS`를 저장하세요. systemd는 `Environment=`, Windows 작업은 실행 명령, launchd는 `EnvironmentVariables`를 사용합니다. OCR·Node.js·Git의 절대 경로와 PATH, 모델 설정 사용자, 로그를 확인하고 동일 포트의 기존 프로세스를 중지한 뒤 전환하세요.

[설정 파일, Windows 스크립트, 중지·비활성화·진단의 전체 절차（중국어）](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/README.md#网页访问地址与端口放行).

## 자주 사용하는 명령

Git 저장소에서 실행하고 브랜치·경로·ID를 실제 값으로 바꾸세요. Windows는 `npm.cmd`／`ocr.cmd`를 사용해도 됩니다. `--resume`은 원래 대상과 같은 범위／커밋 리뷰용이며 작업 트리 모드에서는 쓸 수 없습니다.

| 용도 | 명령 |
| --- | --- |
| 업그레이드 | `npm install -g open-code-review-enhanced@latest` |
| 버전／도움말 | `ocr --version` / `ocr --help` |
| 제공자 | `ocr config provider` |
| 모델 | `ocr config model` |
| 연결 테스트 | `ocr llm test` |
| 리뷰 범위 미리 보기 | `ocr review --preview` |
| 작업 트리 리뷰 | `ocr review` |
| 중국어 배경 | `ocr review --default-prompt` |
| 브랜치 차이 | `ocr review --from main --to feature-branch` |
| 커밋 | `ocr review --commit COMMIT_ID` |
| 저장소 지정 | `ocr review --repo "/path/to/repo"` |
| 전체 파일 검사 | `ocr scan --path src` |
| JSON 출력 | `ocr review --format json --output review.json` |
| 세션 목록／상세 | `ocr session list` / `ocr session show SESSION_ID` |
| 발견 사항 | `ocr session comments SESSION_ID` |
| 리뷰 재개 | `ocr review --from main --to feature-branch --resume SESSION_ID` |
| 세션 비교 | `ocr session compare BEFORE_ID AFTER_ID` |
| Markdown 출력 | `ocr session export SESSION_ID --format md -o review.md` |
| HTML 출력 | `ocr session export SESSION_ID --format html -o review.html` |
| 로컬 웹 | `ocr viewer --addr 127.0.0.1:5483` |
| 원격 웹 | `ocr viewer --addr 0.0.0.0:5483 --open=never` |
| 배경 파일 | `ocr background-path` |

## 문서와 상위 프로젝트

- [중국어 CLI 가이드](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/cli-usage.zh-CN.md)
- [뷰어 확장 설명（중국어）](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/viewer-enhancements.zh-CN.md)
- [2.1.1 릴리스 노트](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/release-notes-2.1.1.md)：OS별 설치, 원격 접속과 Host 허용, 백그라운드·자동 시작, 명령 목록을 추가합니다. 리뷰 기능은 1.1.42와 같습니다.
- [소스](https://github.com/buggen-null/open-code-review-enhanced/tree/v2.1.1) · [릴리스](https://github.com/buggen-null/open-code-review-enhanced/releases) · [문제 보고](https://github.com/buggen-null/open-code-review-enhanced/issues)
- [상위 문서](https://open-codereview.ai/docs)：정확한 인자는 현재 `ocr --help`를 확인하세요.

[Apache-2.0](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/LICENSE)에 따라 상위 저작권 및 라이선스 고지를 유지합니다. 상위 프로젝트의 벤치마크, 순위, 인증은 이 포크의 독립적인 평가 결과가 아닙니다. AI 제안은 실제 코드와 업무 요구에 맞게 검토하세요.
