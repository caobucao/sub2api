# 元欣 AI 首页改版

## 文档用途

这份文档记录首页改版的最终协作方案，供后续上下文恢复、代码审查和人工部署时使用。

更新时间为 2026-12-19。

本方案已经得到用户确认，采用 GitHub 自动检查与构建，人工部署和人工验收。不会做全自动生产部署。

## 当前状态

- 预览页已经部署到 [https://api.yuanxinai.xyz/testHome](https://api.yuanxinai.xyz/testHome)
- 正式首页 `/` 尚未修改
- `/home`、`/login`、`/model-plaza` 尚未修改
- 旧正式首页尚未创建 `/home1` 备份入口，因为正式切换还没有开始
- 站点 Logo 使用 `网站Logo/logo-aurora-app.png`
- 底部模型顺序为 GPT、Claude、Gemini、Grok、Deepseek、GLM、Kimi、MiniMax
- 图片顺序已经按底部模型顺序整理
- 跳跃点击模型时使用连续划过动画，不直接刷新图片区域
- GLM 图标已经改为智谱圆点星群样式
- 当前首页源代码位于 `home-preview/`
- `home-preview/` 已整理到 `sub2api/docs/redesign/home-preview-v1/`
- 本次记录不会写入密钥、服务器密码或 `生图配置.txt`

## GitHub 与生产版本背景

项目 Git 仓库位于 `sub2api/`。

- GitHub 仓库为 `https://github.com/caobucao/sub2api.git`
- 上游仓库为 `https://github.com/Wei-Shaw/sub2api.git`
- 生产 Sub2API 版本为 `0.2.30`
- 生产提交为 `ffc4ad2c9ad29ea6973adc05db790c381be78d`
- 生产镜像 index digest 为 `sha256:54169a7cd32d6b8beffa9a0fb468aaaaa2dd8d265fc36efe1d2ef1202af18c36`
- `upgrade/v0.2.30` 已指向生产发布提交
- 本地 `custom/frontend-redesign` 与远程分支存在分叉，不能直接强推或当作本次改版的干净基线

首页改版应从 `upgrade/v0.2.30` 核对并建立独立分支。执行前先 `git fetch --all`，确认远程引用和工作区状态，不覆盖现有分支。

## 与升级评估文件的关系

`UPGRADE-v0.2.30-REVIEW.md` 是 2026-12-17 的 Sub2API 核心版本升级评估和执行记录。该文件不是本次首页改版的直接执行命令。

其中已经完成的核心升级包括：

- GitHub Actions 测试和构建
- GHCR 镜像构建与 digest 记录
- 生产备份
- 用户确认后的应用容器切换
- 生产健康检查和回退准备

本次首页改版继续沿用其中的安全约束：

- 不强制推送 Git
- 生产变更前先备份
- 生产切换前展示变更内容和回退方式
- 不重建 PostgreSQL 或 Redis
- 不删除数据卷
- 不修改 DNS、防火墙或 SSH
- 出现异常时保留现场，不擅自恢复数据库

## 部署模式

最终模式是自动化 CI 加人工 CD。

### GitHub 自动完成的部分

- 保存首页源代码和素材
- 保存提交记录和版本历史
- 运行静态构建和页面验证
- 生成可下载的构建产物
- 记录提交 SHA 和构建文件 SHA-256

### GitHub 不会自动完成的部分

- 不通过 SSH 登录服务器
- 不自动上传首页
- 不自动修改 Caddyfile
- 不自动 reload Caddy
- 不自动切换正式首页
- 不自动重启应用、PostgreSQL 或 Redis

## 执行阶段

### 阶段一，整理 GitHub 源码

1. 读取当前 Git 状态并执行 `git fetch --all`。
2. 从 `upgrade/v0.2.30` 建立独立的首页改版分支。
3. 将 `home-preview` 的源码、素材、构建脚本和验证脚本纳入仓库。
4. 排除密钥、服务器配置、`生图配置.txt` 和其他敏感文件。
5. 审查页面文件和资源体积。
6. 提交并推送到 GitHub。
7. 不强推，不覆盖 `custom/frontend-redesign` 或 `upgrade/v0.2.30`。

建议的分支名称为 `feature/homepage-redesign-v1`。如果执行时发现同名分支已经存在，应先检查其历史再决定是否继续使用。

### 阶段二，GitHub 构建和验证

GitHub Actions 只运行检查和构建，不包含服务器部署步骤。

验证内容包括：

- 静态文件构建
- 页面脚本和资源完整性
- 桌面、平板和手机布局
- 模型顺序和图片顺序
- 点击模型时的连续划过动画
- 键盘操作和触摸滑动
- 中英文切换
- Logo 和模型图标
- 关键路由不被首页资源覆盖

构建完成后保存构建产物、提交 SHA 和 SHA-256。人工部署只使用经过验证的构建产物。

### 阶段三，人工部署测试页

将构建产物人工上传到 `/testHome`，不修改正式 `/`。

测试页验收重点包括：

- 页面视觉效果
- 模型图片切换
- 连续点击和跳跃点击
- 移动端触摸体验
- 浏览器控制台无异常
- `/home`、`/login`、`/model-plaza` 正常

### 阶段四，用户验收

只有用户明确确认测试页可以上线，才进入正式切换阶段。

在用户确认之前：

- 不修改正式首页 `/`
- 不创建会被误认为正式备份的 `/home1`
- 不修改 Caddy 正式路由
- 不重启应用容器

### 阶段五，正式切换前备份

正式切换前必须完成：

1. 备份当前 `/etc/caddy/Caddyfile`。
2. 保存当前正式首页文件。
3. 确认旧首页能够独立部署到 `/home1`。
4. 将旧首页部署到 [https://api.yuanxinai.xyz/home1](https://api.yuanxinai.xyz/home1)。
5. 校验旧首页、备份文件和新首页构建产物。
6. 向用户展示备份位置、构建 SHA、文件 SHA-256、影响范围和回滚方式。

如果旧首页依赖无法独立复制的动态资源，先暂停切换并完善备份方式。

### 阶段六，人工切换正式首页

用户再次明确确认后才执行：

1. 将新首页上传到独立临时目录。
2. 校验文件完整性和 SHA-256。
3. 使用精确的 `/` 路由替换首页。
4. 保留 `/home`、`/login`、`/model-plaza` 等原有应用路由。
5. 先执行 Caddy 配置校验。
6. 校验通过后 reload Caddy。
7. 不重启 PostgreSQL、Redis，也不重建整个应用容器。

### 阶段七，上线检查

检查以下入口和服务：

- `/`
- `/home1`
- `/testHome`
- `/home`
- `/login`
- `/model-plaza`
- 桌面和移动端页面
- 模型点击和划过动画
- Caddy 状态
- 应用容器健康状态
- 浏览器控制台错误

## 回滚方案

如果首页上线后出现问题：

1. 停止继续修改。
2. 保留现场和日志。
3. 恢复正式首页文件。
4. 恢复旧 Caddyfile。
5. reload Caddy。
6. 确认 `/home1` 仍然可以访问。
7. 不执行数据库恢复，除非另行确认。

## 执行记录

### 2026-12-19，已完成第一阶段

- 从 `upgrade/v0.2.30` 创建本地分支 `feature/homepage-redesign-v1`
- 本地提交为 `a630e945b`
- 已加入静态首页源码、素材、构建脚本、交互验证脚本和部署方案文档
- 已加入 `.github/workflows/homepage-preview.yml`
- GitHub 工作流只构建和上传产物，不包含部署步骤
- 本地构建和交互验证通过
- 已人工更新测试页 [https://api.yuanxinai.xyz/testHome](https://api.yuanxinai.xyz/testHome)
- 远端 Caddy 配置校验通过并保持 active
- 测试页构建文件 SHA-256 为 `660ffa3872ad51f3a2130e43113068e8b1b2af94ed13eafae5181fee1c609e4a`
- 本次测试页更新备份了 Caddyfile 和原测试页文件
- 线上浏览器交互验证通过
- `/`、`/home`、`/login`、`/model-plaza` 均返回 200
- 正式首页 `/` 未修改

### GitHub 推送状态

本机 GitHub fetch 已成功。推送 `feature/homepage-redesign-v1` 时，Git Credential Manager 没有提供可用的 GitHub 凭据，因此远程 push 尚未完成。

当前处理方式是保留本地提交，不修改远程已有分支，不强推，也不在文件中记录任何凭据。恢复 GitHub 登录后，继续执行：

```bash
git push -u origin feature/homepage-redesign-v1
```

### 测试页验收门槛

测试页已经部署并通过自动化线上检查。正式首页切换仍需用户实际验收视觉和交互效果，并明确确认可以切换正式首页。

## 当前未执行事项

截至本文件更新时间，以下动作尚未执行：

- 尚未把 `feature/homepage-redesign-v1` 推送到 GitHub
- 尚未等待 GitHub Actions 运行结果
- 尚未修改正式首页 `/`
- 尚未创建正式首页 `/home1` 备份入口
- 尚未执行正式生产切换

当前阶段只完成源码提交和测试页部署，没有执行正式首页切换。

## 后续恢复上下文时的首要检查

1. 先读取本文件。
2. 再读取 `UPGRADE-v0.2.30-REVIEW.md` 和 `SUB2API-运维摘要.md`。
3. 检查 `sub2api/` 的 Git 分支和工作区状态。
4. 检查 `home-preview/` 是否已经纳入 GitHub。
5. 检查 [https://api.yuanxinai.xyz/testHome](https://api.yuanxinai.xyz/testHome) 当前版本。
6. 未得到用户正式切换确认前，不修改 `/`。

