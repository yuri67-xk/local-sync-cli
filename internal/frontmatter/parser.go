package frontmatter

import (
	"io"
	"strings"

	"gopkg.in/yaml.v3"
)

// Parser frontmatterパーサー
type Parser struct{}

// NewParser 新しいパーサーを作成
func NewParser() *Parser {
	return &Parser{}
}

// ParseResult パース結果
type ParseResult struct {
	Frontmatter map[string]interface{} // frontmatterの内容
	Content     string                 // frontmatter以降のMarkdownコンテンツ
	StartPos    int                    // frontmatterの開始位置
	EndPos      int                    // frontmatterの終了位置
}

// Parse Markdownからfrontmatterを抽出・パース
func (p *Parser) Parse(markdown string) (*ParseResult, error) {
	// frontmatterを抽出
	result := &ParseResult{
		Frontmatter: make(map[string]interface{}),
	}

	// 先頭の空白を除いたテキストを取得
	trimmed := strings.TrimSpace(markdown)

	// frontmatterの開始位置を検索（先頭にある場合のみ）
	if !strings.HasPrefix(trimmed, "---") {
		// frontmatterがない場合
		result.Content = strings.TrimSpace(markdown)
		result.StartPos = -1
		result.EndPos = -1
		return result, nil
	}

	// 元の文字列での"---"の位置を取得
	startPos := strings.Index(markdown, "---")
	if startPos == -1 {
		// frontmatterがない場合
		result.Content = strings.TrimSpace(markdown)
		result.StartPos = -1
		result.EndPos = -1
		return result, nil
	}

	// 2番目の"---"を検索（frontmatterの終了）
	secondPos := strings.Index(markdown[startPos+3:], "---")
	if secondPos == -1 {
		// frontmatterの終了がない場合、通常のコンテンツとして扱う
		result.Content = strings.TrimSpace(markdown)
		result.StartPos = -1
		result.EndPos = -1
		return result, nil
	}

	endPos := startPos + 3 + secondPos + 3

	// frontmatterの内容を抽出
	fmContent := markdown[startPos+3 : startPos+3+secondPos]

	// YAMLとしてパース
	var fm map[string]interface{}
	if err := yaml.Unmarshal([]byte(fmContent), &fm); err != nil {
		return nil, err
	}

	result.Frontmatter = fm
	result.Content = strings.TrimSpace(markdown[endPos:])
	result.StartPos = startPos
	result.EndPos = endPos

	return result, nil
}

// ParseFile ファイルからfrontmatterをパース
func (p *Parser) ParseFile(r io.Reader) (*ParseResult, error) {
	content, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	return p.Parse(string(content))
}

// GetNotionPageID frontmatterからNotionページIDを取得
func (p *Parser) GetNotionPageID(fm map[string]interface{}) string {
	if notionPageID, ok := fm["notion_page_id"].(string); ok {
		return notionPageID
	}
	return ""
}

// GetTitle frontmatterからタイトルを取得
func (p *Parser) GetTitle(fm map[string]interface{}) string {
	if title, ok := fm["title"].(string); ok {
		return title
	}
	return ""
}

// ExtractFrontmatterOnly frontmatterのみを文字列として抽出
func (p *Parser) ExtractFrontmatterOnly(markdown string) (string, bool) {
	trimmed := strings.TrimSpace(markdown)
	if !strings.HasPrefix(trimmed, "---") {
		return "", false
	}

	startPos := strings.Index(markdown, "---")
	if startPos == -1 {
		return "", false
	}

	secondPos := strings.Index(markdown[startPos+3:], "---")
	if secondPos == -1 {
		return "", false
	}

	endPos := startPos + 3 + secondPos + 3
	return markdown[:endPos], true
}

// HasFrontmatter frontmatterが存在するかチェック
func HasFrontmatter(markdown string) bool {
	// 簡易チェックとして先頭に"---"があるか確認
	return strings.HasPrefix(strings.TrimSpace(markdown), "---")
}

// RemoveFrontmatter frontmatterを削除したコンテンツを取得
func RemoveFrontmatter(markdown string) string {
	result, err := NewParser().Parse(markdown)
	if err != nil {
		return markdown
	}

	return result.Content
}
