package converter

import (
	"fmt"
	"strings"

	"github.com/jomei/notionapi"
	"github.com/yuin/goldmark"
	ast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	extast "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

// Converter Markdown→Notionブロック変換器
type Converter struct {
	md        goldmark.Markdown
	listStack []*ast.List // リストの階層を追跡
}

// NewConverter 新しいコンバーターを作成
func NewConverter() *Converter {
	md := goldmark.New(
		goldmark.WithExtensions(extension.Table),
	)

	return &Converter{
		md: md,
	}
}

// Convert MarkdownをNotionブロックに変換
func (c *Converter) Convert(markdown string) ([]notionapi.Block, error) {
	var blocks []notionapi.Block

	// Markdownをパース
	parser := c.md.Parser()
	root := parser.Parse(text.NewReader([]byte(markdown)))

	// ASTを走査してブロックを生成
	if err := ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			// 終了時の処理
			if _, ok := node.(*ast.List); ok {
				// リスト終了時にスタックから削除
				if len(c.listStack) > 0 {
					c.listStack = c.listStack[:len(c.listStack)-1]
				}
			}
			return ast.WalkContinue, nil
		}

		// ルートノードはスキップ
		if _, ok := node.(*ast.Document); ok {
			return ast.WalkContinue, nil
		}

		// リストは特別処理
		if list, ok := node.(*ast.List); ok {
			c.listStack = append(c.listStack, list)
			listBlocks, err := c.convertList(list, markdown)
			if err != nil {
				return ast.WalkStop, fmt.Errorf("failed to convert list: %w", err)
			}
			blocks = append(blocks, listBlocks...)
			return ast.WalkContinue, nil
		}

		block, err := c.convertNode(node, markdown)
		if err != nil {
			return ast.WalkStop, fmt.Errorf("failed to convert node: %w", err)
		}

		if block != nil {
			blocks = append(blocks, block)
		}

		return ast.WalkContinue, nil
	}); err != nil {
		return nil, err
	}

	return blocks, nil
}

// convertNode ASTノードをNotionブロックに変換
func (c *Converter) convertNode(node ast.Node, source string) (notionapi.Block, error) {
	sourceBytes := []byte(source)

	switch n := node.(type) {
	case *ast.Heading:
		return c.convertHeading(n, sourceBytes)
	case *ast.Paragraph:
		return c.convertParagraph(n, sourceBytes)
	case *ast.FencedCodeBlock:
		return c.convertFencedCodeBlock(n, sourceBytes)
	case *ast.Blockquote:
		return c.convertBlockquote(n, sourceBytes)
	case *ast.ThematicBreak:
		return c.convertDivider()
	case *ast.CodeBlock:
		return c.convertIndentedCodeBlock(n, sourceBytes)
	case *extast.Table:
		return c.convertTable(n, sourceBytes)
	default:
		// サポートされていないノードはスキップ
		return nil, nil
	}
}

// convertHeading 見出しを変換
func (c *Converter) convertHeading(h *ast.Heading, source []byte) (notionapi.Block, error) {
	// richTextを作成（インライン装飾対応）
	richText := c.extractInlineText(h, source)

	// 見出しレベルをNotionのブロックタイプにマッピング
	level := h.Level
	if level < 1 {
		level = 1
	}

	switch level {
	case 1:
		return notionapi.Heading1Block{
			BasicBlock: notionapi.BasicBlock{
				Object: notionapi.ObjectTypeBlock,
				Type:   notionapi.BlockTypeHeading1,
			},
			Heading1: notionapi.Heading{RichText: richText},
		}, nil
	case 2:
		return notionapi.Heading2Block{
			BasicBlock: notionapi.BasicBlock{
				Object: notionapi.ObjectTypeBlock,
				Type:   notionapi.BlockTypeHeading2,
			},
			Heading2: notionapi.Heading{RichText: richText},
		}, nil
	case 3:
		return notionapi.Heading3Block{
			BasicBlock: notionapi.BasicBlock{
				Object: notionapi.ObjectTypeBlock,
				Type:   notionapi.BlockTypeHeading3,
			},
			Heading3: notionapi.Heading{RichText: richText},
		}, nil
	default:
		// H4以上はBold段落として変換
		for i := range richText {
			if richText[i].Annotations == nil {
				richText[i].Annotations = &notionapi.Annotations{}
			}
			richText[i].Annotations.Bold = true
		}
		return notionapi.ParagraphBlock{
			BasicBlock: notionapi.BasicBlock{
				Object: notionapi.ObjectTypeBlock,
				Type:   notionapi.BlockTypeParagraph,
			},
			Paragraph: notionapi.Paragraph{
				RichText: richText,
			},
		}, nil
	}
}

