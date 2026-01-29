package converter

import (
	"fmt"
	"strings"

	"github.com/jomei/notionapi"
	"github.com/yuri67-xk/local-sync-cli/internal/notion"
)

// ReverseConverter Notion→Markdown変換器
type ReverseConverter struct {
	unsupportedBlocks []string // 警告用：未対応ブロック一覧
}

// NewReverseConverter 新しいReverseConverterを作成
func NewReverseConverter() *ReverseConverter {
	return &ReverseConverter{}
}

// Convert NotionブロックをMarkdownに変換
func (c *ReverseConverter) Convert(blocks []notion.BlockWithChildren) (string, error) {
	var sb strings.Builder
	c.unsupportedBlocks = nil

	for _, bwc := range blocks {
		markdown, err := c.convertBlock(bwc, 0)
		if err != nil {
			return "", err
		}
		sb.WriteString(markdown)
	}

	return sb.String(), nil
}

// GetUnsupportedBlocks 変換中に検出された未対応ブロックを取得
func (c *ReverseConverter) GetUnsupportedBlocks() []string {
	return c.unsupportedBlocks
}

// convertBlock ブロックをMarkdownに変換
func (c *ReverseConverter) convertBlock(bwc notion.BlockWithChildren, depth int) (string, error) {
	block := bwc.Block
	indent := strings.Repeat("  ", depth)

	switch b := block.(type) {
	case *notionapi.Heading1Block:
		return fmt.Sprintf("# %s\n\n", c.richTextToMarkdown(b.Heading1.RichText)), nil

	case *notionapi.Heading2Block:
		return fmt.Sprintf("## %s\n\n", c.richTextToMarkdown(b.Heading2.RichText)), nil

	case *notionapi.Heading3Block:
		return fmt.Sprintf("### %s\n\n", c.richTextToMarkdown(b.Heading3.RichText)), nil

	case *notionapi.ParagraphBlock:
		text := c.richTextToMarkdown(b.Paragraph.RichText)
		if text == "" {
			return "\n", nil
		}
		result := fmt.Sprintf("%s%s\n\n", indent, text)
		// 子ブロックがある場合は追加
		if len(bwc.Children) > 0 {
			childContent, err := c.convertChildren(bwc.Children, depth+1)
			if err != nil {
				return "", err
			}
			result += childContent
		}
		return result, nil

	case *notionapi.BulletedListItemBlock:
		text := c.richTextToMarkdown(b.BulletedListItem.RichText)
		result := fmt.Sprintf("%s- %s\n", indent, text)
		// 子ブロック（ネストリスト）がある場合
		if len(bwc.Children) > 0 {
			childContent, err := c.convertChildren(bwc.Children, depth+1)
			if err != nil {
				return "", err
			}
			result += childContent
		}
		return result, nil

	case *notionapi.NumberedListItemBlock:
		text := c.richTextToMarkdown(b.NumberedListItem.RichText)
		result := fmt.Sprintf("%s1. %s\n", indent, text)
		// 子ブロック（ネストリスト）がある場合
		if len(bwc.Children) > 0 {
			childContent, err := c.convertChildren(bwc.Children, depth+1)
			if err != nil {
				return "", err
			}
			result += childContent
		}
		return result, nil

	case *notionapi.ToDoBlock:
		checkbox := "[ ]"
		if b.ToDo.Checked {
			checkbox = "[x]"
		}
		text := c.richTextToMarkdown(b.ToDo.RichText)
		result := fmt.Sprintf("%s- %s %s\n", indent, checkbox, text)
		// 子ブロックがある場合
		if len(bwc.Children) > 0 {
			childContent, err := c.convertChildren(bwc.Children, depth+1)
			if err != nil {
				return "", err
			}
			result += childContent
		}
		return result, nil

	case *notionapi.CodeBlock:
		lang := b.Code.Language
		if lang == "plain text" {
			lang = ""
		}
		code := c.richTextToPlainText(b.Code.RichText)
		return fmt.Sprintf("```%s\n%s```\n\n", lang, code), nil

	case *notionapi.QuoteBlock:
		text := c.richTextToMarkdown(b.Quote.RichText)
		lines := strings.Split(text, "\n")
		var quotedLines []string
		for _, line := range lines {
			quotedLines = append(quotedLines, fmt.Sprintf("> %s", line))
		}
		result := strings.Join(quotedLines, "\n") + "\n\n"
		// 子ブロックがある場合
		if len(bwc.Children) > 0 {
			childContent, err := c.convertChildren(bwc.Children, depth+1)
			if err != nil {
				return "", err
			}
			// 引用内の子ブロックも引用として扱う
			childLines := strings.Split(strings.TrimSuffix(childContent, "\n"), "\n")
			for _, line := range childLines {
				result += fmt.Sprintf("> %s\n", line)
			}
			result += "\n"
		}
		return result, nil

	case *notionapi.DividerBlock:
		return "---\n\n", nil

	case *notionapi.TableBlock:
		return c.convertTable(bwc), nil

	case *notionapi.ImageBlock:
		var url string
		if b.Image.Type == notionapi.FileTypeExternal {
			url = b.Image.External.URL
		} else if b.Image.Type == notionapi.FileTypeFile {
			url = b.Image.File.URL
		}
		caption := c.richTextToPlainText(b.Image.Caption)
		if caption == "" {
			caption = "image"
		}
		return fmt.Sprintf("![%s](%s)\n\n", caption, url), nil

	case *notionapi.BookmarkBlock:
		url := b.Bookmark.URL
		caption := c.richTextToPlainText(b.Bookmark.Caption)
		if caption == "" {
			caption = url
		}
		return fmt.Sprintf("[%s](%s)\n\n", caption, url), nil

	case *notionapi.CalloutBlock:
		// Calloutは引用ブロックとして変換（警告を記録）
		c.unsupportedBlocks = append(c.unsupportedBlocks, "callout")
		text := c.richTextToMarkdown(b.Callout.RichText)
		return fmt.Sprintf("> %s\n\n", text), nil

	case *notionapi.ToggleBlock:
		// Toggleは見出しとして変換（警告を記録）
		c.unsupportedBlocks = append(c.unsupportedBlocks, "toggle")
		text := c.richTextToMarkdown(b.Toggle.RichText)
		result := fmt.Sprintf("**%s**\n\n", text)
		if len(bwc.Children) > 0 {
			childContent, err := c.convertChildren(bwc.Children, depth)
			if err != nil {
				return "", err
			}
			result += childContent
		}
		return result, nil

	default:
		// 未対応のブロックタイプ
		blockType := string(block.GetType())
		c.unsupportedBlocks = append(c.unsupportedBlocks, blockType)
		return fmt.Sprintf("<!-- Unsupported block type: %s -->\n\n", blockType), nil
	}
}

