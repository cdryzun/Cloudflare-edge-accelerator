# Cloudflare edge accelerator


# 我想基于 Go lang 实现一个 CF 代理加速器。实现方式。

1. 绑定需要监听的域名，或列表，可以支持绑定多个域名，并提取第一个调用 dns 查询获取到第一个域名的 ip 地址作为基础 IP 地址写入到 /etc/hosts 文件下。示例:
a.com b.com , a.com dns 查询到 ip 为 `1.1.1.1`，检查 /etc/hosts 是否有对应域名记录，有则删除，没有则写入
```bash
cat /etc/hosts
1.1.1.1 a.com b.com
```
  1. 使用工具按照配置的定时周期定时执行该工具获取到最快的 IP 地址，更新到 `/etc/hosts` 中。`/root/go/src/gitlab.treesir.pub/treesir.org/cloudflare-edge-accelerator/scripts/cfst_hosts.sh` 是一个 bash 脚本的实现。但是我需要转换为 golang 程序。`cfst` 程序可以通过 `https://github.com/XIU2/CloudflareSpeedTest/releases/download/v2.3.4/cfst_linux_amd64.tar.gz` 该连接进行下载。并安装，不需要没错多安装，且检测不存在时再安装。 `v2.3.4` 版本变更后，该程序需要可以识别并更新对应的 `cfst` 版本。

3. 程序需要需要可以 daemon 守护进程自动按 cron 维护 /etc/hosts 。

## 安装 & 使用

1. 程序需要可以通过一键脚本安装 并配置服务自启动 & 环境变量的配置注入。示例:
curl -L https://raw.githubusercontent.com/nezhahq/scripts/main/agent/install.sh -o install.sh && chmod +x install.sh && env NZ_SERVER=nezha.cpinnov.run:443 NZ_TLS=true NZ_CLIENT_SECRET=IZ0HD1BBEncHIe7lt1QtTgPgNBF3R4so ./install.sh

注意: `install.sh` 同时需要具备一键卸载功能 