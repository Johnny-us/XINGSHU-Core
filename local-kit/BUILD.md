# XINGSHU Core 1.0.0 本地版源码

普通用户请下载 [Mac 安装包](https://github.com/Johnny-us/XINGSHU-Core/releases/download/v1.0.0/XINGSHU-Core-1.0.0-mac-arm64.zip)，按[中文手册](docs/使用说明.md)开始。无需安装编程工具。

## 本地重建

在 Apple 芯片 Mac 上，使用已装好的 Apple 命令行开发工具和 Go 1.25 或更新版本。复核环境为 macOS 27.3、Go 1.26.5、Apple clang 21.0.0、macOS SDK 27.3。编译目标设为 macOS 14.0，不表示在该系统上已实测。

1. 获取 [v1.0.0 源码包](https://github.com/Johnny-us/XINGSHU-Core/releases/download/v1.0.0/XINGSHU-Core-1.0.0-source.zip)，对照发行页的 SHA-256（文件校验值）。也可从该标签的 `local-kit` 目录开始。
2. 在全新源码目录运行 `bash build.sh`。脚本核对输入并创建 `out`，不下载模块，不改系统设置。工具链可能使用本机缓存。构建目录应保持原样，额外的文件也可能使校验停止。
3. 运行 `(cd src && go test -count=1 ./... && go vet ./...)` 检查代码。在 `out` 中运行 `./xs version` 和 `./xs demo`。不要把个人实例放在源码或安装包里。
4. 比较 `out/FILES.sha256` 与原安装包内的清单。不同工具链或构建环境可能产生不同字节。实例与首次采用的程序内容绑定，即使名称相同也不要直接替换。保留原版、原资料和经核验的备份。

## 三种版本

产品版本从 `src/instance.go` 读取。发布标签为 `v1.0.0`。程序所列 `commit` 与 `public_baseline` 标明内置公共模板和规则的固定来源，完整发行代码以标签中的 `local-kit` 为准。数据格式沿用 `xs-local-1.0rc1`，支持从 1.0.0-rc.2 的备份在新位置升级和另存兼容备份。规则候选、现有 Python 验证器和独立技能保留各自版本。

## 源码入口

- `src/instance.go` 建库、固定材料、许可及撤销。 `src/library.go` 记录、历史、回读、备份和恢复。
- `src/safe.go` 与 `src/commit_darwin.go` 处理本机目录和提交。 `src/review.go` 只在前台生成复查提示和写入状态。
- `src/menu.go`、`src/demo.go` 和 `src/proof.go` 提供菜单、临时演示和文件核对。程序不能代替用户确认、语义判断、助手身份核实或最终答复验收。
- `src/assets` 是随工具编译的公开材料快照与本版接入指引。原始来源见 [NOTICE.txt](NOTICE.txt)。变更后须重新审核、更新清单并独立验证。
