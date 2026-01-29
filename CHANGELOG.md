# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-01-29

### Added
- **Pull command**: Sync Notion pages back to local Markdown files
  - `local-sync pull <file>` to pull content from Notion
  - `--force` flag to skip confirmation prompt
- **Push command**: Explicit push subcommand (same as previous default behavior)
  - `local-sync push <file|directory>` to push to Notion
- Backward compatibility: `local-sync <file>` still works as push
- ReverseConverter for Notion → Markdown conversion
  - Headings, paragraphs, lists, numbered lists, todo lists
  - Code blocks, quotes, dividers, tables
  - Inline formatting (bold, italic, code, strikethrough, links)
  - Images and bookmarks
- Warning messages for unsupported block types (callout, toggle, etc.)

### Changed
- CLI structure refactored to support push/pull subcommands
- Updated documentation with new command syntax

## [0.1.0] - 2026-01-29

### Added
- Initial release
- Single file sync (create/update)
- Recursive directory sync with hierarchy preservation
- Markdown to Notion block conversion
  - Headings (H1-H3, H4+ as bold paragraphs)
  - Paragraphs, lists, numbered lists, todo lists
  - Code blocks (60+ languages)
  - Tables, quotes, dividers
  - Inline formatting (bold, italic, code, links)
- Frontmatter support for page ID tracking
- Interactive setup command
- Dry-run mode
- Verbose output mode
- Makefile for versioned builds

[Unreleased]: https://github.com/yuri67-xk/local-sync-cli/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/yuri67-xk/local-sync-cli/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/yuri67-xk/local-sync-cli/releases/tag/v0.1.0
