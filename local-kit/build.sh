#!/bin/bash
# SPDX-License-Identifier: Apache-2.0
# Build the local Mac kit without fetching modules or changing system settings.
set -euo pipefail
umask 077
unset CDPATH
cd -P "$(dirname "$0")"
base="$PWD"
export LC_ALL=C
export GOENV=off GOTOOLCHAIN=local GOTELEMETRY=off GOPROXY=off GOSUMDB=off
export CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=14.0 GOFLAGS='' GOWORK=off
[[ "$(uname -s)" = Darwin && "$(uname -m)" = arm64 ]] || { echo "需要 Apple 芯片的 Mac。"; exit 1; }
command -v go >/dev/null && go env GOVERSION | grep -Eq '^go1\.(2[5-9]|[3-9][0-9])([.]|$)' || { echo "需要 Go 1.25 或更新的正式工具链。"; exit 1; }
xcrun --find clang >/dev/null || { echo "未找到 Apple 命令行开发工具。"; exit 1; }
[[ ! -e out && ! -L out ]] || { echo "out 已存在。请在新的源码目录中构建。"; exit 1; }
[[ -f FILES.sha256 && ! -L FILES.sha256 && -z "$(find src docs -type l -print -quit)" ]] || { echo "源码包不完整或含链接。"; exit 1; }
# Only the manifest's source inputs may reach go:embed, the compiler or the kit.
expected=$(cut -c 67- FILES.sha256 | sort)
actual=$( { printf '%s\n' BUILD.md GO-LICENSE.txt LICENSE NOTICE.txt build.sh; find src docs -type f -print; } | sort)
[[ "$actual" = "$expected" ]] || { echo "源码或文档清单不符，停止构建。"; exit 1; }
shasum -a 256 -c FILES.sha256
V=$(sed -n 's/^const version = "\(.*\)"$/\1/p' src/instance.go)
COMMIT=$(sed -n 's/^const commit = "\(.*\)"$/\1/p' src/instance.go)
[[ "$V" = "1.0.0" && ${#COMMIT} = 40 ]] || { echo "版本或材料基线不符。"; exit 1; }
out="$base/out"
mkdir "$out"
(cd src && go build -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o "$out/xs" .)
printf 'XINGSHU Local Kit %s\n%s\n' "$V" "$COMMIT" > "$out/.xs-kit"
"$out/xs" kit-guide > "$out/AGENTS.md"
cp src/launch/启动星枢.command src/launch/一键演示.command "$out/"
cp docs/使用说明.md docs/使用说明.html docs/先读我.txt docs/现场演示.txt "$out/"
cp LICENSE GO-LICENSE.txt NOTICE.txt "$out/"
chmod 700 "$out/"*.command "$out/xs"
(
  cd "$out"
  shasum -a 256 .xs-kit AGENTS.md GO-LICENSE.txt LICENSE NOTICE.txt xs 一键演示.command 使用说明.html 使用说明.md 先读我.txt 启动星枢.command 现场演示.txt > FILES.sha256
  shasum -a 256 -c FILES.sha256
  ./xs version
  result=$(./xs inspect "$base/out" || true)
  [[ "$result" = *'"code":"NOT_EMPTY"'* ]] || { echo "安装包核对未通过。"; exit 1; }
)
