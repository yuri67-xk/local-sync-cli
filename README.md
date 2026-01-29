# notion-syncer

MarkdownファイルをNotionページに同期するCLIツール。

## 機能

- 単一ファイルの同期（作成/更新）
- ディレクトリの再帰的同期（階層構造を維持）
- Markdownの各種要素をNotionブロックに変換
  - 見出し（H1-H3、H4以上はBold段落）
  - 段落、リスト、番号付きリスト、ToDoリスト
  - コードブロック（60+言語対応）
  - テーブル、引用、区切り線
  - インライン装飾（太字、斜体、コード、リンク）
- frontmatterでページIDを追跡（再同期時に更新）

## インストール

```bash
go install github.com/yuri67-xk/notion-syncer-cli/cmd/notion-syncer@latest
```

または、ソースからビルド:

```bash
git clone https://github.com/yuri67-xk/notion-syncer-cli.git
cd notion-syncer-cli
go build -o notion-syncer ./cmd/notion-syncer
```

## セットアップ

### 1. Notion Integrationの作成

1. [Notion Integrations](https://www.notion.so/my-integrations) にアクセス
2. 「New integration」をクリック
3. 名前を入力して作成
4. 「Internal Integration Secret」をコピー

### 2. ページへの接続

1. 同期先のNotionページを開く
2. 右上の「...」→「Connections」→ 作成したIntegrationを追加

### 3. CLIの設定

```bash
notion-syncer setup
```

対話式でAPIキーとParent Page IDを入力。設定は `~/.config/notion-syncer/.env` に保存されます。

## 使い方

### 単一ファイルの同期

```bash
notion-syncer document.md
```

### ディレクトリの同期

```bash
notion-syncer ./docs/
```

ディレクトリ構造:
- `index.md` → 親ページとして作成
- その他の `.md` ファイル → 子ページとして作成
- サブディレクトリ → 再帰的に処理

例:
```
docs/
├── index.md          → メインページ
├── getting-started.md → メインページの子
├── api/
│   ├── index.md      → APIセクション（メインページの子）
│   └── endpoints.md  → APIセクションの子
```

### オプション

```bash
notion-syncer [options] <file|directory>

Options:
  -k, --api-key         Notion APIキー（環境変数 NOTION_API_KEY でも可）
  -p, --parent-page-id  親ページID（環境変数 NOTION_PARENT_PAGE_ID でも可）
  -v, --verbose         詳細出力
  --dry-run             実際には同期せず、何が行われるかを表示
  --help                ヘルプを表示
  --version             バージョンを表示

Commands:
  setup                 対話式で設定を行う
```

### 環境変数

```bash
export NOTION_API_KEY="secret_xxx..."
export NOTION_PARENT_PAGE_ID="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
```

または `~/.config/notion-syncer/.env` に設定:

```
NOTION_API_KEY=secret_xxx...
NOTION_PARENT_PAGE_ID=xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
```

## Frontmatter

同期後、MarkdownファイルにNotionページIDが自動追加されます:

```yaml
---
notion_page_id: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
title: ページタイトル（オプション）
---

# コンテンツ
```

## ライセンス

MIT
