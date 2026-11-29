# Open Code Review Enhanced · 확장판

**AI 코드 리뷰 CLI에 중국어 사용 환경, 웹 작업 관리, 결과 추적 기능을 더합니다.**

`open-code-review-enhanced`는 [Alibaba Open Code Review](https://github.com/alibaba/open-code-review)를 기반으로 독립적으로 관리하는 포크입니다. 명령어는 `ocr`입니다. Git diff 리뷰, 전체 파일 검사, 모델 설정, 세션 기록은 상위 프로젝트에서 계승합니다.

[![npm](https://img.shields.io/npm/v/open-code-review-enhanced?label=npm&color=2563eb)](https://www.npmjs.com/package/open-code-review-enhanced)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/LICENSE)

[简体中文](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/README.md) · [日本語](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ja-JP.md) · [한국어](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ko-KR.md) · [Русский](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ru-RU.md)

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

서비스 제공자, API key, 모델을 설정하세요. 다른 전역 패키지가 `ocr` 명령을 제공하면 충돌을 먼저 해결하세요. 정식 채널 `latest`는 `1.1.42`이며 테스트 채널 `test`는 별도로 유지됩니다.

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

## 문서와 상위 프로젝트

- [중국어 CLI 가이드](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/cli-usage.zh-CN.md)
- [뷰어 확장 설명（중국어）](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/viewer-enhancements.zh-CN.md)
- [1.1.42 릴리스 노트](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/release-notes-1.1.42.md)：패키지 소개, 확장 설명, 링크를 갱신합니다. 리뷰 기능은 1.1.41과 같습니다.
- [소스](https://github.com/buggen-null/open-code-review-enhanced/tree/v1.1.42) · [릴리스](https://github.com/buggen-null/open-code-review-enhanced/releases) · [문제 보고](https://github.com/buggen-null/open-code-review-enhanced/issues)
- [상위 문서](https://open-codereview.ai/docs)：정확한 인자는 현재 `ocr --help`를 확인하세요.

[Apache-2.0](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/LICENSE)에 따라 상위 저작권 및 라이선스 고지를 유지합니다. 상위 프로젝트의 벤치마크, 순위, 인증은 이 포크의 독립적인 평가 결과가 아닙니다. AI 제안은 실제 코드와 업무 요구에 맞게 검토하세요.
