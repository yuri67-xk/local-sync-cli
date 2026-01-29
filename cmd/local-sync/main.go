package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
	"github.com/joho/godotenv"
	"github.com/urfave/cli/v3"
	"github.com/yuri67-xk/local-sync-cli/internal/dirsyncer"
	"github.com/yuri67-xk/local-sync-cli/internal/notion"
	"github.com/yuri67-xk/local-sync-cli/internal/puller"
	"github.com/yuri67-xk/local-sync-cli/internal/syncer"
	"github.com/yuri67-xk/local-sync-cli/pkg/types"
)

var (
	// Version情報（ビルド時に埋め込む）
	Version = "dev"
)

func main() {
	// ~/.config/local-sync/.env から設定を読み込み
	loadEnvFile()

	// 共通フラグ
	commonFlags := []cli.Flag{
		&cli.StringFlag{
			Name:    "api-key",
			Aliases: []string{"k"},
			Usage:   "Notion API key (default: ~/.config/local-sync/.env or NOTION_API_KEY)",
			Sources: cli.EnvVars("NOTION_API_KEY"),
		},
		&cli.BoolFlag{
			Name:    "verbose",
			Aliases: []string{"v"},
			Usage:   "Enable verbose output",
			Value:   false,
		},
		&cli.BoolFlag{
			Name:    "dry-run",
			Usage:   "Show what would be done without making changes",
			Value:   false,
		},
	}

	// pushコマンド用フラグ（parent-page-idを追加）
	pushFlags := append([]cli.Flag{
		&cli.StringFlag{
			Name:    "parent-page-id",
			Aliases: []string{"p"},
			Usage:   "Parent Notion page ID or URL (default: from .env or NOTION_PARENT_PAGE_ID)",
			Sources: cli.EnvVars("NOTION_PARENT_PAGE_ID"),
		},
	}, commonFlags...)

	// pullコマンド用フラグ（--forceを追加）
	pullFlags := append([]cli.Flag{
		&cli.BoolFlag{
			Name:    "force",
			Aliases: []string{"f"},
			Usage:   "Skip confirmation prompt",
			Value:   false,
		},
	}, commonFlags...)

	cmd := &cli.Command{
		Name:           "local-sync",
		Usage:          "Sync local Markdown files with Notion",
		Version:        Version,
		DefaultCommand: "push", // デフォルトはpush（後方互換性）
		Commands: []*cli.Command{
			{
				Name:      "push",
				Usage:     "Push local Markdown files to Notion",
				ArgsUsage: "[file|directory]",
				Flags:     pushFlags,
				Action:    runPush,
			},
			{
				Name:      "pull",
				Usage:     "Pull content from Notion to local Markdown files",
				ArgsUsage: "[file]",
				Flags:     pullFlags,
				Action:    runPull,
			},
			{
				Name:   "setup",
				Usage:  "Setup API key and parent page ID interactively",
				Action: runSetup,
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		color.Red("Error: %v", err)
		os.Exit(1)
	}
}

// loadEnvFile ~/.config/local-sync/.env から環境変数を読み込む
func loadEnvFile() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return
	}

	envPath := filepath.Join(homeDir, ".config", "local-sync", ".env")
	// ファイルが存在しなくてもエラーにしない
	_ = godotenv.Load(envPath)
}

