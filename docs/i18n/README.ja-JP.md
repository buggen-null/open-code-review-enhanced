# Open Code Review Enhanced · 拡張版

**AI コードレビュー CLI に、中国語の利用体験、Web タスク管理、結果の追跡を追加します。**

`open-code-review-enhanced` は [Alibaba Open Code Review](https://github.com/alibaba/open-code-review) を基にした独立したフォークです。コマンド名は `ocr` です。Git diff レビュー、全ファイルのスキャン、モデル設定、セッション記録は上流の機能を引き継いでいます。

[![npm](https://img.shields.io/npm/v/open-code-review-enhanced?label=npm&color=2563eb)](https://www.npmjs.com/package/open-code-review-enhanced)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/LICENSE)

[简体中文](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/README.md) · [日本語](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ja-JP.md) · [한국어](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ko-KR.md) · [Русский](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/i18n/README.ru-RU.md)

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

プロバイダー、API key、モデルを設定してください。既存のグローバルパッケージが `ocr` を提供する場合は競合を解消してください。正式版 `latest` は `1.1.42`、テスト版は独立した `test` タグです。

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

## ドキュメントと上流プロジェクト

- [中国語 CLI ガイド](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/cli-usage.zh-CN.md)
- [ビューアーの拡張説明（中国語）](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/viewer-enhancements.zh-CN.md)
- [1.1.42 リリースノート](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/docs/release-notes-1.1.42.md)：パッケージの紹介、拡張機能説明、リンクの更新。レビュー機能は 1.1.41 と同じです。
- [ソースコード](https://github.com/buggen-null/open-code-review-enhanced/tree/v1.1.42) · [リリース](https://github.com/buggen-null/open-code-review-enhanced/releases) · [Issue](https://github.com/buggen-null/open-code-review-enhanced/issues)
- [上流ドキュメント](https://open-codereview.ai/docs)：引数の詳細は現在の `ocr --help` で確認してください。

[Apache-2.0](https://github.com/buggen-null/open-code-review-enhanced/blob/v1.1.42/LICENSE) に従い、上流の著作権とライセンス表記を保持します。上流のベンチマーク、ランキング、認証はこのフォークの独立した評価結果ではありません。AI の指摘は実際のコードと業務要件に照らして確認してください。