// convertChildren 子ブロックをMarkdownに変換
func (c *ReverseConverter) convertChildren(children []notion.BlockWithChildren, depth int) (string, error) {
	var sb strings.Builder
	for _, child := range children {
		markdown, err := c.convertBlock(child, depth)
		if err != nil {
			return "", err
		}
		sb.WriteString(markdown)
	}
	return sb.String(), nil
}

// convertTable テーブルをMarkdownに変換
func (c *ReverseConverter) convertTable(bwc notion.BlockWithChildren) string {
	if len(bwc.Children) == 0 {
		return ""
	}

	var rows [][]string
	for _, child := range bwc.Children {
		if rowBlock, ok := child.Block.(*notionapi.TableRowBlock); ok {
			var cells []string
			for _, cell := range rowBlock.TableRow.Cells {
				cells = append(cells, c.richTextToMarkdown(cell))
			}
			rows = append(rows, cells)
		}
	}

	if len(rows) == 0 {
		return ""
	}

	var sb strings.Builder

	// ヘッダー行
	sb.WriteString("| ")
	sb.WriteString(strings.Join(rows[0], " | "))
	sb.WriteString(" |\n")

	// セパレーター
	sb.WriteString("|")
	for range rows[0] {
		sb.WriteString(" --- |")
	}
	sb.WriteString("\n")

	// データ行
	for i := 1; i < len(rows); i++ {
		sb.WriteString("| ")
		sb.WriteString(strings.Join(rows[i], " | "))
		sb.WriteString(" |\n")
	}
	sb.WriteString("\n")

	return sb.String()
}

// richTextToMarkdown RichTextをMarkdownに変換
func (c *ReverseConverter) richTextToMarkdown(richTexts []notionapi.RichText) string {
	var parts []string

	for _, rt := range richTexts {
		text := rt.PlainText

		// アノテーションを適用
		if rt.Annotations != nil {
			if rt.Annotations.Code {
				text = fmt.Sprintf("`%s`", text)
			}
			if rt.Annotations.Bold {
				text = fmt.Sprintf("**%s**", text)
			}
			if rt.Annotations.Italic {
				text = fmt.Sprintf("*%s*", text)
			}
			if rt.Annotations.Strikethrough {
				text = fmt.Sprintf("~~%s~~", text)
			}
		}

		// リンクを適用
		if rt.Text != nil && rt.Text.Link != nil {
			text = fmt.Sprintf("[%s](%s)", text, rt.Text.Link.Url)
		}

		parts = append(parts, text)
	}

	return strings.Join(parts, "")
}

// richTextToPlainText RichTextをプレーンテキストに変換
func (c *ReverseConverter) richTextToPlainText(richTexts []notionapi.RichText) string {
	var parts []string
	for _, rt := range richTexts {
		parts = append(parts, rt.PlainText)
	}
	return strings.Join(parts, "")
}
