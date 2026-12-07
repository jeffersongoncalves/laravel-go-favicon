![Laravel Go Favicon](banners/laravel-go-favicon.png)

# Laravel Go Favicon

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-favicon?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-favicon/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-favicon/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-favicon/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-favicon?style=flat-square)](LICENSE.md)

A favicon set for [Laravel for Go](https://go.laravel.com): `/favicon.ico` and `/browserconfig.xml` routes, plus the icon, Apple touch and `msapplication` `<head>` tags. Icons live in `resources/favicon/` and go through the Vite build, so URLs come from the Vite manifest.

Go port of [jeffersongoncalves/laravel-favicon](https://github.com/jeffersongoncalves/laravel-favicon).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-favicon
```

```go
import "github.com/jeffersongoncalves/laravel-go-favicon"

laravel.Options{
	Packages: []laravel.Package{favicon.New()},
}
```

Put the icons in `resources/favicon/` (`favicon.ico`, `favicon-16x16.png`, `favicon-32x32.png`, `favicon-96x96.png`, `android-icon-192x192.png`, `apple-icon-<size>.png` for 57 to 180, `ms-icon-<size>.png` for 70, 144, 150 and 310) and add them to the Vite build inputs.

| Env | Default | |
|---|---|---|
| `FAVICON_ENABLED` | `true` | Registers the routes |
| `FAVICON_FAVICON` | `resources/favicon/favicon.ico` | Vite source of `/favicon.ico`; empty = no route |
| `FAVICON_BROWSERCONFIG_URL` | `/browserconfig.xml` | |
| `FAVICON_TILE_COLOR` | `#ffffff` | |

`Config.BuildPath` (`public/build`) and `Config.BuildURL` (`/build`) locate the Vite build.

## Usage

```go
favicon.From(ctx).Head() // template.HTML: every <link> and <meta> tag, escaped
```

Pass it to your layout data, or read the parts: `IconLinks()`, `AppleLinks()`, `MSApplicationMeta()`, `Asset(source)`, `Content(source)`, `BrowserconfigXML()`. `/favicon.ico` answers `404` until the icon is built.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
