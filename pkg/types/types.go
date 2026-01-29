package types

// Frontmatter Markdownファイルのfrontmatter
type Frontmatter struct {
	NotionPageID string `yaml:"notion_page_id"` // NotionページID（存在すれば更新、なければ新規作成）
}

// SyncConfig 同期設定
type SyncConfig struct {
	APIKey       string // Notion APIキー
	ParentPageID string // 親ページID
	Verbose      bool   // 詳細出力
	DryRun       bool   // ドライラン
}

// SyncResult 同期結果
type SyncResult struct {
	Success      bool   // 成功したか
	PageID       string // 作成/更新されたページID
	PageTitle    string // ページタイトル
	IsCreated    bool   // 新規作成かどうか
	ErrorMessage string // エラーメッセージ（失敗時）
}

// PullConfig pull設定
type PullConfig struct {
	APIKey  string // Notion APIキー
	Verbose bool   // 詳細出力
	DryRun  bool   // ドライラン
	Force   bool   // 確認プロンプトをスキップ
}

// PullResult pull結果
type PullResult struct {
	Success      bool   // 成功したか
	FilePath     string // 更新されたファイルパス
	PageID       string // 取得元のページID
	PageTitle    string // ページタイトル
	ErrorMessage string // エラーメッセージ（失敗時）
}
