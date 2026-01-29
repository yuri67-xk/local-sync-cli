package syncer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"github.com/jomei/notionapi"
	"github.com/yuri67-xk/notion-syncer-cli/internal/converter"
	"github.com/yuri67-xk/notion-syncer-cli/internal/frontmatter"
	"github.com/yuri67-xk/notion-syncer-cli/internal/notion"
	"github.com/yuri67-xk/notion-syncer-cli/pkg/types"
)

// Syncer シングルファイル同期器
type Syncer struct {
	client    *notion.Client
	config    *types.SyncConfig
	converter *converter.Converter
	parser    *frontmatter.Parser
	updater   *frontmatter.Updater
}

// NewSyncer 新しいSyncerを作成
func NewSyncer(config *types.SyncConfig) *Syncer {
	return &Syncer{
		client:    notion.NewClient(config.APIKey),
		config:    config,
		converter: converter.NewConverter(),
		parser:    frontmatter.NewParser(),
		updater:   frontmatter.NewUpdater(),
	}
}

// SyncFile ファイルを同期
func (s *Syncer) SyncFile(ctx context.Context, filePath string) (*types.SyncResult, error) {
	result := &types.SyncResult{}

	if s.config.Verbose {
		color.Yellow("Reading file: %s", filePath)
	}

	// ファイル読み込み
	content, err := os.ReadFile(filePath)
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("failed to read file: %v", err)
		return result, fmt.Errorf("failed to read file: %w", err)
	}

	markdown := string(content)

	// frontmatterパース
	parseResult, err := s.parser.Parse(markdown)
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("failed to parse frontmatter: %v", err)
		return result, fmt.Errorf("failed to parse frontmatter: %w", err)
	}

	// NotionページIDの取得
	notionPageID := s.parser.GetNotionPageID(parseResult.Frontmatter)

	// タイトルの取得（frontmatterまたはMarkdownから）
	title := s.parser.GetTitle(parseResult.Frontmatter)
	if title == "" {
		title = s.converter.ExtractTitle(parseResult.Content)
	}

	if s.config.Verbose {
		color.Yellow("Title: %s", title)
		if notionPageID != "" {
			color.Yellow("Existing Notion Page ID: %s", notionPageID)
		} else {
			color.Yellow("No existing page ID, will create new page")
		}
	}

	// Markdown→Notionブロック変換
	blocks, err := s.converter.Convert(parseResult.Content)
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("failed to convert markdown: %v", err)
		return result, fmt.Errorf("failed to convert markdown: %w", err)
	}

	if s.config.Verbose {
		color.Yellow("Converted %d blocks", len(blocks))
	}

	if s.config.DryRun {
		color.Yellow("Dry run: Would sync '%s' with %d blocks", title, len(blocks))
		result.Success = true
		result.PageTitle = title
		return result, nil
	}

	var pageID string
	var isCreated bool

	if notionPageID != "" {
		// 既存ページを更新
		if s.config.Verbose {
			color.Yellow("Updating existing page: %s", notionPageID)
		}

		updateReq := &notion.UpdatePageRequest{
			PageID:   notionPageID,
			Title:    title,
			Children: blocks,
		}

		page, err := s.client.UpdatePage(ctx, updateReq)
		if err != nil {
			result.ErrorMessage = fmt.Sprintf("failed to update page: %v", err)
			return result, fmt.Errorf("failed to update page: %w", err)
		}

		pageID = string(page.ID)
		isCreated = false
		color.Green("Updated page: %s", pageID)
	} else {
		// 新規ページを作成
		if s.config.Verbose {
			color.Yellow("Creating new page under parent: %s", s.config.ParentPageID)
		}

		createReq := &notion.CreatePageRequest{
			Parent: notionapi.Parent{
				Type:   notionapi.ParentTypePageID,
				PageID: notionapi.PageID(s.config.ParentPageID),
			},
			Title:    title,
			Children: blocks,
		}

		page, err := s.client.CreatePage(ctx, createReq)
		if err != nil {
			result.ErrorMessage = fmt.Sprintf("failed to create page: %v", err)
			return result, fmt.Errorf("failed to create page: %w", err)
		}

		pageID = string(page.ID)
		isCreated = true
		color.Green("Created page: %s", pageID)

		// frontmatterにpage_idを書き戻し
		if err := s.updater.UpdateNotionPageID(filePath, pageID); err != nil {
			color.Red("Warning: failed to update frontmatter with page ID: %v", err)
			// エラーでも続行（ページは作成されている）
		} else {
			if s.config.Verbose {
				color.Green("Updated frontmatter with page ID")
			}
		}
	}

	result.Success = true
	result.PageID = pageID
	result.PageTitle = title
	result.IsCreated = isCreated

	return result, nil
}

// ExtractTitleFromMarkdown Markdownからタイトルを抽出
func (s *Syncer) ExtractTitleFromMarkdown(markdown string) string {
	// frontmatterからタイトルを取得
	parser := frontmatter.NewParser()
	result, err := parser.Parse(markdown)
	if err == nil {
		if title := parser.GetTitle(result.Frontmatter); title != "" {
			return title
		}
	}

	// Markdownの最初のH1見出しを取得
	converter := converter.NewConverter()
	title := converter.ExtractTitle(markdown)
	if title != "" && title != "Untitled" {
		return title
	}

	// ファイル名をタイトルにする
	return "Untitled"
}

// GetDefaultTitleFromPath ファイルパスからデフォルトタイトルを取得
func GetDefaultTitleFromPath(filePath string) string {
	base := filepath.Base(filePath)
	ext := filepath.Ext(base)
	title := strings.TrimSuffix(base, ext)

	// アンダースコアをスペースに、ハイフンをスペースに変換
	title = strings.ReplaceAll(title, "_", " ")
	title = strings.ReplaceAll(title, "-", " ")

	// タイトルケースに変換（最初の文字を大文字に）
	if len(title) > 0 {
		title = strings.ToUpper(title[:1]) + title[1:]
	}

	return title
}

// ValidateSyncConfig 同期設定を検証
func ValidateSyncConfig(config *types.SyncConfig) error {
	if config.APIKey == "" {
		return fmt.Errorf("API key is required")
	}
	if config.ParentPageID == "" {
		return fmt.Errorf("parent page ID is required")
	}
	return nil
}
