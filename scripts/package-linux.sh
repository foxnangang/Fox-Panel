#!/usr/bin/env sh
# ============================================================================
# 打 Linux 原生发行包（不需要 Docker）
#
# 用法：
#   sh scripts/package-linux.sh [amd64|arm64]             # 完整：构建前端 + 交叉编译 + 打包
#   sh scripts/package-linux.sh amd64 --bin /path/fox-panel  # 直接用现成二进制打包（如在有 Go 的机器上编好）
#
# 产物：
#   dist-release/fox-panel-<版本>-linux-<arch>.tar.gz
#   dist-release/fox-panel-<版本>-linux-<arch>.tar.gz.sha256
#
# 包内结构：
#   fox-panel-<版本>-linux-<arch>/
#     fox-panel            静态二进制（内嵌前端）
#     seed/                首次启动种子数据
#     deploy/              install.sh / fox-panel.service / nginx.example.conf
#     README.md  LICENSE  VERSION
#
# 目标机：解压后 `sudo sh deploy/install.sh`（systemd）
# ============================================================================
set -eu

ARCH="amd64"
BIN=""
while [ $# -gt 0 ]; do
  case "$1" in
    amd64|arm64) ARCH="$1"; shift ;;
    --bin) BIN="$2"; shift 2 ;;
    -h|--help) sed -n '2,22p' "$0"; exit 0 ;;
    *) echo "未知参数: $1" >&2; exit 1 ;;
  esac
done

cd "$(dirname "$0")/.."
ROOT=$(pwd)
VERSION=$(sed -n 's/^[[:space:]]*"version"[[:space:]]*:[[:space:]]*"\([0-9][^"]*\)".*/\1/p' package.json | head -1)
[ -n "$VERSION" ] || { echo "读不到 package.json 的 version" >&2; exit 1; }
VERSION_CODE=$(printf '%s\n' "$VERSION" | awk -F. '{printf "%d", $1*100 + $2*10 + $3}')
PKG="fox-panel-${VERSION}-linux-${ARCH}"
OUT="$ROOT/dist-release"

echo "[1/4] 版本 v$VERSION / 架构 linux-$ARCH"

if [ -z "$BIN" ]; then
  echo "[2/4] 构建前端 + 交叉编译"
  [ -d node_modules ] || npm ci --no-audit --no-fund --registry="${NPM_REGISTRY:-https://registry.npmmirror.com}"
  npm run build-only
  command -v go >/dev/null 2>&1 || { echo "未找到 go，请安装 Go 1.22+，或用 --bin 指定已编好的二进制" >&2; exit 1; }
  BIN="$ROOT/out/fox-panel-linux-$ARCH"
  mkdir -p out
  CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" GOPROXY="${GOPROXY:-https://goproxy.cn,direct}" \
    go build -trimpath -o "$BIN" \
    -ldflags="-s -w -X sun-panel/global.RUNCODE=release" \
    ./main.go
  echo "      编译完成：$(ls -lh "$BIN" | awk '{print $5}')"
else
  echo "[2/4] 使用现成二进制：$BIN"
fi

[ -f "$BIN" ] || { echo "二进制不存在：$BIN" >&2; exit 1; }

echo "[3/4] 组装发行包"
STAGE="$OUT/$PKG"
rm -rf "$STAGE"
mkdir -p "$STAGE"
cp "$BIN" "$STAGE/fox-panel"
chmod 0755 "$STAGE/fox-panel"
cp -a seed "$STAGE/seed"
cp -a deploy "$STAGE/deploy"
cp README.md LICENSE "$STAGE/" 2>/dev/null || true
printf '%s|%s\n' "$VERSION_CODE" "$VERSION" > "$STAGE/VERSION"

echo "[4/4] 打包"
tar -C "$OUT" -czf "$OUT/$PKG.tar.gz" "$PKG"
rm -rf "$STAGE"
( cd "$OUT" && sha256sum "$PKG.tar.gz" > "$PKG.tar.gz.sha256" ) 2>/dev/null || true

ls -lh "$OUT/$PKG.tar.gz"
echo "完成：$OUT/$PKG.tar.gz"
