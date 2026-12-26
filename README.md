# ip-region-lookup

启动时读取本地 ip2region 的 IPv4、IPv6 地址库，只接受通过来源或密钥校验的查询。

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

## 安装和更新

在服务器上把 Linux 二进制 `ip-region-lookup`、`auth.txt`、`install.sh`、`download.sh` 和 `deploy/` 放在同一目录，进入目录执行 `./install.sh`。缺少地址库时会先下载。服务在这个目录运行，监听 `:2658`。安装会重启服务。

每周一北京时间 04:00，systemd 运行 `download.sh --restart`。关机错过的任务会在开机后补跑。下载需要支持 `--retry-all-errors` 的 curl。每份库最多重试 3 次，两份都通过 `./ip-region-lookup -check` 才替换。内容没变就不重启。下载或校验失败时保留旧库，可查看日志后手动重试。

```bash
systemctl list-timers ip-region-lookup-update.timer
systemctl start ip-region-lookup-update.service
journalctl -u ip-region-lookup-update.service -n 30 --no-pager
systemctl is-active ip-region-lookup.service
```

## 部署

GitHub Actions 在 `main` 的 Go 代码或依赖变更时编译，把二进制上传到 `/root/test/ip-region-lookup` 并重启。需要两个 secret，`CD_HOST`（服务器地址）和 `CD_SSH_KEY`（能登录 root 的私钥）。

脚本和 systemd 文件需要单独同步。等新版二进制部署成功后，在仓库根目录执行以下命令。首次从每日任务迁移时，先确认没有正在运行的 data 任务，验证定时器和手动更新成功后再删除每日工作流。

```bash
dir=/root/test/ip-region-lookup
scp -r install.sh download.sh deploy "cd:$dir/"
ssh cd "cd $dir && ./install.sh && systemctl start ip-region-lookup-update.service"
ssh cd 'systemctl is-active ip-region-lookup.service && systemctl list-timers ip-region-lookup-update.timer'
ssh cd 'journalctl -u ip-region-lookup-update.service -n 30 --no-pager'
```

需要暂停更新时执行 `systemctl disable --now ip-region-lookup-update.timer`，主服务继续使用本地库。回退到旧版二进制前先停用定时器并确认更新任务已结束，旧版不支持 `-check`。
