package dirsyncer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/fatih/color"
	"github.com/yuri67-xk/notion-syncer-cli/internal/syncer"
	"github.com/yuri67-xk/notion-syncer-cli/pkg/types"
)

// SyncConfig ディレクトリ同期設定
type SyncConfig struct {
	APIKey       string
	ParentPageID string
	Verbose      bool
	DryRun       bool
}

// DirSyncer ディレクトリ同期器
type DirSyncer struct {
	config    *SyncConfig
	pageCache map[string]string // ディレクトリパス → NotionページID
}

// NewDirSyncer 新しいDirSyncerを作成
func NewDirSyncer(config *SyncConfig) *DirSyncer {
	return &DirSyncer{
		config:    config,
		pageCache: make(map[string]string),
	}
}

// DirNode ディレクトリツリーノード
type DirNode struct {
	Path     string     // ディレクトリパス
	IndexMD  string     // index.mdのパス（存在する場合）
	Files    []string   // その他の.mdファイル
	Children []*DirNode // サブディレクトリ
}

// buildDirectoryTree ディレクトリ構造を解析
func (ds *DirSyncer) buildDirectoryTree(rootPath string) (*DirNode, error) {
	node := &DirNode{
		Path:     rootPath,
		Files:    []string{},
		Children: []*DirNode{},
	}

	// ディレクトリの内容を読み取り
	entries, err := os.ReadDir(rootPath)
	if err != nil {
		return nil, err
	}

	// ソート用のスライスを作成
	var dirs []string
	var files []string

	for _, entry := range entries {
		fullPath := filepath.Join(rootPath, entry.Name())

		if entry.IsDir() {
			dirs = append(dirs, fullPath)
		} else if filepath.Ext(entry.Name()) == ".md" {
			if entry.Name() == "index.md" {
				node.IndexMD = fullPath
			} else {
				files = append(files, fullPath)
			}
		}
	}

	// アルファベット順にソート
	sort.Strings(dirs)
	sort.Strings(files)

	// ソート済みのディレクトリを処理
	for _, dirPath := range dirs {
		child, err := ds.buildDirectoryTree(dirPath)
		if err != nil {
			return nil, err
		}
		node.Children = append(node.Children, child)
	}

	// ソート済みのファイルを追加
	node.Files = append(node.Files, files...)

	return node, nil
}

// SyncDirectory ディレクトリを同期
func (ds *DirSyncer) SyncDirectory(ctx context.Context, dirPath string) error {
	// ディレクトリツリーを構築
	tree, err := ds.buildDirectoryTree(dirPath)
	if err != nil {
		return fmt.Errorf("failed to build directory tree: %w", err)
	}

	// ルートディレクトリを同期
	return ds.syncNode(ctx, tree, ds.config.ParentPageID)
}

// syncNode ノードを再帰的に同期
func (ds *DirSyncer) syncNode(ctx context.Context, node *DirNode, parentPageID string) error {
	// index.mdも子ファイルもサブディレクトリもない場合はスキップ
	if node.IndexMD == "" && len(node.Files) == 0 && len(node.Children) == 0 {
		if ds.config.Verbose {
			color.Yellow("Skipping empty directory: %s", node.Path)
		}
		return nil
	}

	var currentPageID string

	// index.mdが存在する場合はそれを親ページとして同期
	if node.IndexMD != "" {
		pageID, err := ds.syncFile(ctx, node.IndexMD, parentPageID)
		if err != nil {
			return err
		}
		currentPageID = pageID

		if ds.config.Verbose {
			color.Yellow("→ Parent page: %s", pageID)
		}
	} else {
		// index.mdがない場合は親ページIDをそのまま使用
		currentPageID = parentPageID
	}

	// 子ファイルを同期
	for _, filePath := range node.Files {
		_, err := ds.syncFile(ctx, filePath, currentPageID)
		if err != nil {
			color.Red("Failed to sync %s: %v", filePath, err)
			continue
		}
	}

	// サブディレクトリを同期
	for _, child := range node.Children {
		if err := ds.syncNode(ctx, child, currentPageID); err != nil {
			return err
		}
	}

	return nil
}

// syncFile ファイルを同期
func (ds *DirSyncer) syncFile(ctx context.Context, filePath, parentPageID string) (string, error) {
	config := &types.SyncConfig{
		APIKey:       ds.config.APIKey,
		ParentPageID: parentPageID,
		Verbose:      ds.config.Verbose,
		DryRun:       ds.config.DryRun,
	}

	s := syncer.NewSyncer(config)
	result, err := s.SyncFile(ctx, filePath)
	if err != nil {
		return "", err
	}

	if result.Success {
		if result.IsCreated {
			color.Green("✓ Created: %s", filepath.Base(filePath))
		} else {
			color.Green("✓ Updated: %s", filepath.Base(filePath))
		}
	}

	return result.PageID, nil
}
