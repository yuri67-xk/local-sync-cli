package puller

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/yuri67-xk/local-sync-cli/internal/converter"
	"github.com/yuri67-xk/local-sync-cli/internal/frontmatter"
	"github.com/yuri67-xk/local-sync-cli/internal/notion"
	"github.com/yuri67-xk/local-sync-cli/pkg/types"
)

// Puller Notionページ→ローカルファイル同期器
type Puller struct {
	client           *notion.Client
	config           *types.PullConfig
	reverseConverter *converter.ReverseConverter
	parser           *frontmatter.Parser
}

// NewPuller 新しいPullerを作成
func NewPuller(config *types.PullConfig) *Puller {
	return &Puller{
		client:           notion.NewClient(config.APIKey),
		config:           config,
		reverseConverter: converter.NewReverseConverter(),
		parser:           frontmatter.NewParser(),
	}
}

// PullFile ファイルを同期（Notion→ローカル）
func (p *Puller) PullFile(ctx context.Context, filePath string) (*types.PullResult, error) {
	result := &types.PullResult{FilePath: filePath}

	if p.config.Verbose {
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
	parseResult, err := p.parser.Parse(markdown)
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("failed to parse frontmatter: %v", err)
		return result, fmt.Errorf("failed to parse frontmatter: %w", err)
	}

	// NotionページIDの取得
	notionPageID := p.parser.GetNotionPageID(parseResult.Frontmatter)
	if notionPageID == "" {
		result.ErrorMessage = "no notion_page_id found in frontmatter"
		return result, fmt.Errorf("no notion_page_id found in frontmatter. Run 'local-sync push' first")
	}

	result.PageID = notionPageID

	if p.config.Verbose {
		color.Yellow("Notion Page ID: %s", notionPageID)
	}

	// ページタイトルを取得
	pageTitle, err := p.client.GetPageTitle(ctx, notionPageID)
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("failed to get page title: %v", err)
		return result, fmt.Errorf("failed to get page title: %w", err)
	}
	result.PageTitle = pageTitle

	if p.config.Verbose {
		color.Yellow("Page Title: %s", pageTitle)
	}

	// Notionからブロックを取得
	blocks, err := p.client.GetAllBlocksRecursive(ctx, notionPageID)
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("failed to get blocks from Notion: %v", err)
		return result, fmt.Errorf("failed to get blocks from Notion: %w", err)
	}

	if p.config.Verbose {
		color.Yellow("Retrieved %d top-level blocks from Notion", len(blocks))
	}

	// Notion→Markdown変換
	newContent, err := p.reverseConverter.Convert(blocks)
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("failed to convert blocks to markdown: %v", err)
		return result, fmt.Errorf("failed to convert blocks to markdown: %w", err)
	}

	// 未対応ブロックの警告
	unsupportedBlocks := p.reverseConverter.GetUnsupportedBlocks()
	if len(unsupportedBlocks) > 0 {
		uniqueBlocks := unique(unsupportedBlocks)
		color.Yellow("Warning: Unsupported block types: %s", strings.Join(uniqueBlocks, ", "))
	}

	// frontmatterを保持して新しいコンテンツを構築
	var finalContent string
	if fmStr, ok := p.parser.ExtractFrontmatterOnly(markdown); ok {
		finalContent = fmStr + "\n\n" + strings.TrimSpace(newContent) + "\n"
	} else {
		// frontmatterがない場合は notion_page_id を追加
		finalContent = fmt.Sprintf("---\nnotion_page_id: %s\n---\n\n%s\n", notionPageID, strings.TrimSpace(newContent))
	}

	if p.config.DryRun {
		color.Yellow("Dry run: Would update '%s' with content from Notion page '%s'", filePath, pageTitle)
		if p.config.Verbose {
			color.Yellow("New content preview:\n%s", finalContent[:min(500, len(finalContent))])
		}
		result.Success = true
		return result, nil
	}

	// 確認プロンプト（--force でスキップ）
	if !p.config.Force {
		color.Cyan("This will overwrite '%s' with content from Notion page '%s'.", filePath, pageTitle)
		fmt.Print("Continue? [y/N]: ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))
		if input != "y" && input != "yes" {
			color.Yellow("Cancelled.")
			result.ErrorMessage = "cancelled by user"
			return result, nil
		}
	}

	// ファイルに書き込み
	if err := os.WriteFile(filePath, []byte(finalContent), 0644); err != nil {
		result.ErrorMessage = fmt.Sprintf("failed to write file: %v", err)
		return result, fmt.Errorf("failed to write file: %w", err)
	}

	result.Success = true
	return result, nil
}

// ValidatePullConfig pull設定を検証
func ValidatePullConfig(config *types.PullConfig) error {
	if config.APIKey == "" {
		return fmt.Errorf("API key is required")
	}
	return nil
}

// unique 重複を除去
func unique(strs []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, s := range strs {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}

// min 小さい方を返す
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
