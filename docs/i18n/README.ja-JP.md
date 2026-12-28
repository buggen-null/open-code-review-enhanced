> 複数リポジトリのレビューで、指摘事項と呼び出し経路を中国語または英語で表示できます。呼び出し経路は初期状態で折りたたまれ、未検証の経路とファイルのレビュー状況を別々に確認できます。 [`2.1.8-upstream.1.14.14`](../release-notes-2.1.8-upstream.1.14.14.md) · `npm install -g open-code-review-enhanced@upstream`
>
> `upstream` 版の `/submit` では、各リポジトリにプッシュ済みの `feature/order` と `main` を一度指定します。1 件だけ選ぶと通常のレビュー、複数選ぶと 1 つのセッションでの合同レビューになります。

# Open Code Review Enhanced · 拡張版

**AI コードレビュー CLI に、中国語の利用体験、Web タスク管理、結果の追跡を追加します。**

`open-code-review-enhanced` は [Alibaba Open Code Review](https://github.com/alibaba/open-code-review) を基にした独立したフォークです。コマンド名は `ocr` です。Git diff レビュー、全ファイルのスキャン、モデル設定、セッション記録は上流の機能を引き継いでいます。

[![npm](https://img.shields.io/npm/v/open-code-review-enhanced?label=npm&color=2563eb)](https://www.npmjs.com/package/open-code-review-enhanced)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/LICENSE)

[简体中文](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/README.md) · [日本語](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ja-JP.md) · [한국어](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ko-KR.md) · [Русский](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/i18n/README.ru-RU.md)

## このフォークでの拡張と改善

すべての基礎機能を本フォークで新規開発したという意味ではありません。

| 分野 | 拡張内容 |
| --- | --- |
| 中国語の利用体験 | ビューアーの中国語／英語切り替え、中国語 CLI ガイド、任意で有効にする中国語レビュー背景テンプレート。 |
| Web からのレビュー | URL、保存先、ブランチ、提出者、追加プロンプトを指定。社内 HTTP Git URL と親ディレクトリへのクローンに対応。 |
| タスク管理 | キュー、実行、完了、失敗、キャンセルの状態、進捗、経過時間、失敗理由を表示。キャンセル、削除、入力内容を引き継ぐ再提出に対応。 |
| 結果との関連付け | 対応するセッションへ移動。過去のセッションとの誤関連付けを修正し、セッションやリポジトリの削除時に関連タスクを整理。 |
| 指摘の整理 | 既存の修正済み／無視マークに状態フィルターと件数を追加。重大度、種類、検索と組み合わせ、完全なパスを表示・コピー。 |
| セッション比較 | 新規、継続、消失、未再レビューを区別。重大度と種類に基づく対応優先度を提示。 |
| レポート | HTML に加えて Markdown をエクスポート。セッション情報、指摘位置、コード抜粋を含む。 |
| Git の帰属情報 | 著者情報と取得失敗時の処理を改善し、モデルが重複出力する帰属行や番号見出しを除去。 |
| 運用と安定性 | Nginx サブパスのリンク・操作・進捗取得、大規模リポジトリの一覧、長いテキスト、大きなファイルの失敗情報を改善。 |

「消失」は今回検出されなかったことを示し、人による確認が必要です。再レビューに失敗したファイルは修正済みと判定しません。マークはブラウザー内に保存され、フィルターやマークによってエクスポート内容が削られることはありません。

## インストールと設定

Node.js ≥ 14、Git ≥ 2.41 が必要です。Windows、macOS、Linux の x64／ARM64 に対応します。

```bash
npm install -g open-code-review-enhanced@latest
ocr --version
ocr config provider
ocr config model
ocr llm test
```

プロバイダー、API key、モデルを設定してください。既存のグローバルパッケージが `ocr` を提供する場合は競合を解消してください。正式版 `latest` は `2.1.1`、テスト版は独立した `test` タグです。

### macOS（ターミナル）

Apple シリコン（ARM64）と Intel（x64）に対応します。npm は実行中の Node.js のアーキテクチャに応じてバイナリを選びます。[Node.js LTS](https://nodejs.org/en/download)（npm を含む）と [Git](https://git-scm.com/downloads/mac) をインストールしてください。Homebrew がある場合は次のコマンドも使えます。

```bash
brew install node git
```

ターミナルを開き直し、確認・インストール・起動します。

```bash
node --version
npm --version
git --version
npm install -g open-code-review-enhanced@latest
ocr --version
ocr viewer --addr 127.0.0.1:5483
```

更新時も同じ `npm install -g open-code-review-enhanced@latest` を実行します。`EACCES` が出る場合はユーザー単位の Node.js または書き込み可能な npm グローバルディレクトリを使ってください。[npm の権限エラー解説](https://docs.npmjs.com/resolving-eacces-permissions-errors-when-installing-packages-globally/)を参照してください。

### Windows（PowerShell）

x64 と ARM64 に対応し、Node.js のアーキテクチャに応じて選択されます。[Node.js LTS](https://nodejs.org/en/download) と [Git for Windows](https://git-scm.com/downloads/win) をインストールしてください。WinGet がある場合：

```powershell
winget install --id OpenJS.NodeJS.LTS --exact --source winget
winget install --id Git.Git --exact --source winget
```

PowerShell を開き直し、次を実行します。

```powershell
node --version
npm.cmd --version
git --version
npm.cmd install -g open-code-review-enhanced@latest
ocr.cmd --version
ocr.cmd viewer --addr 127.0.0.1:5483
```

更新時も同じ `npm.cmd install -g open-code-review-enhanced@latest` を実行します。`npm.cmd`／`ocr.cmd` を使うと、実行ポリシーによる `npm.ps1`／`ocr.ps1` の拒否を回避でき、ポリシー変更は不要です。以降の `ocr` も `ocr.cmd` に置き換えられます。コマンドが見つからない場合はターミナルを開き直し、`npm.cmd config get prefix` で表示されるグローバルディレクトリをユーザーの `PATH` に含めてください。

### Linux

Node.js と Git をインストールしてから実行します。

```bash
npm install -g open-code-review-enhanced@latest
ocr --version
```

各 OS で [http://127.0.0.1:5483](http://127.0.0.1:5483) を開けます。新しい AI レビューの実行前にモデルを設定してください。

## レビューと Web ワークベンチ

Git リポジトリ内で実行します。ブランチ名、パス、セッション ID は実際の値に置き換えてください。

```bash
ocr review --preview
ocr review
ocr review --default-prompt --background "Check authentication and error handling"
ocr review --from main --to feature-branch
ocr scan --path src
ocr viewer --addr 127.0.0.1:5483
```

ブラウザーで [http://127.0.0.1:5483](http://127.0.0.1:5483) を開き、タスクの作成、進捗、結果を確認します。中国語背景テンプレートは `--default-prompt` で明示的に有効化します。`ocr background-path` と `--background-file` でも指定できますが、両オプションは併用できません。どちらも指定しない場合、拡張版の背景テンプレートは自動適用されません。

```bash
ocr session list
ocr session compare <before-session-id> <after-session-id>
ocr session export --format md -o review.md
ocr session export --format html -o review.html
```

ID を省略したエクスポートは現在のリポジトリの最新セッションを使用します。Web 画面でも比較、エクスポート、削除ができます。

## ネットワーク・バックグラウンド・自動起動

`--addr 127.0.0.1:5483` はローカル専用です。別の PC からは `--addr 0.0.0.0:5483` で起動し、`http://サーバーの実IP:5483` を開きます。現在のデフォルトは `0.0.0.0:5483` です。`0.0.0.0` はブラウザーの接続先ではありません。

ドメインや NAT の公開 IP で `403 forbidden host` が出る場合、`OCR_VIEWER_ALLOWED_HOSTS` にアクセス先サーバーの IP／ドメインをカンマ区切りで指定して再起動します。クライアント IP の制限ではなく HTTP Host の検証です。スキーム、ポート、パス、CIDR、`*` は入れません。防火壁・クラウドのセキュリティグループでも信頼するクライアントからの TCP 5483 を許可してください。公開運用では認証付きプロキシや VPN を使います。

```bash
export OCR_VIEWER_ALLOWED_HOSTS="192.168.1.20,review.example.com"
ocr viewer --addr 0.0.0.0:5483 --open=never
```

例の IP／ドメインを置き換えてください。Windows は次のように設定します。

```powershell
$env:OCR_VIEWER_ALLOWED_HOSTS = "192.168.1.20,review.example.com"
ocr.cmd viewer --addr 0.0.0.0:5483 --open=never
```

`--open=never` はブラウザーを開かない指定であり、バックグラウンド化ではありません。Linux／macOS の一時的なバックグラウンド実行：

```bash
mkdir -p "$HOME/.local/state/ocr-viewer"
export OCR_VIEWER_ALLOWED_HOSTS="192.168.1.20,review.example.com"
nohup ocr viewer --addr 0.0.0.0:5483 --open=never > "$HOME/.local/state/ocr-viewer/viewer.log" 2>&1 < /dev/null &
echo $! > "$HOME/.local/state/ocr-viewer/viewer.pid"
tail -f "$HOME/.local/state/ocr-viewer/viewer.log"
```

ログ追跡の `Ctrl+C` はサーバーを停止しません。終了時は保存した PID が目的の OCR プロセスであることを確認してから停止します。`nohup` は再起動後の自動起動を提供しません。

| OS | 継続運用と自動起動 |
| --- | --- |
| Linux | systemd ユーザーサービス、`systemctl --user enable --now ocr-viewer.service`、`sudo loginctl enable-linger "$(id -un)"`。linger によりログイン不要で起動。 |
| Windows | 一時実行は `Start-Process -WindowStyle Hidden`。恒久運用はタスクスケジューラの「起動時」「ユーザーがログオンしているかどうかにかかわらず実行」。同じ設定済みユーザーと必要な資格情報を指定。 |
| macOS | `~/Library/LaunchAgents/com.ocr.viewer.plist` の LaunchAgent、`RunAtLoad`／`KeepAlive`。ログイン後に起動する方式で、ログイン前のシステムサービスではありません。 |

自動起動設定にも `OCR_VIEWER_ALLOWED_HOSTS` を保存します。systemd は `Environment=`、Windows タスクは実行コマンド、launchd は `EnvironmentVariables` に記載してください。OCR・Node.js・Git の絶対パスと PATH、モデル設定ユーザー、ログを確認し、同じポートの既存プロセスを停止してからサービスへ切り替えます。

[設定ファイル、Windows スクリプト、停止・無効化・診断の完全な手順（中国語）](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/README.md#网页访问地址与端口放行)。

## よく使うコマンド

Git リポジトリ内で実行し、ブランチ・パス・ID は置き換えてください。Windows では `npm.cmd`／`ocr.cmd` を使えます。`--resume` は元の対象と一致する範囲／コミットレビュー用で、作業ツリーモードでは使えません。

| 用途 | コマンド |
| --- | --- |
| 更新 | `npm install -g open-code-review-enhanced@latest` |
| バージョン／ヘルプ | `ocr --version` / `ocr --help` |
| プロバイダー | `ocr config provider` |
| モデル | `ocr config model` |
| 接続テスト | `ocr llm test` |
| レビュー範囲のプレビュー | `ocr review --preview` |
| 作業ツリーのレビュー | `ocr review` |
| 中国語背景 | `ocr review --default-prompt` |
| ブランチ差分 | `ocr review --from main --to feature-branch` |
| コミット | `ocr review --commit COMMIT_ID` |
| リポジトリ指定 | `ocr review --repo "/path/to/repo"` |
| 全ファイルのスキャン | `ocr scan --path src` |
| JSON 出力 | `ocr review --format json --output review.json` |
| セッション一覧／詳細 | `ocr session list` / `ocr session show SESSION_ID` |
| 指摘一覧 | `ocr session comments SESSION_ID` |
| レビュー再開 | `ocr review --from main --to feature-branch --resume SESSION_ID` |
| セッション比較 | `ocr session compare BEFORE_ID AFTER_ID` |
| Markdown 出力 | `ocr session export SESSION_ID --format md -o review.md` |
| HTML 出力 | `ocr session export SESSION_ID --format html -o review.html` |
| ローカル Web | `ocr viewer --addr 127.0.0.1:5483` |
| リモート Web | `ocr viewer --addr 0.0.0.0:5483 --open=never` |
| 背景ファイル | `ocr background-path` |

## ドキュメントと上流プロジェクト

- [中国語 CLI ガイド](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/cli-usage.zh-CN.md)
- [ビューアーの拡張説明（中国語）](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/viewer-enhancements.zh-CN.md)
- [2.1.1 リリースノート](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/docs/release-notes-2.1.1.md)：OS 別のインストール、リモート接続と Host 許可、バックグラウンド・自動起動、コマンド一覧を追加。レビュー機能は 1.1.42 と同じです。
- [ソースコード](https://github.com/buggen-null/open-code-review-enhanced/tree/v2.1.1) · [リリース](https://github.com/buggen-null/open-code-review-enhanced/releases) · [Issue](https://github.com/buggen-null/open-code-review-enhanced/issues)
- [上流ドキュメント](https://open-codereview.ai/docs)：引数の詳細は現在の `ocr --help` で確認してください。

[Apache-2.0](https://github.com/buggen-null/open-code-review-enhanced/blob/v2.1.1/LICENSE) に従い、上流の著作権とライセンス表記を保持します。上流のベンチマーク、ランキング、認証はこのフォークの独立した評価結果ではありません。AI の指摘は実際のコードと業務要件に照らして確認してください。
