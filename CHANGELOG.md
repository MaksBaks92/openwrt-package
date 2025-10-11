# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Comprehensive README.md with English and Chinese documentation
- Package overview table with descriptions
- Detailed installation instructions
- LICENSE file (MIT License with submodule notice)
- CONTRIBUTING.md with contribution guidelines
- .gitignore for build artifacts and temporary files
- GitHub Actions CI/CD pipeline for automated validation
- CHANGELOG.md for tracking version changes

### Changed
- Improved README structure with emojis and better organization
- Updated repository URLs from jerrykuku to MagiTrickle
- Enhanced documentation with multiple installation methods

### Improved
- Added build requirements section
- Included related links and resources
- Better language support (English and Chinese)
- Repository structure validation via CI/CD

## [1.0.0] - Initial Release

### Included Packages
- **luci-theme-argon-18.06** - Modern Argon theme for LuCI
- **luci-app-argon-config** - Configuration interface for Argon theme
- **luci-app-vssr** - Advanced proxy/VPN application (HelloWorld)
- **luci-app-jd-dailybonus** - JD.com daily bonus auto check-in plugin
- **go-aliyundrive-webdav** - Aliyun Drive WebDAV implementation in Go
- **luci-app-go-aliyundrive-webdav** - LuCI interface for Aliyun Drive WebDAV
- **lua-maxminddb** - MaxMindDB IP database parser in Lua

---

## How to Use This Changelog

### For Maintainers

When making changes, add entries under `[Unreleased]` section using these categories:

- **Added** - for new features or packages
- **Changed** - for changes in existing functionality
- **Deprecated** - for soon-to-be removed features
- **Removed** - for now removed features
- **Fixed** - for any bug fixes
- **Security** - for security-related changes
- **Updated** - for dependency or submodule updates

### For Contributors

Please update this file when submitting significant changes. Include:
- Brief description of the change
- Reference to related issues or PRs (e.g., `#123`)
- Your name or GitHub handle (optional)

### Version Format

Versions follow Semantic Versioning:
- **MAJOR** version for incompatible API changes
- **MINOR** version for backwards-compatible functionality additions
- **PATCH** version for backwards-compatible bug fixes

### Example Entry

```markdown
## [2.1.0] - 2025-10-15

### Added
- New package: luci-app-example (#123)
- Support for OpenWRT 23.05 (@username)

### Fixed
- Build error in argon theme on arm64 (#124)

### Updated
- Updated lua-maxminddb to version 1.2.3
```

---

## Submodule Updates

For tracking submodule updates, consider adding a section like:

### Submodule Version History
- 2025-10-11: luci-app-vssr updated to commit `026c608`
- 2025-10-11: lua-maxminddb updated to commit `41ba603`

---

**Note**: Each submodule maintains its own changelog in its respective repository.

## 中文说明

此文件记录项目的所有重要更改。

### 格式说明
- **新增** (Added) - 新功能或软件包
- **更改** (Changed) - 现有功能的更改
- **修复** (Fixed) - 错误修复
- **移除** (Removed) - 已移除的功能
- **安全** (Security) - 安全相关的更改
- **更新** (Updated) - 依赖或子模块更新
