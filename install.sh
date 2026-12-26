#!/bin/sh
set -eu
cd "$(dirname "$0")"
dir=$(pwd)
if [ ! -s ip2region_v4.xdb ] || [ ! -s ip2region_v6.xdb ]; then
  ./download.sh
fi
./ip-region-lookup -check
for unit in ip-region-lookup.service ip-region-lookup-update.service ip-region-lookup-update.timer; do
  sed "s#@DIR@#$dir#g" "deploy/$unit" > "/etc/systemd/system/$unit"
done
systemctl disable --now ip-region-lookup.timer 2>/dev/null || true
rm -f /etc/systemd/system/ip-region-lookup.timer /etc/systemd/system/ip-region-lookup-restart.service
systemctl daemon-reload
systemctl enable ip-region-lookup.service
systemctl restart ip-region-lookup.service
systemctl enable --now ip-region-lookup-update.timer
if [ ! -f "$dir/auth.txt" ]; then
  echo "还没有 $dir/auth.txt，服务起来后请求都会是空 404" >&2
fi
