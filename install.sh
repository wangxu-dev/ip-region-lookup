#!/bin/sh
set -eu
cd "$(dirname "$0")"
dir=$(pwd)
sed "s#@DIR@#$dir#g" deploy/ip-region-lookup.service > /etc/systemd/system/ip-region-lookup.service
install -m 644 deploy/ip-region-lookup-restart.service /etc/systemd/system/ip-region-lookup-restart.service
install -m 644 deploy/ip-region-lookup.timer /etc/systemd/system/ip-region-lookup.timer
systemctl daemon-reload
systemctl enable ip-region-lookup.service
systemctl enable --now ip-region-lookup.timer
if [ -x "$dir/ip-region-lookup" ]; then
  systemctl restart ip-region-lookup.service
fi
if [ ! -f "$dir/auth.txt" ]; then
  echo "还没有 $dir/auth.txt，服务起来后请求都会是空 404" >&2
fi