// convertParagraph 段落を変換
func (c *Converter) convertParagraph(p *ast.Paragraph, source []byte) (notionapi.Block, error) {
	richText := c.extractInlineText(p, source)

	// 空の段落はスキップ
	if len(richText) == 0 || (len(richText) == 1 && richText[0].Text != nil && strings.TrimSpace(richText[0].Text.Content) == "") {
		return nil, nil
	}

	return notionapi.ParagraphBlock{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeParagraph,
		},
		Paragraph: notionapi.Paragraph{
			RichText: richText,
		},
	}, nil
}

// convertFencedCodeBlock フェンス付きコードブロックを変換
func (c *Converter) convertFencedCodeBlock(cb *ast.FencedCodeBlock, source []byte) (notionapi.Block, error) {
	// コードの言語を取得
	language := "plain text"
	if lang := cb.Language(source); len(lang) > 0 {
		language = string(lang)
	}

	// 言語が空またはNotionがサポートしていない場合、plain textにフォールバック
	language = c.normalizeLanguage(language)

	// コードの内容を取得
	lines := cb.Lines()
	var codeLines []string
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		codeLines = append(codeLines, string(line.Value(source)))
	}
	code := strings.Join(codeLines, "")

	return notionapi.CodeBlock{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeCode,
		},
		Code: notionapi.Code{
			RichText: []notionapi.RichText{
				{
					Type: notionapi.ObjectTypeText,
					Text: &notionapi.Text{
						Content: code,
					},
				},
			},
			Language: language,
		},
	}, nil
}

// convertIndentedCodeBlock インデント付きコードブロックを変換
func (c *Converter) convertIndentedCodeBlock(cb *ast.CodeBlock, source []byte) (notionapi.Block, error) {
	lines := cb.Lines()
	var codeLines []string
	for i := 0; i < lines.Len(); i++ {
		line := lines.At(i)
		codeLines = append(codeLines, string(line.Value(source)))
	}
	code := strings.Join(codeLines, "")

	return notionapi.CodeBlock{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeCode,
		},
		Code: notionapi.Code{
			RichText: []notionapi.RichText{
				{
					Type: notionapi.ObjectTypeText,
					Text: &notionapi.Text{
						Content: code,
					},
				},
			},
			Language: "plain text",
		},
	}, nil
}

// convertBlockquote 引用を変換
func (c *Converter) convertBlockquote(bq *ast.Blockquote, source []byte) (notionapi.Block, error) {
	richText := c.extractInlineText(bq, source)

	return notionapi.QuoteBlock{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeQuote,
		},
		Quote: notionapi.Quote{
			RichText: richText,
		},
	}, nil
}

// convertDivider 区切り線を変換
func (c *Converter) convertDivider() (notionapi.Block, error) {
	return notionapi.DividerBlock{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeDivider,
		},
	}, nil
}

// TableRowData テーブル行のデータ
type TableRowData struct {
	Cells [][]notionapi.RichText
}

