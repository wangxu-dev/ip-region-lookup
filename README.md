# ip-region-lookup

启动时拉取 ip2region 的 IPv4、IPv6 地址库，然后只接受白名单来源的查询。

```bash
# 64 位十六进制原文留给调用方。auth.txt 里写的是它的 SHA-256。
token=$(openssl rand -hex 32)
printf '%s' "$token" | sha256sum
```

`auth.txt` 和两个 `.xdb` 放在 `-dir` 目录。一行一条：IPv4 是来源白名单，64 位小写十六进制是密钥哈希。两条独立，满足一条就放行。来源 IPv4 命中后不再看密钥。来源未命中时，密钥正确才放行。两条都没有、密钥没带或密钥错误，都是同一种空 `404`。改完下一次请求生效。

```http
POST /
Authorization: Bearer <64位原文>

{"ip":"1.2.3.4"}
```

通过后固定 `200`：`{"location":{"countryCode":"CN","country":"中国","region":"广东省","city":"广州市"}}`。查不到是 `{"location":null}`。路径或方法不对，也是空 `404`。

在服务器上进入已经建好的目录，执行 `./install.sh`。脚本不新建目录，systemd 的工作目录就是这个目录，监听 `:2658`。每天 00:00（服务器本地时间）重启。如果当时机器是关的，下次开机时 systemd 会补跑这一次。地址库文件的修改时间就是上次拉取成功的时间，未满 24 小时不再下载。GitHub Actions 在 `main` 的代码变更时编译，把二进制上传到 `/root/test/ip-region-lookup` 并重启。

Actions 只需要两个 secret：`CD_HOST`（服务器地址）、`CD_SSH_KEY`（能登录 root 的私钥）。
