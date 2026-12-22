# 正式静态首页归档

- 来源：生产服务器 `/opt/sub2api-home/index.html`
- 线上预览副本：`/opt/sub2api-preview/index.html`
- Caddy：`api.yuanxinai.xyz` 的 `/` 使用 `root * /opt/sub2api-home` 和 `file_server`
- 文件：`index.html`
- SHA-256：`660ffa3872ad51f3a2130e43113068e8b1b2af94ed13eafae5181fee1c609e4a`
- 文件大小：1,468,321 bytes
- 采集时间：2026-12-22（Asia/Shanghai）

## 发布边界

该目录是独立静态首页，不属于 Sub2API 容器镜像构建内容。更新首页时应单独执行：

1. 先备份 `/opt/sub2api-home/index.html` 和 `/etc/caddy/Caddyfile`；
2. 将新文件上传到临时路径；
3. 校验 SHA-256；
4. 原子替换正式文件；
5. 验证 `/`、`/testHome`、`/home1`、`/login` 和 Caddy 状态；
6. 异常时恢复旧文件，不重启 PostgreSQL/Redis。

不要把此文件误认为 Vue 的 `LandingView.vue`，也不要让 Sub2API 镜像升级覆盖它。
