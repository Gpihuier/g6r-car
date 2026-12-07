#!/bin/sh
# 在 Mac 上为同一 Wi-Fi 内的手机构建调试包，并发布应用的局域网端口。
set -eu
cd "$(dirname "$0")/.."
root=$(pwd)
LAN_IP=${LAN_IP:-$(ipconfig getifaddr "${LAN_INTERFACE:-en0}" 2>/dev/null || true)}
if ! ifconfig -a | awk -v ip="$LAN_IP" '$1 == "inet" && $2 == ip && ip !~ /^127\./ { found=1 } END { exit !found }'; then
    echo '未找到本机的局域网 IPv4 地址。请指定无线网卡（例如 LAN_INTERFACE=en1）或设置 LAN_IP。' >&2
    exit 1
fi
export LAN_IP
export APP_PORT="${APP_PORT:-8080}"
origin="http://$LAN_IP:$APP_PORT"

# 开发者工具可能已在导入目录内保存 AppID 和个人配置，先在临时目录完成编译。
mkdir -p miniapp/dist
stage=$(mktemp -d "$root/miniapp/dist/.lan-build.XXXXXX")
trap 'rm -rf "$stage"' EXIT
docker run --rm -v "$root/miniapp:/work" -w /work \
    -e "VITE_API_ORIGIN=$origin" -e "UNI_OUTPUT_DIR=/work/dist/${stage##*/}/mp-weixin" \
    node:18.20.8 sh -ec '
        if [ ! -x node_modules/.bin/uni ]; then npm ci; fi
        ./node_modules/.bin/uni build -p mp-weixin
    '

APP_BIND=127.0.0.1 docker compose -f devlops/docker-compose.yml -f devlops/docker-compose.lan.yml up -d --no-build app
curl --noproxy '*' --connect-timeout 2 --max-time 5 --retry 6 --retry-connrefused --retry-delay 1 -fsS "$origin/api/health"

target="$root/miniapp/dist/build/mp-weixin"
mkdir -p "$target"
if [ ! -f "$target/project.config.json" ]; then
    cp "$stage/mp-weixin/project.config.json" "$target/"
fi
rsync -a --exclude='/project.config.json' --exclude='/project.private.config.json' "$stage/mp-weixin/" "$target/"
printf '\n真机 API 地址：%s\n手机浏览器检查：%s/api/health\n微信开发者工具项目：%s\n' "$origin" "$origin" "$target"
