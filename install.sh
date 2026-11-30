#!/bin/sh
set -eu
cd "$(dirname "$0")"
dir=$(pwd)
sed "s#@DIR@#$dir#g" deploy/ip-region-lookup.service > /etc/systemd/system/ip-region-lookup.service
systemctl daemon-reload
systemctl disable --now ip-region-lookup.timer 2>/dev/null || true
rm -f /etc/systemd/system/ip-region-lookup.timer /etc/systemd/system/ip-region-lookup-restart.service
systemctl daemon-reload
systemctl enable ip-region-lookup.service
if [ -x "$dir/ip-region-lookup" ]; then
  systemctl restart ip-region-lookup.service
fi
if [ ! -f "$dir/auth.txt" ]; then
  echo "还没有 $dir/auth.txt，服务起来后请求都会是空 404" >&2
fi
