#!/bin/sh
set -eu
cd "$(dirname "$0")"

tmp=$(mktemp -d ./.xdb.XXXXXX)
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' HUP INT TERM
v4=ip2region_v4.xdb
v6=ip2region_v6.xdb
for file in "$v4" "$v6"; do
  curl -fsSL --connect-timeout 15 --max-time 180 --retry 3 --retry-all-errors \
    -o "$tmp/$file" "https://raw.githubusercontent.com/lionsoul2014/ip2region/master/data/$file"
done
./ip-region-lookup -check -dir "$tmp"

if cmp -s "$v4" "$tmp/$v4" && cmp -s "$v6" "$tmp/$v6"; then
  echo "地址库没有变化"
  exit 0
fi

# 先保留旧库，替换失败时恢复已经换掉的文件。
for file in "$v4" "$v6"; do
  if [ -f "$file" ]; then
    ln "$file" "$tmp/$file.old"
  fi
done
rollback() {
  for file in "$v4" "$v6"; do
    if [ ! -f "$tmp/$file" ]; then
      if [ -f "$tmp/$file.old" ]; then
        mv -f "$tmp/$file.old" "$file"
      else
        rm -f "$file"
      fi
    fi
  done
  rm -rf "$tmp"
}
trap rollback EXIT
for file in "$v4" "$v6"; do
  mv -f "$tmp/$file" "$file"
done
if [ "${1:-}" = --restart ] && ! systemctl restart ip-region-lookup.service; then
  trap - EXIT
  rollback
  systemctl restart ip-region-lookup.service
  exit 1
fi
trap 'rm -rf "$tmp"' EXIT
echo "地址库已更新"
