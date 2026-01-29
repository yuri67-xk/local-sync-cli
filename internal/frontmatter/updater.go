package frontmatter

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Updater frontmatter更新器
type Updater struct{}

// NewUpdater 新しいアップデーターを作成
func NewUpdater() *Updater {
	return &Updater{}
}

// UpdateNotionPageID ファイルのfrontmatterにNotionページIDを書き込む
func (u *Updater) UpdateNotionPageID(filePath string, pageID string) error {
	// ファイルを読み込む
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	markdown := string(content)

	// frontmatterをパース
	parser := NewParser()
	result, err := parser.Parse(markdown)
	if err != nil {
		return fmt.Errorf("failed to parse frontmatter: %w", err)
	}

	// 新しいfrontmatterを構築
	newFrontmatter := make(map[string]interface{})
	for k, v := range result.Frontmatter {
		newFrontmatter[k] = v
	}
	newFrontmatter["notion_page_id"] = pageID

	// frontmatterをYAMLにシリアライズ
	fmYAML, err := yaml.Marshal(newFrontmatter)
	if err != nil {
		return fmt.Errorf("failed to marshal frontmatter: %w", err)
	}

	// 新しいコンテンツを構築
	var newContent string
	if result.StartPos >= 0 {
		// 既存のfrontmatterを置換
		newContent = fmt.Sprintf("---\n%s---\n\n%s", string(fmYAML), result.Content)
	} else {
		// 新規にfrontmatterを追加
		newContent = fmt.Sprintf("---\n%s---\n\n%s", string(fmYAML), strings.TrimSpace(markdown))
	}

	// ファイルに書き戻す
	if err := os.WriteFile(filePath, []byte(newContent), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// UpdateNotionPageIDInMemory メモリ上のMarkdownにNotionページIDを書き込む
func (u *Updater) UpdateNotionPageIDInMemory(markdown string, pageID string) (string, error) {
	// frontmatterをパース
	parser := NewParser()
	result, err := parser.Parse(markdown)
	if err != nil {
		return "", fmt.Errorf("failed to parse frontmatter: %w", err)
	}

	// 新しいfrontmatterを構築
	newFrontmatter := make(map[string]interface{})
	for k, v := range result.Frontmatter {
		newFrontmatter[k] = v
	}
	newFrontmatter["notion_page_id"] = pageID

	// frontmatterをYAMLにシリアライズ
	fmYAML, err := yaml.Marshal(newFrontmatter)
	if err != nil {
		return "", fmt.Errorf("failed to marshal frontmatter: %w", err)
	}

	// 新しいコンテンツを構築
	var newContent string
	if result.StartPos >= 0 {
		// 既存のfrontmatterを置換
		newContent = fmt.Sprintf("---\n%s---\n\n%s", string(fmYAML), result.Content)
	} else {
		// 新規にfrontmatterを追加
		newContent = fmt.Sprintf("---\n%s---\n\n%s", string(fmYAML), strings.TrimSpace(markdown))
	}

	return newContent, nil
}

// UpdateMultipleFields 複数のフィールドを一度に更新
func (u *Updater) UpdateMultipleFields(filePath string, fields map[string]interface{}) error {
	// ファイルを読み込む
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	markdown := string(content)

	// frontmatterをパース
	parser := NewParser()
	result, err := parser.Parse(markdown)
	if err != nil {
		return fmt.Errorf("failed to parse frontmatter: %w", err)
	}

	// 新しいfrontmatterを構築
	newFrontmatter := make(map[string]interface{})
	if result.StartPos >= 0 {
		// 既存のfrontmatterをベースに
		for k, v := range result.Frontmatter {
			newFrontmatter[k] = v
		}
	}
	// 新しいフィールドで上書き/追加
	for k, v := range fields {
		newFrontmatter[k] = v
	}

	// frontmatterをYAMLにシリアライズ
	fmYAML, err := yaml.Marshal(newFrontmatter)
	if err != nil {
		return fmt.Errorf("failed to marshal frontmatter: %w", err)
	}

	// 新しいコンテンツを構築
	var newContent string
	if result.StartPos >= 0 {
		// 既存のfrontmatterを置換
		newContent = fmt.Sprintf("---\n%s---\n\n%s", string(fmYAML), result.Content)
	} else {
		// 新規にfrontmatterを追加
		newContent = fmt.Sprintf("---\n%s---\n\n%s", string(fmYAML), strings.TrimSpace(markdown))
	}

	// ファイルに書き戻す
	if err := os.WriteFile(filePath, []byte(newContent), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
