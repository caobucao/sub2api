# Aurora 首页预览 v1

这是元欣 AI 新首页的静态预览源码。

## 构建

在本目录执行：

```bash
node build.cjs
```

构建会生成 `testHome.html`。构建过程只使用仓库内已经提交的 `public/` 素材，不读取项目外的密钥、服务器配置或 `生图配置.txt`。

## 本地交互验证

```bash
node verify.cjs
```

线上验证可以使用：

```bash
node verify.cjs --online
```

## 部署边界

这个目录只保存源码、素材和构建脚本。GitHub Actions 只构建和上传构建产物，不包含 SSH、上传服务器、修改 Caddy 或切换正式首页的步骤。

正式首页切换前必须完成 `/home1` 备份，并获得用户明确确认。
