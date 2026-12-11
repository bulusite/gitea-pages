# gitea-pages

> A static pages server for [Gitea](https://github.com/go-gitea/gitea) and [Forgejo](https://codeberg.org/forgejo/forgejo)

[![GitHub: Release](https://img.shields.io/github/v/release/deadnews/gitea-pages?logo=github&logoColor=white)](https://github.com/deadnews/gitea-pages/releases/latest)
[![Docker: ghcr](https://img.shields.io/badge/docker-gray.svg?logo=docker&logoColor=white)](https://github.com/deadnews/gitea-pages/pkgs/container/gitea-pages)
[![CI: Main](https://img.shields.io/github/actions/workflow/status/deadnews/gitea-pages/main.yml?branch=main&logo=github&logoColor=white&label=main)](https://github.com/deadnews/gitea-pages)
[![CI: Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/deadnews/gitea-pages/refs/heads/badges/coverage.json)](https://github.com/deadnews/gitea-pages)

## Installation

```sh
docker pull ghcr.io/deadnews/gitea-pages
```

See [`compose.dev.yml`](compose.dev.yml) for a Compose reference.

## Configuration

| Variable                   | Default    | Description                                            |
| -------------------------- | ---------- | ------------------------------------------------------ |
| `GITEA_PAGES_SERVER`       |            | Gitea server URL                                       |
| `GITEA_PAGES_TOKEN`        |            | Gitea API read token                                   |
| `GITEA_PAGES_BRANCH`       | `gh-pages` | Branch to serve pages from                             |
| `GITEA_PAGES_MULTI_BRANCH` |            | Branches also served under `/{owner}/{repo}/{branch}/` |
| `GITEA_PAGES_ADDR`         | `:8000`    | Listen address                                         |

- The token needs the `read:repository` scope.
- The pages branch of every repository the token can read is served to anyone.
- A wrong server URL or token doesn't fail startup: every page answers 404, see the log.

### Serving several branches

`GITEA_PAGES_MULTI_BRANCH` lists the branches served under `/{owner}/{repo}/{branch}/`,
with or without brackets: `[master,dev]` or `master,dev`.

```yml
environment:
  GITEA_PAGES_BRANCH: master
  GITEA_PAGES_MULTI_BRANCH: "[master,dev]"
```

Quote the value: an unquoted `[master,dev]` is a YAML sequence, and Compose expects a string.

| Request                                 | Serves                                         |
| --------------------------------------- | ---------------------------------------------- |
| `/myorg/myrepo/assets/style.css`        | `GITEA_PAGES_BRANCH`                           |
| `/myorg/myrepo/master/assets/style.css` | `master`                                       |
| `/myorg/myrepo/dev/assets/style.css`    | `dev`                                          |
| `/myorg/myrepo/other/assets/style.css`  | `GITEA_PAGES_BRANCH`, read as an ordinary path |

- Leaving `GITEA_PAGES_MULTI_BRANCH` unset keeps the single-branch behavior, URLs are read as before.
- A first path segment matching a listed branch is always read as a branch,
  so a directory of the same name in `GITEA_PAGES_BRANCH` is shadowed.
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