func runPush(ctx context.Context, cmd *cli.Command) error {
	apiKey := cmd.String("api-key")
	parentPageID := cmd.String("parent-page-id")
	verbose := cmd.Bool("verbose")
	dryRun := cmd.Bool("dry-run")

	// 必須パラメータの検証
	if apiKey == "" {
		return fmt.Errorf("api-key is required. Set via --api-key, NOTION_API_KEY env var, or ~/.config/local-sync/.env")
	}
	if parentPageID == "" {
		return fmt.Errorf("parent-page-id is required. Set via --parent-page-id, NOTION_PARENT_PAGE_ID env var, or ~/.config/local-sync/.env")
	}

	// URLからページIDを抽出
	parentPageID = notion.ExtractPageIDFromURL(parentPageID)

	if verbose {
		color.Yellow("Configuration:")
		color.Yellow("  API Key: %s", maskAPIKey(apiKey))
		color.Yellow("  Parent Page ID: %s", parentPageID)
		color.Yellow("  Dry Run: %v", dryRun)
	}

	// 引数の検証
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("no file or directory specified")
	}

	target := cmd.Args().First()

	// パスの検証
	path, err := filepath.Abs(target)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	// ファイル/ディレクトリの存在確認
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("failed to stat path: %w", err)
	}

	if verbose {
		color.Yellow("Target: %s", path)
		color.Yellow("Type: %s", getFileType(info))
	}

	// シングルファイルの場合
	if info.Mode().IsRegular() {
		if filepath.Ext(path) != ".md" {
			return fmt.Errorf("only .md files are supported")
		}
		return syncSingleFile(ctx, path, apiKey, parentPageID, verbose, dryRun)
	}

	// ディレクトリの場合
	if info.IsDir() {
		return syncDirectory(ctx, path, apiKey, parentPageID, verbose, dryRun)
	}

	return fmt.Errorf("unsupported file type")
}

// syncSingleFile シングルMarkdownファイルを同期
func syncSingleFile(ctx context.Context, path, apiKey, parentPageID string, verbose, dryRun bool) error {
	config := &types.SyncConfig{
		APIKey:       apiKey,
		ParentPageID: parentPageID,
		Verbose:      verbose,
		DryRun:       dryRun,
	}

	// 設定検証
	if err := syncer.ValidateSyncConfig(config); err != nil {
		return err
	}

	s := syncer.NewSyncer(config)
	result, err := s.SyncFile(ctx, path)
	if err != nil {
		return err
	}

	if result.Success {
		if result.IsCreated {
			color.Green("✓ Created: %s (ID: %s)", result.PageTitle, result.PageID)
		} else {
			color.Green("✓ Updated: %s (ID: %s)", result.PageTitle, result.PageID)
		}
	}

	return nil
}

// syncDirectory ディレクトリを再帰的に同期
func syncDirectory(ctx context.Context, path, apiKey, parentPageID string, verbose, dryRun bool) error {
	config := &types.SyncConfig{
		APIKey:       apiKey,
		ParentPageID: parentPageID,
		Verbose:      verbose,
		DryRun:       dryRun,
	}

	// 設定検証
	if err := syncer.ValidateSyncConfig(config); err != nil {
		return err
	}

	// DirSyncerを使用してディレクトリを同期
	dsConfig := &dirsyncer.SyncConfig{
		APIKey:       apiKey,
		ParentPageID: parentPageID,
		Verbose:      verbose,
		DryRun:       dryRun,
	}

	ds := dirsyncer.NewDirSyncer(dsConfig)
	return ds.SyncDirectory(ctx, path)
}

// maskAPIKey APIキーをマスクして表示
func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "***"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

// getFileType ファイルタイプを文字列で返す
func getFileType(info os.FileInfo) string {
	switch {
	case info.Mode().IsRegular():
		return "file"
	case info.IsDir():
		return "directory"
	case info.Mode()&os.ModeSymlink != 0:
		return "symlink"
	default:
		return "unknown"
	}
}

