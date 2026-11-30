#!/bin/sh
set -eu
cd "$(dirname "$0")"
curl -fsSL -o ip2region_v4.xdb https://raw.githubusercontent.com/lionsoul2014/ip2region/master/data/ip2region_v4.xdb
curl -fsSL -o ip2region_v6.xdb https://raw.githubusercontent.com/lionsoul2014/ip2region/master/data/ip2region_v6.xdb
