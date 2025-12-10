# Project Hub MCP Server

プロジェクトごとのコンテキストを集約し、LLMクライアント（Claude Code等）から参照できるMCPサーバーです。

## 特徴

- **分散管理**: 各プロジェクトが自分の情報を`.project-hub.yaml`で管理
- **参照機能**: 依存するプロジェクトの情報も自動で読み込み
- **プロジェクト情報の参照**: 技術スタック、コーディングガイドライン、ドキュメント等をツール経由で取得

## セットアップ

### 1. MCPサーバーのビルド

```bash
cd /path/to/prj-mcp
go mod tidy
go build -o project-hub-mcp ./cmd/project-hub-mcp
```

### 2. 各プロジェクトに `.project-hub.yaml` を作成

```yaml
project:
  id: "my-project"
  name: "プロジェクト名"
  description: "プロジェクトの説明"
  type: "api"  # client / web / api / service など
  tech_stack:
    - "Go"
    - "PostgreSQL"
  repos:
    - name: "main"
      url: "git@github.com:example/my-project.git"
      path: "~/workspace/my-project"
  important_docs:
    - title: "設計書"
      url: "https://example.com/docs"
  principles:
    - "設計原則"
  coding_guidelines:
    - "コーディング規約"
  dependencies:
    - "other-project-id"
  notes:
    - "備考"

# 参照するプロジェクトのパス（そのプロジェクトの情報も取得可能になる）
references:
  - "~/workspace/other-project"
```

### 3. Claude Code の設定

各プロジェクトの `.mcp.json` に追加：

```json
{
  "mcpServers": {
    "project-hub": {
      "command": "/path/to/prj-mcp/project-hub-mcp"
    }
  }
}
```

MCPサーバーはカレントディレクトリの `.project-hub.yaml` を自動で読み込みます。

## 使用例

```
workspace/
├── prize_hunter_app/
│   ├── .project-hub.yaml    # references: [~/workspace/prize-hunter-backend]
│   └── .mcp.json
│
├── prize-hunter-backend/
│   └── .project-hub.yaml    # references: []
│
└── prize-hunter-scraping/
    ├── .project-hub.yaml    # references: [~/workspace/prize-hunter-backend]
    └── .mcp.json
```

`prize_hunter_app` で Claude Code を起動すると：
- 自分自身（prize-hunter-app）の情報
- 参照先（prize-hunter-backend）の情報

両方にアクセスできます。

## 提供ツール

| ツール | 説明 |
|--------|------|
| `list_projects` | プロジェクト一覧（自分 + 参照先）|
| `get_project` | 指定IDのプロジェクト詳細 |
| `search_projects` | キーワード検索 |
| `get_tech_stack` | 技術スタック取得 |
| `get_coding_guidelines` | コーディングガイドライン取得 |
| `get_repos` | リポジトリ情報取得 |
| `get_docs` | ドキュメント取得 |
| `get_principles` | 設計原則取得 |

## ライセンス

MIT License