// runPull pullコマンドを実行
func runPull(ctx context.Context, cmd *cli.Command) error {
	apiKey := cmd.String("api-key")
	verbose := cmd.Bool("verbose")
	dryRun := cmd.Bool("dry-run")
	force := cmd.Bool("force")

	// 必須パラメータの検証
	if apiKey == "" {
		return fmt.Errorf("api-key is required. Set via --api-key, NOTION_API_KEY env var, or ~/.config/local-sync/.env")
	}

	if verbose {
		color.Yellow("Configuration:")
		color.Yellow("  API Key: %s", maskAPIKey(apiKey))
		color.Yellow("  Dry Run: %v", dryRun)
		color.Yellow("  Force: %v", force)
	}

	// 引数の検証
	if cmd.Args().Len() == 0 {
		return fmt.Errorf("no file specified")
	}

	target := cmd.Args().First()

	// パスの検証
	path, err := filepath.Abs(target)
	if err != nil {
		return fmt.Errorf("failed to resolve path: %w", err)
	}

	// ファイル/ディレクトリの存在確認
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("failed to stat path: %w", err)
	}

	// ディレクトリはv0.2.0では未対応
	if info.IsDir() {
		return fmt.Errorf("directory pull is not supported in this version. Please specify a single file")
	}

	// .mdファイルのみ対応
	if filepath.Ext(path) != ".md" {
		return fmt.Errorf("only .md files are supported")
	}

	if verbose {
		color.Yellow("Target: %s", path)
	}

	config := &types.PullConfig{
		APIKey:  apiKey,
		Verbose: verbose,
		DryRun:  dryRun,
		Force:   force,
	}

	// 設定検証
	if err := puller.ValidatePullConfig(config); err != nil {
		return err
	}

	p := puller.NewPuller(config)
	result, err := p.PullFile(ctx, path)
	if err != nil {
		return err
	}

	if result.Success {
		color.Green("✓ Pulled: %s (from Notion page '%s')", result.FilePath, result.PageTitle)
	}

	return nil
}

// runSetup セットアップコマンドを実行
func runSetup(ctx context.Context, cmd *cli.Command) error {
	reader := bufio.NewReader(os.Stdin)

	color.Cyan("=== Notion Syncer Setup ===\n")

	// 既存の設定があるか確認
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".config", "local-sync")
	envPath := filepath.Join(configDir, ".env")

	// 既存の設定を読み込み
	existingAPIKey := os.Getenv("NOTION_API_KEY")
	existingParentPageID := os.Getenv("NOTION_PARENT_PAGE_ID")

	// API Key
	if existingAPIKey != "" {
		color.Yellow("Current API Key: %s", maskAPIKey(existingAPIKey))
	}
	fmt.Print("Notion API Key (press Enter to keep current): ")
	apiKeyInput, _ := reader.ReadString('\n')
	apiKeyInput = strings.TrimSpace(apiKeyInput)
	if apiKeyInput == "" {
		apiKeyInput = existingAPIKey
	}
	if apiKeyInput == "" {
		return fmt.Errorf("API Key is required")
	}

	// Parent Page ID
	if existingParentPageID != "" {
		color.Yellow("Current Parent Page ID: %s", existingParentPageID)
	}
	fmt.Print("Parent Page ID or URL (press Enter to keep current): ")
	parentPageIDInput, _ := reader.ReadString('\n')
	parentPageIDInput = strings.TrimSpace(parentPageIDInput)
	if parentPageIDInput == "" {
		parentPageIDInput = existingParentPageID
	}
	if parentPageIDInput == "" {
		return fmt.Errorf("Parent Page ID is required")
	}

	// URLからページIDを抽出
	parentPageIDInput = notion.ExtractPageIDFromURL(parentPageIDInput)

	// ディレクトリを作成
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// .envファイルを書き込み
	envContent := fmt.Sprintf("NOTION_API_KEY=%s\nNOTION_PARENT_PAGE_ID=%s\n", apiKeyInput, parentPageIDInput)
	if err := os.WriteFile(envPath, []byte(envContent), 0600); err != nil {
		return fmt.Errorf("failed to write .env file: %w", err)
	}

	color.Green("\n✓ Configuration saved to %s", envPath)
	color.Green("  API Key: %s", maskAPIKey(apiKeyInput))
	color.Green("  Parent Page ID: %s", parentPageIDInput)

	return nil
}
