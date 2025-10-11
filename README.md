# OpenWRT Package Collection

A curated collection of OpenWRT packages including themes, utilities, and applications for enhanced router functionality.

## 📦 Package Overview

This repository includes the following components:

| Package | Description | Language |
|---------|-------------|----------|
| **luci-theme-argon-18.06** | Modern, clean Argon theme for LuCI interface | HTML/CSS/JS |
| **luci-app-argon-config** | Configuration interface for Argon theme | Lua |
| **luci-app-vssr** | Advanced proxy/VPN application (HelloWorld) | Lua |
| **luci-app-jd-dailybonus** | JD.com daily bonus auto check-in plugin | Lua |
| **go-aliyundrive-webdav** | Aliyun Drive WebDAV implementation in Go | Go |
| **luci-app-go-aliyundrive-webdav** | LuCI interface for Aliyun Drive WebDAV | Lua |
| **lua-maxminddb** | MaxMindDB IP database parser in Lua | Lua |

## 🚀 Installation

### Method 1: Using Feeds (Recommended)

Add this repository to your OpenWRT source code:

1. Edit `feeds.conf.default` in your OpenWRT source root directory:
   ```bash
   src-git magitrickle https://github.com/MagiTrickle/MagiTrickle
   ```

2. Update and install feeds:
   ```bash
   ./scripts/feeds clean
   ./scripts/feeds update -a
   ./scripts/feeds install -a
   ```

3. Configure packages:
   ```bash
   make menuconfig
   ```

4. Build:
   ```bash
   make -j$(nproc)
   ```

### Method 2: Manual Installation

Clone the repository with submodules:
```bash
git clone --recurse-submodules https://github.com/MagiTrickle/MagiTrickle
cd MagiTrickle
```

## ⚙️ Build Requirements

- **Recommended**: Use [Lean's OpenWRT source](https://github.com/coolsnowwolf/lede)
- **Note**: The Argon theme in this branch is optimized for Lean's source and may not work with official OpenWRT builds
- OpenWRT build environment properly configured
- Git with submodule support

## 📝 Notes

- This repository uses Git submodules. Ensure you clone with `--recurse-submodules` or initialize them manually
- Some packages may require additional dependencies during compilation
- Check individual package documentation for specific configuration options

## 🔗 Related Links

- [OpenWRT Official Site](https://openwrt.org/)
- [Lean's OpenWRT Source](https://github.com/coolsnowwolf/lede)

## 📄 License

Each package in this repository has its own license. Please refer to individual package directories for specific licensing information.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit issues or pull requests.

---

**Language Support**: This README is primarily in English. For Chinese documentation, please refer to package-specific documentation.

## 中文说明

这是一个OpenWRT软件包集合，包含主题、工具和应用程序。

**建议**: 使用Lean源进行编译。这个分支的Argon主题不适合官方版本。

**安装方法**: 添加 `src-git magitrickle https://github.com/MagiTrickle/MagiTrickle` 到 `feeds.conf.default` 文件，然后执行:
```bash
./scripts/feeds update -a
./scripts/feeds install -a
```
