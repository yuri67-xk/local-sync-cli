package notion

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/jomei/notionapi"
)

// Client Notion APIクライアントのラッパー
type Client struct {
	client *notionapi.Client
}

// NewClient 新しいNotionクライアントを作成
func NewClient(apiKey string) *Client {
	return &Client{
		client: notionapi.NewClient(notionapi.Token(apiKey)),
	}
}

// CreatePageRequest ページ作成リクエスト
type CreatePageRequest struct {
	Parent     notionapi.Parent          // 親ページ
	Title      string                    // ページタイトル
	Children   []notionapi.Block         // 子ブロック
	Icon       *notionapi.Icon           // アイコン（オプション）
	Cover      *notionapi.Image          // カバー画像（オプション）
	Properties map[string]notionapi.Property // 追加プロパティ（オプション）
}

// UpdatePageRequest ページ更新リクエスト
type UpdatePageRequest struct {
	PageID     string                    // ページID
	Title      string                    // ページタイトル
	Children   []notionapi.Block         // 子ブロック（既存ブロックは削除）
	Icon       *notionapi.Icon           // アイション（オプション）
	Cover      *notionapi.Image          // カバー画像（オプション）
	Properties map[string]notionapi.Property // 追加プロパティ（オプション）
}

// CreatePage 新しいページを作成
func (c *Client) CreatePage(ctx context.Context, req *CreatePageRequest) (*notionapi.Page, error) {
	// ページプロパティの構築
	properties := notionapi.Properties{
		"title": notionapi.TitleProperty{
			Title: []notionapi.RichText{
				{
					Type: notionapi.ObjectTypeText,
					Text: &notionapi.Text{
						Content: req.Title,
					},
				},
			},
		},
	}

	// カスタムプロパティをマージ
	if req.Properties != nil {
		for k, v := range req.Properties {
			properties[k] = v
		}
	}

	// ページ作成リクエスト
	createReq := &notionapi.PageCreateRequest{
		Parent:     req.Parent,
		Properties: properties,
	}

	// アイションを設定
	if req.Icon != nil {
		createReq.Icon = req.Icon
	}

	// カバー画像を設定
	if req.Cover != nil {
		createReq.Cover = req.Cover
	}

	// Notion APIは一度に100ブロックまでしか追加できない
	// 100ブロック以下の場合は作成時に含め、それ以上は作成後に追加
	const batchSize = 100
	var initialChildren []notionapi.Block
	var remainingChildren []notionapi.Block

	if len(req.Children) > 0 {
		if len(req.Children) <= batchSize {
			initialChildren = req.Children
		} else {
			initialChildren = req.Children[:batchSize]
			remainingChildren = req.Children[batchSize:]
		}
		createReq.Children = initialChildren
	}

	page, err := c.client.Page.Create(ctx, createReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create page: %w", err)
	}

	// 残りのブロックをバッチで追加
	if len(remainingChildren) > 0 {
		if err := c.appendBlocks(ctx, string(page.ID), remainingChildren); err != nil {
			return nil, fmt.Errorf("failed to append remaining blocks: %w", err)
		}
	}

	return page, nil
}

// UpdatePage 既存のページを更新
func (c *Client) UpdatePage(ctx context.Context, req *UpdatePageRequest) (*notionapi.Page, error) {
	// タイトルの更新
	titleProp := notionapi.TitleProperty{
		Title: []notionapi.RichText{
			{
				Type: notionapi.ObjectTypeText,
				Text: &notionapi.Text{
					Content: req.Title,
				},
			},
		},
	}

	updateReq := &notionapi.PageUpdateRequest{
		Properties: notionapi.Properties{
			"title": titleProp,
		},
	}

	// アイションを設定
	if req.Icon != nil {
		updateReq.Icon = req.Icon
	}

	// カバー画像を設定
	if req.Cover != nil {
		updateReq.Cover = req.Cover
	}

	// カスタムプロパティをマージ
	if req.Properties != nil {
		for k, v := range req.Properties {
			updateReq.Properties[k] = v
		}
	}

	updatedPage, err := c.client.Page.Update(ctx, notionapi.PageID(req.PageID), updateReq)
	if err != nil {
		return nil, fmt.Errorf("failed to update page: %w", err)
	}

	// 子ブロックの更新（既存ブロックを削除して追加）
	if len(req.Children) > 0 {
		// 既存のブロックをすべて削除
		if err := c.clearPageBlocks(ctx, req.PageID); err != nil {
			return nil, fmt.Errorf("failed to clear page blocks: %w", err)
		}

		// 新しいブロックを追加
		if err := c.appendBlocks(ctx, req.PageID, req.Children); err != nil {
			return nil, fmt.Errorf("failed to append blocks: %w", err)
		}
	}

	return updatedPage, nil
}

// clearPageBlocks ページのすべてのブロックを削除
func (c *Client) clearPageBlocks(ctx context.Context, pageID string) error {
	// ページのブロックを取得（PageIDをBlockIDとして使用）
	blocks, err := c.client.Block.GetChildren(ctx, notionapi.BlockID(pageID), &notionapi.Pagination{
		PageSize: 100,
	})
	if err != nil {
		return fmt.Errorf("failed to list blocks: %w", err)
	}

	// 各ブロックを削除
	for _, block := range blocks.Results {
		if _, err := c.client.Block.Delete(ctx, block.GetID()); err != nil {
			return fmt.Errorf("failed to delete block %s: %w", block.GetID(), err)
		}
	}

	// ページネーションで残りのブロックも削除
	for blocks.HasMore {
		blocks, err = c.client.Block.GetChildren(ctx, notionapi.BlockID(pageID), &notionapi.Pagination{
			PageSize: 100,
			StartCursor: notionapi.Cursor(blocks.NextCursor),
		})
		if err != nil {
			return fmt.Errorf("failed to list blocks: %w", err)
		}

		for _, block := range blocks.Results {
			if _, err := c.client.Block.Delete(ctx, block.GetID()); err != nil {
				return fmt.Errorf("failed to delete block %s: %w", block.GetID(), err)
			}
		}
	}

	return nil
}