// convertTable テーブルを変換
func (c *Converter) convertTable(table *extast.Table, source []byte) (notionapi.Block, error) {
	// まず全行を収集してセル数を確認
	var allRows []TableRowData
	maxWidth := 0

	// ヘッダー行とデータ行を処理
	for child := table.FirstChild(); child != nil; child = child.NextSibling() {
		switch row := child.(type) {
		case *extast.TableHeader:
			// TableHeaderは直接TableCellを含む（TableRowではない）
			cells := c.extractTableCellsFromNode(row, source)
			if len(cells) > maxWidth {
				maxWidth = len(cells)
			}
			allRows = append(allRows, TableRowData{Cells: cells})
		case *extast.TableRow:
			cells := c.extractTableRowCells(row, source)
			if len(cells) > maxWidth {
				maxWidth = len(cells)
			}
			allRows = append(allRows, TableRowData{Cells: cells})
		}
	}

	if maxWidth == 0 || len(allRows) == 0 {
		return nil, nil
	}

	// 全行のセル数をmaxWidthに揃える
	var rows []notionapi.Block
	for _, rowData := range allRows {
		rowCells := rowData.Cells
		// セル数が足りない場合は空セルで埋める
		for len(rowCells) < maxWidth {
			rowCells = append(rowCells, []notionapi.RichText{
				{
					Type: notionapi.ObjectTypeText,
					Text: &notionapi.Text{Content: ""},
				},
			})
		}
		// セル数が多すぎる場合は切り詰める
		if len(rowCells) > maxWidth {
			rowCells = rowCells[:maxWidth]
		}

		rows = append(rows, notionapi.TableRowBlock{
			BasicBlock: notionapi.BasicBlock{
				Object: notionapi.ObjectTypeBlock,
				Type:   notionapi.BlockTypeTableRowBlock,
			},
			TableRow: notionapi.TableRow{
				Cells: rowCells,
			},
		})
	}

	// Notion TableBlock を作成
	return notionapi.TableBlock{
		BasicBlock: notionapi.BasicBlock{
			Object: notionapi.ObjectTypeBlock,
			Type:   notionapi.BlockTypeTableBlock,
		},
		Table: notionapi.Table{
			TableWidth:      maxWidth,
			HasColumnHeader: true,
			HasRowHeader:    false,
			Children:        rows,
		},
	}, nil
}

// extractTableRowCells テーブル行からセルを抽出
func (c *Converter) extractTableRowCells(row *extast.TableRow, source []byte) [][]notionapi.RichText {
	return c.extractTableCellsFromNode(row, source)
}

// extractTableCellsFromNode ノードからテーブルセルを抽出（TableHeader/TableRow両対応）
func (c *Converter) extractTableCellsFromNode(node ast.Node, source []byte) [][]notionapi.RichText {
	var cells [][]notionapi.RichText

	for cell := node.FirstChild(); cell != nil; cell = cell.NextSibling() {
		if tableCell, ok := cell.(*extast.TableCell); ok {
			richText := c.extractInlineText(tableCell, source)
			if len(richText) == 0 {
				richText = []notionapi.RichText{
					{
						Type: notionapi.ObjectTypeText,
						Text: &notionapi.Text{Content: ""},
					},
				}
			}
			cells = append(cells, richText)
		}
	}

	return cells
}

// convertList リストを変換
func (c *Converter) convertList(list *ast.List, source string) ([]notionapi.Block, error) {
	var blocks []notionapi.Block

	// リストの種類を判定
	isNumbered := list.IsOrdered()

	// 各リストアイテムを処理
	for child := list.FirstChild(); child != nil; child = child.NextSibling() {
		if item, ok := child.(*ast.ListItem); ok {
			// ToDoチェックボックスの状態を判定
			isTodo, checked := c.isTodoListItem(item, []byte(source))

			itemBlocks, err := c.convertListItem(item, []byte(source), isNumbered, isTodo, checked)
			if err != nil {
				return nil, err
			}
			blocks = append(blocks, itemBlocks...)
		}
	}

	return blocks, nil
}

