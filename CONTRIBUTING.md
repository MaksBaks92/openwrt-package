# Contributing to OpenWRT Package Collection

Thank you for your interest in contributing! This document provides guidelines for contributing to this project.

## 📋 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [How Can I Contribute?](#how-can-i-contribute)
- [Development Setup](#development-setup)
- [Submitting Changes](#submitting-changes)
- [Style Guidelines](#style-guidelines)
- [Adding New Packages](#adding-new-packages)

## 🤝 Code of Conduct

- Be respectful and inclusive
- Welcome newcomers and help them learn
- Focus on constructive feedback
- Keep discussions professional and on-topic

## 💡 How Can I Contribute?

### Reporting Bugs

Before creating bug reports, please check existing issues. When creating a bug report, include:

- **Clear description** of the issue
- **Steps to reproduce** the problem
- **Expected behavior** vs actual behavior
- **OpenWRT version** and build environment details
- **Error messages** or logs (if applicable)

### Suggesting Enhancements

Enhancement suggestions are tracked as GitHub issues. Include:

- **Clear title** and description
- **Use case** explaining why this enhancement would be useful
- **Alternative solutions** you've considered (if any)

### Pull Requests

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Test your changes thoroughly
5. Commit with clear messages (`git commit -m 'Add amazing feature'`)
6. Push to your branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

## 🛠️ Development Setup

### Prerequisites

- OpenWRT build environment configured
- Git with submodule support
- Recommended: [Lean's OpenWRT source](https://github.com/coolsnowwolf/lede)

### Setting Up

```bash
# Clone with submodules
git clone --recurse-submodules https://github.com/MagiTrickle/MagiTrickle
cd MagiTrickle

# If you already cloned without --recurse-submodules:
git submodule update --init --recursive
```

### Testing Changes

```bash
# Update feeds
./scripts/feeds update -a
./scripts/feeds install -a

# Build specific package
make package/your-package/compile V=s

# Test the built package
# Install on target device or test in VM
```

## 📝 Submitting Changes

### Commit Messages

Write clear, concise commit messages:

```
Short summary (50 chars or less)

More detailed explanation if needed. Wrap at 72 characters.
Explain what changed and why, not how (the code shows how).

- Bullet points are okay
- Use present tense: "Add feature" not "Added feature"
- Reference issues: "Fixes #123" or "Related to #456"
```

### Pull Request Process

1. **Update documentation** if you've changed functionality
2. **Test your changes** on actual hardware or VM if possible
3. **Follow existing code style** in the package you're modifying
4. **Keep PRs focused** - one feature or fix per PR
5. **Respond to feedback** from reviewers promptly

## 🎨 Style Guidelines

### General Guidelines

- **Follow existing conventions** in each package
- **Comment complex logic** for maintainability
- **Keep functions small** and focused on single responsibility
- **Use meaningful names** for variables and functions

### Lua Code Style

```lua
-- Use snake_case for variables and functions
local my_variable = "value"

function my_function(param)
    -- 4 spaces for indentation
    if param then
        return true
    end
    return false
end
```

### Shell Scripts

```bash
#!/bin/sh
# Use 4 spaces for indentation
# Check return values
# Quote variables to prevent word splitting

if [ -n "$VARIABLE" ]; then
    echo "Variable is set"
fi
```

## 📦 Adding New Packages

To add a new package as a submodule:

1. **Ensure the package is stable** and well-maintained
2. **Add as submodule**:
   ```bash
   git submodule add <repository-url> <package-name>
   ```
3. **Update README.md** with package description
4. **Test compatibility** with Lean's OpenWRT source
5. **Document dependencies** and configuration

### Submodule Guidelines

- Point to stable releases or well-tested branches
- Provide clear description of what the package does
- Document any special build requirements
- Test that the package builds successfully

## 🔍 Review Process

1. Maintainer reviews code and tests
2. Feedback is provided (if needed)
3. Changes are requested or approved
4. Once approved, PR is merged

## ❓ Questions?

Feel free to open an issue for:
- Questions about contributing
- Clarification on guidelines
- Discussion about potential features

## 🌐 Language

- English is preferred for issues and PRs for wider accessibility
- Chinese (中文) is also welcome, especially for documentation
- Code comments can be in either language

## 📜 License

By contributing, you agree that your contributions will be licensed under the same license as the project (see LICENSE file).

---

Thank you for contributing to make this project better! 🎉

## 中文说明

欢迎贡献！请：
1. Fork 项目并创建特性分支
2. 提交清晰的 commit 消息
3. 充分测试你的更改
4. 提交 Pull Request

有任何问题请开 Issue 讨论。
