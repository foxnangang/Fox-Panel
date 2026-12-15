#!/usr/bin/env sh
# Fox-Panel 本机快速构建（Linux / macOS）
# 产出：out/fox-panel（linux/amd64 静态二进制，原生部署用；不设 ISDOCKER）
# 用法：sh scripts/build.sh [版本号]          # 版本号默认读 package.json
# 打发行包：sh scripts/package-linux.sh [amd64|arm64]
set -eu

cd "$(dirname "$0")/.."

VERSION="${1:-$(node -p "require('./package.json').version")}"
GOARCH="${GOARCH:-amd64}"
NPM_REGISTRY="${NPM_REGISTRY:-https://registry.npmmirror.com}"
GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

echo "[1/4] 安装前端依赖..."
[ -d node_modules ] || npm ci --no-audit --no-fund --registry="$NPM_REGISTRY"

echo "[2/4] 构建前端..."
[ -d dist ] && rm -rf dist
npm run build-only
[ -f dist/index.html ] || { echo "前端构建失败"; exit 1; }

echo "[3/4] 交叉编译 linux/$GOARCH（v$VERSION）..."
command -v go >/dev/null 2>&1 || { echo "未找到 go，请安装 Go 1.22+ 或使用 Dockerfile"; exit 1; }
mkdir -p out
CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" GOPROXY="$GOPROXY" \
  go build -trimpath -o out/fox-panel \
  -ldflags="-s -w -X sun-panel/global.RUNCODE=release" \
  ./main.go

echo "[4/4] 完成：$(ls -lh out/fox-panel | awk '{print $5}')"
echo "下一步（二选一）："
echo "  原生部署：sh scripts/package-linux.sh ${GOARCH} --bin out/fox-panel  → 解压后 sudo sh deploy/install.sh"
echo "  容器部署：docker build -t fox-panel:$VERSION ."
