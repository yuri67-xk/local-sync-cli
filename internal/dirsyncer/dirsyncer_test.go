package dirsyncer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewDirSyncer(t *testing.T) {
	config := &SyncConfig{
		APIKey:       "test-key",
		ParentPageID: "parent-id",
		Verbose:      false,
		DryRun:       true,
	}

	ds := NewDirSyncer(config)
	if ds == nil {
		t.Fatal("NewDirSyncer returned nil")
	}
}

func TestBuildDirectoryTree(t *testing.T) {
	// テスト用ディレクトリを作成
	tmpDir, err := os.MkdirTemp("", "dirsyncer-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// ファイルを作成
	if err := os.WriteFile(filepath.Join(tmpDir, "index.md"), []byte("# Index"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "page1.md"), []byte("# Page 1"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "page2.md"), []byte("# Page 2"), 0644); err != nil {
		t.Fatal(err)
	}

	// サブディレクトリを作成
	subDir := filepath.Join(tmpDir, "subdir")
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "index.md"), []byte("# Sub Index"), 0644); err != nil {
		t.Fatal(err)
	}

	config := &SyncConfig{
		APIKey:       "test-key",
		ParentPageID: "parent-id",
		Verbose:      false,
		DryRun:       true,
	}

	ds := NewDirSyncer(config)
	tree, err := ds.buildDirectoryTree(tmpDir)
	if err != nil {
		t.Fatalf("buildDirectoryTree failed: %v", err)
	}

	// 検証
	if tree.IndexMD == "" {
		t.Error("Expected index.md to be set")
	}
	if len(tree.Files) != 2 {
		t.Errorf("Expected 2 files, got %d", len(tree.Files))
	}
	if len(tree.Children) != 1 {
		t.Errorf("Expected 1 child directory, got %d", len(tree.Children))
	}
}

func TestBuildDirectoryTree_EmptyDirectory(t *testing.T) {
	// 空のディレクトリをテスト
	tmpDir, err := os.MkdirTemp("", "dirsyncer-empty-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	config := &SyncConfig{
		APIKey:       "test-key",
		ParentPageID: "parent-id",
		Verbose:      false,
		DryRun:       true,
	}

	ds := NewDirSyncer(config)
	tree, err := ds.buildDirectoryTree(tmpDir)
	if err != nil {
		t.Fatalf("buildDirectoryTree failed: %v", err)
	}

	// 空のディレクトリでも処理できることを確認
	if tree.IndexMD != "" {
		t.Error("Expected no index.md in empty directory")
	}
	if len(tree.Files) != 0 {
		t.Errorf("Expected 0 files, got %d", len(tree.Files))
	}
	if len(tree.Children) != 0 {
		t.Errorf("Expected 0 children, got %d", len(tree.Children))
	}
}

func TestBuildDirectoryTree_NonExistentPath(t *testing.T) {
	config := &SyncConfig{
		APIKey:       "test-key",
		ParentPageID: "parent-id",
		Verbose:      false,
		DryRun:       true,
	}

	ds := NewDirSyncer(config)
	_, err := ds.buildDirectoryTree("/nonexistent/path")
	if err == nil {
		t.Error("Expected error for non-existent path")
	}
}

func TestBuildDirectoryTree_SortedOrder(t *testing.T) {
	// ソート順序をテスト
	tmpDir, err := os.MkdirTemp("", "dirsyncer-sort-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// 逆順でファイルを作成
	if err := os.WriteFile(filepath.Join(tmpDir, "zebra.md"), []byte("# Zebra"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "apple.md"), []byte("# Apple"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "middle.md"), []byte("# Middle"), 0644); err != nil {
		t.Fatal(err)
	}

	config := &SyncConfig{
		APIKey:       "test-key",
		ParentPageID: "parent-id",
		Verbose:      false,
		DryRun:       true,
	}

	ds := NewDirSyncer(config)
	tree, err := ds.buildDirectoryTree(tmpDir)
	if err != nil {
		t.Fatalf("buildDirectoryTree failed: %v", err)
	}

	// ソート順序を確認
	if len(tree.Files) != 3 {
		t.Fatalf("Expected 3 files, got %d", len(tree.Files))
	}
	if filepath.Base(tree.Files[0]) != "apple.md" {
		t.Errorf("Expected first file to be apple.md, got %s", filepath.Base(tree.Files[0]))
	}
	if filepath.Base(tree.Files[1]) != "middle.md" {
		t.Errorf("Expected second file to be middle.md, got %s", filepath.Base(tree.Files[1]))
	}
	if filepath.Base(tree.Files[2]) != "zebra.md" {
		t.Errorf("Expected third file to be zebra.md, got %s", filepath.Base(tree.Files[2]))
	}
}
