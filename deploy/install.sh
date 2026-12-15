#!/usr/bin/env sh
# ============================================================================
# Fox-Panel Linux 原生安装脚本（systemd，无 Docker）
#
# 用法（在解压后的发行包根目录，或仓库根目录）：
#   sudo sh deploy/install.sh [选项]
#
# 选项：
#   --dir <路径>          安装目录，默认 /opt/fox-panel
#   --user <用户>         运行用户，默认 foxpanel（不存在会创建系统用户）
#   --host <地址>         监听地址，默认 127.0.0.1（配反代用；直接对外用 0.0.0.0）
#   --port <端口>         监听端口，默认 3005
#   --trusted-proxies <值> 写入 conf.ini 的 trusted_proxies，默认 127.0.0.1,::1；传 none 不写
#
# 做的事：
#   1. 找齐 fox-panel 二进制与 seed/ 种子数据
#   2. 建运行用户与目录，拷贝二进制、首次初始化数据（不覆盖已有数据）
#   3. 写 /etc/systemd/system/fox-panel.service 并 enable --now
#   4. 本机自测 http://<host>:<port>/
#
# 卸载/回滚：
#   systemctl disable --now fox-panel
#   rm -f /etc/systemd/system/fox-panel.service && systemctl daemon-reload
#   rm -rf <dir>          # 数据也一起删，谨慎
# ============================================================================
set -eu

DIR="/opt/fox-panel"
RUN_USER="foxpanel"
HOST="127.0.0.1"
PORT="3005"
TRUSTED="127.0.0.1,::1"

while [ $# -gt 0 ]; do
  case "$1" in
    --dir) DIR="$2"; shift 2 ;;
    --user) RUN_USER="$2"; shift 2 ;;
    --host) HOST="$2"; shift 2 ;;
    --port) PORT="$2"; shift 2 ;;
    --trusted-proxies) TRUSTED="$2"; shift 2 ;;
    -h|--help) sed -n '2,30p' "$0"; exit 0 ;;
    *) echo "未知参数: $1（--help 看用法）" >&2; exit 1 ;;
  esac
done

if [ "$(id -u)" != "0" ]; then
  echo "请用 root 运行（sudo sh deploy/install.sh）" >&2
  exit 1
fi

# 找源码/发行包根：脚本在 <根>/deploy/install.sh
SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
SRC_DIR=$(dirname "$SCRIPT_DIR")
BIN="$SRC_DIR/fox-panel"
SEED="$SRC_DIR/seed"

[ -f "$BIN" ] || { echo "找不到二进制：$BIN（请在发行包根目录或仓库根目录运行）" >&2; exit 1; }
[ -f "$SEED/database/database.db" ] || { echo "找不到种子数据：$SEED/database/database.db" >&2; exit 1; }
command -v systemctl >/dev/null 2>&1 || { echo "本机没有 systemd，无法安装为服务" >&2; exit 1; }

echo "[1/5] 运行用户：$RUN_USER"
if ! id "$RUN_USER" >/dev/null 2>&1; then
  NOLOGIN=/usr/sbin/nologin
  [ -x "$NOLOGIN" ] || NOLOGIN=/sbin/nologin
  [ -x "$NOLOGIN" ] || NOLOGIN=/bin/false
  useradd -r -M -s "$NOLOGIN" "$RUN_USER"
  echo "      已创建系统用户 $RUN_USER"
else
  echo "      用户已存在，跳过"
fi

echo "[2/5] 目录：$DIR"
mkdir -p "$DIR/data/conf" "$DIR/data/database" "$DIR/data/uploads" "$DIR/data/runtime/temp" "$DIR/data/music"
install -m 0755 "$BIN" "$DIR/fox-panel"

echo "[3/5] 初始化数据（不覆盖已有）"
if [ ! -f "$DIR/data/database/database.db" ]; then
  cp "$SEED/database/database.db" "$DIR/data/database/database.db"
  echo "      数据库：已放入种子库"
else
  echo "      数据库：已存在，保留"
fi
if [ -z "$(ls -A "$DIR/data/conf" 2>/dev/null || true)" ]; then
  cp -a "$SEED/conf/." "$DIR/data/conf/"
  echo "      配置：已放入种子配置"
else
  echo "      配置：已存在，保留"
fi
if [ -z "$(ls -A "$DIR/data/uploads" 2>/dev/null || true)" ] && [ -d "$SEED/uploads" ]; then
  cp -a "$SEED/uploads/." "$DIR/data/uploads/"
  echo "      上传样张：已放入"
fi
if [ "$TRUSTED" != "none" ]; then
  if ! grep -q "^trusted_proxies=" "$DIR/data/conf/conf.ini"; then
    printf '\ntrusted_proxies=%s\n' "$TRUSTED" >> "$DIR/data/conf/conf.ini"
    echo "      已写入 trusted_proxies=$TRUSTED"
  else
    echo "      trusted_proxies 已存在，保留"
  fi
fi
chown -R "$RUN_USER:$RUN_USER" "$DIR/data"

echo "[4/5] systemd 服务"
cat > /etc/systemd/system/fox-panel.service <<EOF
[Unit]
Description=Fox-Panel navigation panel
Documentation=https://github.com/foxnangang/Fox-Panel
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=$RUN_USER
Group=$RUN_USER
WorkingDirectory=$DIR/data
ExecStart=$DIR/fox-panel -data-dir=$DIR/data -host=$HOST -port=$PORT -log-file=false
Restart=always
RestartSec=3
LimitNOFILE=65535
NoNewPrivileges=true

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable fox-panel >/dev/null 2>&1 || true
systemctl restart fox-panel
sleep 2

echo "[5/5] 自测"
if systemctl is-active --quiet fox-panel; then
  echo "      服务：active"
else
  echo "      服务没起来，看日志：journalctl -u fox-panel -n 50 --no-pager" >&2
  exit 1
fi
if command -v curl >/dev/null 2>&1; then
  CHECK_HOST="$HOST"
  [ "$CHECK_HOST" = "0.0.0.0" ] && CHECK_HOST="127.0.0.1"
  if curl -fsS -m 5 -o /dev/null "http://$CHECK_HOST:$PORT/" 2>/dev/null; then
    echo "      HTTP：http://$CHECK_HOST:$PORT/ 返回 200"
  else
    echo "      HTTP 自测没通过，看日志：journalctl -u fox-panel -n 50 --no-pager" >&2
    exit 1
  fi
else
  echo "      没装 curl，跳过 HTTP 自测"
fi

cat <<EOF

安装完成。
  首次登录：访问 http://<服务器>:$PORT/ ，账号 admin / 密码 admin，登录后先改密码
  数据目录：$DIR/data
  反代示例：$SRC_DIR/deploy/nginx.example.conf
  日志    ：journalctl -u fox-panel -f
EOF