// isTodoListItem リストアイテムがToDoかどうかを判定
func (c *Converter) isTodoListItem(item *ast.ListItem, source []byte) (bool, bool) {
	// 最初の段落をチェック
	firstChild := item.FirstChild()
	if firstChild == nil {
		return false, false
	}

	// テキストノードを探して [x] や [ ] をチェック
	for child := firstChild.FirstChild(); child != nil; child = child.NextSibling() {
		if textNode, ok := child.(*ast.Text); ok {
			text := string(textNode.Value(source))
			// 先頭にチェックボックスパターンがあるかチェック
			if strings.HasPrefix(strings.TrimSpace(text), "[ ]") ||
			   strings.HasPrefix(strings.TrimSpace(text), "[x]") ||
			   strings.HasPrefix(strings.TrimSpace(text), "[X]") {
				return true, strings.Contains(strings.ToUpper(text), "[X]")
			}
		}
	}

	return false, false
}

// convertListItem リストアイテムを変換
func (c *Converter) convertListItem(item *ast.ListItem, source []byte, isNumbered, isTodo bool, checked bool) ([]notionapi.Block, error) {
	// ListItem の中のテキストノードからテキストを抽出
	// goldmarkのASTでは、ListItemのテキストは子要素（ParagraphまたはTextBlock）に含まれる
	// 最初の子ノードがテキストを含む
	textNode := item.FirstChild()
	if textNode != nil {
		// 子ノードが存在する場合はそれを使用
		// （Paragraph、TextBlock、またはその他のテキストコンテナ）
	} else {
		// 子ノードがない場合はListItem自体を使用
		textNode = item
	}
	richText := c.extractInlineText(textNode, source)

	// rich_textが空の場合、空のテキストを含める（Notion APIはnullを許容しない）
	if len(richText) == 0 {
		richText = []notionapi.RichText{
			{
				Type: notionapi.ObjectTypeText,
				Text: &notionapi.Text{
					Content: "",
				},
			},
		}
	}

	if isTodo {
		// ToDoブロック
		return []notionapi.Block{
			notionapi.ToDoBlock{
				BasicBlock: notionapi.BasicBlock{
					Object: notionapi.ObjectTypeBlock,
					Type:   notionapi.BlockTypeToDo,
				},
				ToDo: notionapi.ToDo{
					RichText: richText,
					Checked:  checked,
				},
			},
		}, nil
	} else if isNumbered {
		// 番号付きリスト
		return []notionapi.Block{
			notionapi.NumberedListItemBlock{
				BasicBlock: notionapi.BasicBlock{
					Object: notionapi.ObjectTypeBlock,
					Type:   notionapi.BlockTypeNumberedListItem,
				},
				NumberedListItem: notionapi.ListItem{
					RichText: richText,
				},
			},
		}, nil
	} else {
		// 箇条書きリスト
		return []notionapi.Block{
			notionapi.BulletedListItemBlock{
				BasicBlock: notionapi.BasicBlock{
					Object: notionapi.ObjectTypeBlock,
					Type:   notionapi.BlockTypeBulletedListItem,
				},
				BulletedListItem: notionapi.ListItem{
					RichText: richText,
				},
			},
		}, nil
	}
}

