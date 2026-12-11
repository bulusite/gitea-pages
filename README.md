# gitea-pages

简体中文 | [English](README-en.md)

> 面向 [Gitea](https://github.com/go-gitea/gitea) 和 [Forgejo](https://codeberg.org/forgejo/forgejo) 的静态页面服务

[![GitHub: Release](https://img.shields.io/github/v/release/deadnews/gitea-pages?logo=github&logoColor=white)](https://github.com/deadnews/gitea-pages/releases/latest)
[![Docker: ghcr](https://img.shields.io/badge/docker-gray.svg?logo=docker&logoColor=white)](https://github.com/deadnews/gitea-pages/pkgs/container/gitea-pages)
[![CI: Main](https://img.shields.io/github/actions/workflow/status/deadnews/gitea-pages/main.yml?branch=main&logo=github&logoColor=white&label=main)](https://github.com/deadnews/gitea-pages)
[![CI: Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/deadnews/gitea-pages/refs/heads/badges/coverage.json)](https://github.com/deadnews/gitea-pages)

## 安装

```sh
docker pull ghcr.io/bulusite/gitea-pages:latest
```

Compose 参考见 [`compose.dev.yml`](compose.dev.yml)。

## 配置

| 变量                       | 默认值     | 说明                                                |
| -------------------------- | ---------- | --------------------------------------------------- |
| `GITEA_PAGES_SERVER`       |            | Gitea 服务器地址                                    |
| `GITEA_PAGES_TOKEN`        |            | Gitea API 只读 token                                |
| `GITEA_PAGES_BRANCH`       | `gh-pages` | 提供页面的分支                                      |
| `GITEA_PAGES_MULTI_BRANCH` |            | 额外通过 `/{owner}/{repo}/{branch}/` 提供的分支模式 |
| `GITEA_PAGES_ADDR`         | `:8000`    | 监听地址                                            |

- token 需要 `read:repository` 权限。
- token 能读到的每个仓库，其页面分支都会对所有人开放。
- 服务器地址或 token 写错不会导致启动失败：所有页面都返回 404，详见日志。

### 同时服务多个分支

`GITEA_PAGES_MULTI_BRANCH` 列出通过 `/{owner}/{repo}/{branch}/` 提供的分支模式，
带不带方括号都可以：`[main,release/**]` 或 `main,release/**`。

```yml
environment:
  GITEA_PAGES_BRANCH: master
  GITEA_PAGES_MULTI_BRANCH: "[main,release/**]"
```

值要加引号：不加引号的 `[main,dev]` 会被 YAML 解析成数组，而 Compose 要求字符串。

模式使用 Gitea 分支保护规则的 [glob 语法](https://github.com/gobwas/glob)，匹配整个分支名：

- `main` 只匹配 main 分支。
- `*` 匹配所有不含斜杠的分支名，例如 `dev`、`main`，但不包括 `release/1.2`。
- `**` 匹配所有分支名，包括带斜杠的。
- 模式写错会导致启动失败。

| 请求                                    | 提供                 |
| --------------------------------------- | -------------------- |
| `/myorg/myrepo/assets/style.css`        | `GITEA_PAGES_BRANCH` |
| `/myorg/myrepo/master/assets/style.css` | `master` 分支        |
| `/myorg/myrepo/release/1.2/index.html`  | `release/1.2` 分支   |

- 分支取请求路径中最长的、既是仓库里真实存在的分支又命中模式的前缀，因此带斜杠的分支名也能用。
- 没有命中任何分支的路径仍走 `GITEA_PAGES_BRANCH`，已有 URL 不受影响。
  只有当同名分支真实存在时，它才会遮蔽 `GITEA_PAGES_BRANCH` 下的同名目录。
- 分支名来自 Gitea API，每个仓库缓存 1 分钟。
- 不设置 `GITEA_PAGES_MULTI_BRANCH` 时保持单分支行为，URL 的解析方式与以前一致。
- `/myorg/myrepo/dev` 会 301 跳转到 `/myorg/myrepo/dev/`。

## 部署站点

用任意 CI 步骤推送到页面分支即可：

```yml
- name: Deploy Docs
  uses: peaceiris/actions-gh-pages@v4
  with:
    github_token: ${{ secrets.GITHUB_TOKEN }}
    force_orphan: true
    publish_dir: site
```

## 端点

### GET /health

健康检查端点。

```sh
curl http://127.0.0.1:8000/health
```

### GET /{owner}/{repo}/{path...}

从指定仓库的页面分支提供静态文件。

```sh
# 提供 owner/repo 页面分支下的 index.html
curl http://127.0.0.1:8000/myorg/myrepo/

# 提供指定文件
curl http://127.0.0.1:8000/myorg/myrepo/assets/style.css
```

### GET /{owner}/{repo}/{branch}/{path...}

从 `GITEA_PAGES_MULTI_BRANCH` 中列出的分支提供静态文件。

```sh
# 提供 owner/repo 的 master 分支下的 index.html
curl http://127.0.0.1:8000/myorg/myrepo/master/

# 提供 dev 分支下的指定文件
curl http://127.0.0.1:8000/myorg/myrepo/dev/assets/style.css
```