// appendBlocks ページにブロックを追加
func (c *Client) appendBlocks(ctx context.Context, pageID string, blocks []notionapi.Block) error {
	// Notion APIは一度に100ブロックまでしか追加できない
	// 100ブロックずつ分割して追加
	const batchSize = 100
	for i := 0; i < len(blocks); i += batchSize {
		end := i + batchSize
		if end > len(blocks) {
			end = len(blocks)
		}

		batch := blocks[i:end]
		appendReq := &notionapi.AppendBlockChildrenRequest{
			Children: batch,
		}
		if _, err := c.client.Block.AppendChildren(ctx, notionapi.BlockID(pageID), appendReq); err != nil {
			return fmt.Errorf("failed to append blocks batch %d-%d: %w", i, end, err)
		}
	}

	return nil
}

// GetPage ページを取得
func (c *Client) GetPage(ctx context.Context, pageID string) (*notionapi.Page, error) {
	page, err := c.client.Page.Get(ctx, notionapi.PageID(pageID))
	if err != nil {
		return nil, fmt.Errorf("failed to get page: %w", err)
	}

	return page, nil
}

// GetPageChildren ページの子ブロックを取得
func (c *Client) GetPageChildren(ctx context.Context, pageID string) ([]notionapi.Block, error) {
	var blocks []notionapi.Block

	pagination := &notionapi.Pagination{
		PageSize: 100,
	}

	for {
		result, err := c.client.Block.GetChildren(ctx, notionapi.BlockID(pageID), pagination)
		if err != nil {
			return nil, fmt.Errorf("failed to list children: %w", err)
		}

		blocks = append(blocks, result.Results...)

		if !result.HasMore {
			break
		}

		pagination.StartCursor = notionapi.Cursor(result.NextCursor)
	}

	return blocks, nil
}

// ExtractPageIDFromURL Notion URLからページIDを抽出
func ExtractPageIDFromURL(urlOrID string) string {
	// 既にUUID形式（32文字の16進数 + ハイフン）の場合はそのまま返す
	uuidPattern := regexp.MustCompile(`^[a-f0-9]{32}(\-[a-f0-9]{4}){4}[a-f0-9]{8}$`)
	if uuidPattern.MatchString(strings.ToLower(strings.ReplaceAll(urlOrID, "-", ""))) {
		// ハイフンなしのUUIDをハイフンありの形式に変換
		return formatUUID(strings.ReplaceAll(urlOrID, "-", ""))
	}

	// URLからUUIDを抽出
	// Notion URL形式: https://www.notion.so/page-title-PAGEID
	// または: https://www.notion.so/PAGEID
	urlPattern := regexp.MustCompile(`([a-f0-9]{32})`)
	matches := urlPattern.FindStringSubmatch(urlOrID)
	if len(matches) > 1 {
		return formatUUID(matches[1])
	}

	// 抽出できない場合は元の値を返す
	return urlOrID
}

// formatUUID 32文字のUUIDをハイフン区切りの形式に変換
func formatUUID(uuid string) string {
	if len(uuid) != 32 {
		return uuid
	}
	return fmt.Sprintf("%s-%s-%s-%s-%s", uuid[0:8], uuid[8:12], uuid[12:16], uuid[16:20], uuid[20:32])
}

// BlockWithChildren ブロックとその子ブロックを保持する構造体
type BlockWithChildren struct {
	Block    notionapi.Block
	Children []BlockWithChildren
}

// GetAllBlocksRecursive ページの全ブロックを再帰的に取得
func (c *Client) GetAllBlocksRecursive(ctx context.Context, pageID string) ([]BlockWithChildren, error) {
	blocks, err := c.GetPageChildren(ctx, pageID)
	if err != nil {
		return nil, fmt.Errorf("failed to get page children: %w", err)
	}

	return c.fetchChildrenRecursive(ctx, blocks)
}

// fetchChildrenRecursive ブロックの子要素を再帰的に取得
func (c *Client) fetchChildrenRecursive(ctx context.Context, blocks []notionapi.Block) ([]BlockWithChildren, error) {
	var result []BlockWithChildren

	for _, block := range blocks {
		bwc := BlockWithChildren{Block: block}

		// HasChildrenがtrueの場合、子ブロックを取得
		if block.GetHasChildren() {
			children, err := c.GetPageChildren(ctx, string(block.GetID()))
			if err != nil {
				return nil, fmt.Errorf("failed to get children for block %s: %w", block.GetID(), err)
			}

			childrenWithChildren, err := c.fetchChildrenRecursive(ctx, children)
			if err != nil {
				return nil, err
			}
			bwc.Children = childrenWithChildren
		}

		result = append(result, bwc)
	}

	return result, nil
}

// GetPageTitle ページのタイトルを取得
func (c *Client) GetPageTitle(ctx context.Context, pageID string) (string, error) {
	page, err := c.GetPage(ctx, pageID)
	if err != nil {
		return "", err
	}

	// titleプロパティからタイトルを抽出
	titleProp, ok := page.Properties["title"]
	if !ok {
		return "", nil
	}

	titleProperty, ok := titleProp.(*notionapi.TitleProperty)
	if !ok {
		return "", nil
	}

	var title strings.Builder
	for _, rt := range titleProperty.Title {
		title.WriteString(rt.PlainText)
	}

	return title.String(), nil
}