// extractInlineText インラインテキストを抽出（装飾対応）
func (c *Converter) extractInlineText(node ast.Node, source []byte) []notionapi.RichText {
	var richTexts []notionapi.RichText

	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		switch n := child.(type) {
		case *ast.Text:
			segment := n.Segment
			content := string(segment.Value(source))

			// 親ノードの装飾を取得
			annotations := c.getAnnotations(child)

			richTexts = append(richTexts, notionapi.RichText{
				Type:        notionapi.ObjectTypeText,
				Text:        &notionapi.Text{Content: content},
				Annotations: annotations,
			})

		case *ast.String:
			// Stringノードの値を取得
			content := string(n.Value)
			annotations := c.getAnnotations(child)

			richTexts = append(richTexts, notionapi.RichText{
				Type:        notionapi.ObjectTypeText,
				Text:        &notionapi.Text{Content: content},
				Annotations: annotations,
			})

		case *ast.Link:
			// リンク
			title := c.extractTextFromNode(n, source)
			if title == "" {
				title = string(n.Destination)
			}

			annotations := c.getAnnotations(child)

			link := &notionapi.Text{
				Content: title,
				Link: &notionapi.Link{
					Url: string(n.Destination),
				},
			}

			richTexts = append(richTexts, notionapi.RichText{
				Type:        notionapi.ObjectTypeText,
				Text:        link,
				Annotations: annotations,
			})

		case *ast.AutoLink:
			// 自動リンク
			url := string(n.URL(source))
			annotations := c.getAnnotations(child)

			link := &notionapi.Text{
				Content: url,
				Link: &notionapi.Link{
					Url: url,
				},
			}

			richTexts = append(richTexts, notionapi.RichText{
				Type:        notionapi.ObjectTypeText,
				Text:        link,
				Annotations: annotations,
			})

		case *ast.CodeSpan:
			// インラインコード
			content := string(n.Text(source))
			richTexts = append(richTexts, notionapi.RichText{
				Type: notionapi.ObjectTypeText,
				Text: &notionapi.Text{
					Content: content,
				},
				Annotations: &notionapi.Annotations{
					Code: true,
				},
			})

		case *ast.Emphasis:
			// 強調（斜体/太字）
			// Level 1: 斜体、Level 2: 太字
			childrenText := c.extractInlineText(n, source)
			if n.Level == 2 {
				// 太字
				for i := range childrenText {
					if childrenText[i].Annotations == nil {
						childrenText[i].Annotations = &notionapi.Annotations{}
					}
					childrenText[i].Annotations.Bold = true
				}
			}
			richTexts = append(richTexts, childrenText...)
		}
	}

	return richTexts
}

// getAnnotations ノードからアノテーションを取得
func (c *Converter) getAnnotations(node ast.Node) *notionapi.Annotations {
	annotations := &notionapi.Annotations{}

	// 親ノードを遡って装飾を判定
	parent := node.Parent()
	for parent != nil {
		if p, ok := parent.(*ast.Emphasis); ok && p.Level == 1 {
			// 斜体（Notionではイタリックとして扱う）
			annotations.Italic = true
		}
		// 太字はLevel 2のEmphasisとして扱う
		if p, ok := parent.(*ast.Emphasis); ok && p.Level == 2 {
			annotations.Bold = true
		}
		if parent.Parent() != nil {
			parent = parent.Parent()
		} else {
			break
		}
	}

	// デフォルト値の場合はnilを返す
	if !annotations.Bold && !annotations.Italic && !annotations.Code && annotations.Color == "" {
		return nil
	}

	return annotations
}

// extractTextFromNode ノードからテキストを抽出
func (c *Converter) extractTextFromNode(node ast.Node, source []byte) string {
	var text strings.Builder

	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		switch n := child.(type) {
		case *ast.Text:
			segment := n.Segment
			text.Write(segment.Value(source))
		case *ast.String:
			text.Write(n.Value)
		}
	}

	return text.String()
}

// extractText ノードからテキストを抽出（シンプル版、互換性のため残す）
func (c *Converter) extractText(node ast.Node, source []byte) string {
	var text strings.Builder

	for child := node.FirstChild(); child != nil; child = child.NextSibling() {
		switch n := child.(type) {
		case *ast.Text:
			segment := n.Segment
			text.Write(segment.Value(source))
		case *ast.String:
			// Stringノードの値を取得（[]byteをstringに変換）
			text.Write(n.Value)
		}
	}

	return text.String()
}

// ExtractTitle Markdownの最初の見出しをタイトルとして抽出
func (c *Converter) ExtractTitle(markdown string) string {
	parser := c.md.Parser()
	root := parser.Parse(text.NewReader([]byte(markdown)))

	var title string
	foundHeading := false

	ast.Walk(root, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		if h, ok := node.(*ast.Heading); ok && h.Level == 1 && !foundHeading {
			title = c.extractText(h, []byte(markdown))
			foundHeading = true
			return ast.WalkStop, nil
		}

		return ast.WalkContinue, nil
	})

	if title == "" {
		// 最初の見出しがない場合、最初の段落をタイトルにする
		lines := strings.Split(markdown, "\n")
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" && !strings.HasPrefix(trimmed, "#") {
				title = trimmed
				break
			}
		}
	}

	// タイトルがまだない場合、デフォルトを返す
	if title == "" {
		title = "Untitled"
	}

	return title
}

