# SSSGo

Simple Static Site Generator & Minifier in [Go](https://go.dev/)

> [!NOTE]
> - Not intended for production use. Use at your own risk.
> - Internal Markdown renderer only supports a subset of the [CommonMark](https://commonmark.org/) features as of now.

## Layout

Currently, the SSG expects the following file structure for the `root`.

- `content/` - Markdown files to be rendered. File paths map to URL: `content/about.md` -> `/about/`
- `layouts/` - Go `html/template` files. `base.html` is the shell, each Markdown `content` page can pick a layout (default: `page`).
- `layouts/partials/` - Partial layout components.
- `static/` - Assets that do not need rendered and are copied over to output directory.
- `public/` - Default destination for generated output.
- `site.conf` - Newline separated `key:value` site configuration. Keys include `title`, `description`, and `author`.

## Usage

Onetime generate minified `public/`:
```sh
go run github.com/mosesprime/sssgo/cmd/ssg@latest -minify
```

Get SSSGo (no additional dependencies):
```sh
git clone github.com/mosesprime/sssgo
```

Run the example:
```sh
go run ./cmd/ssg -dev -minify -root example
```

Run the SSG:
```sh
go run ./cmd/ssg [flags]
```

SSG Flags:
- `-dev` - build, serve, and watch for changes
- `-addr` - preview address (default `localhost:8080`)
- `-root` - root directory (default `.`)
- `-minify` - minifies text-based assets

Run the minifier separately:
```sh
go run ./cmd/minify [flags] <dir|path>...
```

Minify Flags:
- `-o <dir>` - specify the output directory
- `-w` - enable inplace minification

## Frontmatter

Header used in Markdown files to tell the SSG stuff.

```
---
title: Hello
description: Optional Summary
date: 2000-01-02
layout: page
---
```

## Deployment

- By default `go run ./cmd/ssg -minify` produces `public/` which can be uploaded to any static-site host that uses path based routing.
