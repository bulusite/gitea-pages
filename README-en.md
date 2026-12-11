# gitea-pages

[English](README-en.md) | 简体中文

> A static pages server for [Gitea](https://github.com/go-gitea/gitea) and [Forgejo](https://codeberg.org/forgejo/forgejo)

[![GitHub: Release](https://img.shields.io/github/v/release/deadnews/gitea-pages?logo=github&logoColor=white)](https://github.com/deadnews/gitea-pages/releases/latest)
[![Docker: ghcr](https://img.shields.io/badge/docker-gray.svg?logo=docker&logoColor=white)](https://github.com/deadnews/gitea-pages/pkgs/container/gitea-pages)
[![CI: Main](https://img.shields.io/github/actions/workflow/status/deadnews/gitea-pages/main.yml?branch=main&logo=github&logoColor=white&label=main)](https://github.com/deadnews/gitea-pages)
[![CI: Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/deadnews/gitea-pages/refs/heads/badges/coverage.json)](https://github.com/deadnews/gitea-pages)

## Installation

```sh
docker pull ghcr.io/bulusite/gitea-pages:latest
```

Compose example, with the token in a `.env` file next to it (`GITEA_PAGES_TOKEN=your-read-token`):

```yml
services:
  gitea-pages:
    image: ghcr.io/bulusite/gitea-pages:latest
    container_name: gitea-pages
    restart: unless-stopped
    ports:
      - "43001:8000"
    environment:
      TZ: Asia/Shanghai
      GITEA_PAGES_SERVER: http://gitea.example.com
      GITEA_PAGES_TOKEN: ${GITEA_PAGES_TOKEN}
      GITEA_PAGES_BRANCH: master
      GITEA_PAGES_MULTI_BRANCH: "*"
      # GITEA_PAGES_MULTI_BRANCH: main, release/**
      GITEA_PAGES_ADDR: ":8000"
```

- The left side of `ports` is the host port, the right side must match `GITEA_PAGES_ADDR`.
- Quote `GITEA_PAGES_MULTI_BRANCH` when it starts with `*` or uses brackets.

See [`compose.dev.yml`](compose.dev.yml) for a local build reference.

## Configuration

| Variable                   | Default    | Description                                                   |
| -------------------------- | ---------- | ------------------------------------------------------------- |
| `GITEA_PAGES_SERVER`       |            | Gitea server URL                                              |
| `GITEA_PAGES_TOKEN`        |            | Gitea API read token                                          |
| `GITEA_PAGES_BRANCH`       | `gh-pages` | Branch to serve pages from                                    |
| `GITEA_PAGES_MULTI_BRANCH` |            | Branch patterns also served under `/{owner}/{repo}/{branch}/` |
| `GITEA_PAGES_ADDR`         | `:8000`    | Listen address                                                |

- The token needs the `read:repository` scope.
- The pages branch of every repository the token can read is served to anyone.
- A wrong server URL or token doesn't fail startup: every page answers 404, see the log.

### Serving several branches

By default gitea-pages serves a single branch (`GITEA_PAGES_BRANCH`). With several
branches enabled, one repository can serve pages from many branches at once: the default
branch keeps its URLs, and every other branch is reached by name, which suits publishing
a stable version and previews side by side.

`GITEA_PAGES_MULTI_BRANCH` lists the branch patterns to serve, separated by commas,
with or without brackets:

```yml
environment:
  GITEA_PAGES_BRANCH: master
  GITEA_PAGES_MULTI_BRANCH: main, release/**
```

| Address                                      | Serves                              |
| -------------------------------------------- | ----------------------------------- |
| `http://127.0.0.1:8000/myorg/myrepo/`        | `GITEA_PAGES_BRANCH`, URL unchanged |
| `http://127.0.0.1:8000/myorg/myrepo/master/` | branch `master`                     |
| `http://127.0.0.1:8000/myorg/myrepo/dev/`    | branch `dev`                        |

The table assumes the patterns list `master` and `dev`; with `main, release/**` it works the same
way, the branch name in the address is just the one you want, for example `release/1.2`.
Replace `myorg/myrepo` with your own repository path.

Quote the value when it starts with `*` (for example a bare `*`) or uses brackets,
otherwise YAML reads it as an alias or a sequence. A value starting with a plain
character, such as `main, release/**`, needs no quotes.

Patterns use the [glob syntax](https://github.com/gobwas/glob) of Gitea branch protection rules
and match a whole branch name:

- `main` matches the branch `main` only.
- `*` matches any branch name without a slash, so `dev` and `main` but not `release/1.2`.
- `**` matches any branch name, slashes included.
- An invalid pattern fails startup.

- The branch is the longest prefix of the request path that names an existing branch of the
  repository and matches a pattern, so branch names containing slashes work.
- Paths that name no such branch stay on `GITEA_PAGES_BRANCH`, which keeps existing URLs working.
  A branch shadows a directory of the same name in `GITEA_PAGES_BRANCH` only when that branch exists.
- Branch names come from the Gitea API and are cached for a minute per repository.
- Leaving `GITEA_PAGES_MULTI_BRANCH` unset keeps the single-branch behavior, URLs are read as before.
- `/myorg/myrepo/dev` redirects to `/myorg/myrepo/dev/`.

## Deploying a site

Deploy with any CI step that pushes to the pages branch:

```yml
- name: Deploy Docs
  uses: peaceiris/actions-gh-pages@v4
  with:
    github_token: ${{ secrets.GITHUB_TOKEN }}
    force_orphan: true
    publish_dir: site
```

## Endpoints

### GET /health

Health check endpoint.

```sh
curl http://127.0.0.1:8000/health
```

### GET /{owner}/{repo}/{path...}

Serves static files from the pages branch of the specified repository.

```sh
# Serves index.html from the pages branch of owner/repo
curl http://127.0.0.1:8000/myorg/myrepo/

# Serves a specific file
curl http://127.0.0.1:8000/myorg/myrepo/assets/style.css
```

### GET /{owner}/{repo}/{branch}/{path...}

Serves static files from a branch listed in `GITEA_PAGES_MULTI_BRANCH`.

```sh
# Serves index.html from the master branch of owner/repo
curl http://127.0.0.1:8000/myorg/myrepo/master/

# Serves a specific file from the dev branch
curl http://127.0.0.1:8000/myorg/myrepo/dev/assets/style.css
```