// IsBolded 太字かどうかを判定
func IsBolded(node ast.Node) bool {
	parent := node.Parent()
	for parent != nil {
		if emphasis, ok := parent.(*ast.Emphasis); ok && emphasis.Level == 2 {
			return true
		}
		parent = parent.Parent()
	}
	return false
}

// IsItalic 斜体かどうかを判定
func IsItalic(node ast.Node) bool {
	parent := node.Parent()
	for parent != nil {
		if emphasis, ok := parent.(*ast.Emphasis); ok && emphasis.Level == 1 {
			return true
		}
		parent = parent.Parent()
	}
	return false
}

// IsCode コードかどうかを判定
func IsCode(node ast.Node) bool {
	_, ok := node.(*ast.CodeSpan)
	return ok
}

// normalizeLanguage Notionがサポートする言語に正規化
func (c *Converter) normalizeLanguage(lang string) string {
	// 空の場合は plain text
	lang = strings.TrimSpace(lang)
	if lang == "" {
		return "plain text"
	}

	// 小文字に変換して比較
	langLower := strings.ToLower(lang)

	// Notionがサポートする言語のマップ
	supportedLanguages := map[string]string{
		"abap": "abap", "abc": "abc", "agda": "agda", "arduino": "arduino",
		"ascii art": "ascii art", "assembly": "assembly", "bash": "bash",
		"basic": "basic", "bnf": "bnf", "c": "c", "c#": "c#", "c++": "c++",
		"clojure": "clojure", "coffeescript": "coffeescript", "coq": "coq",
		"css": "css", "dart": "dart", "dhall": "dhall", "diff": "diff",
		"docker": "docker", "dockerfile": "docker", "ebnf": "ebnf",
		"elixir": "elixir", "elm": "elm", "erlang": "erlang", "f#": "f#",
		"flow": "flow", "fortran": "fortran", "gherkin": "gherkin",
		"glsl": "glsl", "go": "go", "golang": "go", "graphql": "graphql",
		"groovy": "groovy", "haskell": "haskell", "hcl": "hcl", "html": "html",
		"idris": "idris", "java": "java", "javascript": "javascript",
		"js": "javascript", "json": "json", "julia": "julia", "kotlin": "kotlin",
		"latex": "latex", "less": "less", "lisp": "lisp", "livescript": "livescript",
		"llvm ir": "llvm ir", "lua": "lua", "makefile": "makefile",
		"markdown": "markdown", "markup": "markup", "matlab": "matlab",
		"mathematica": "mathematica", "mermaid": "mermaid", "nix": "nix",
		"notion formula": "notion formula", "objective-c": "objective-c",
		"objc": "objective-c", "ocaml": "ocaml", "pascal": "pascal",
		"perl": "perl", "php": "php", "plain text": "plain text",
		"plaintext": "plain text", "powershell": "powershell", "prolog": "prolog",
		"protobuf": "protobuf", "purescript": "purescript", "python": "python",
		"py": "python", "r": "r", "racket": "racket", "reason": "reason",
		"ruby": "ruby", "rust": "rust", "sass": "sass", "scala": "scala",
		"scheme": "scheme", "scss": "scss", "shell": "shell", "sh": "shell",
		"smalltalk": "smalltalk", "solidity": "solidity", "sql": "sql",
		"swift": "swift", "toml": "toml", "ts": "typescript",
		"typescript": "typescript", "vb.net": "vb.net", "verilog": "verilog",
		"vhdl": "vhdl", "visual basic": "visual basic", "webassembly": "webassembly",
		"wasm": "webassembly", "xml": "xml", "yaml": "yml", "yml": "yaml",
	}

	// サポートされている場合はそのまま返す
	if supported, ok := supportedLanguages[langLower]; ok {
		return supported
	}

	// サポートされていない場合は plain text
	return "plain text"
}
