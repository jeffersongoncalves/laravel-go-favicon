// Package favicon is a favicon set for Laravel for Go: /favicon.ico and /browserconfig.xml routes,
// plus the icon, Apple touch and msapplication <head> tags. Icons live in resources/favicon/ and
// go through the Vite build, so URLs come from the Vite manifest.
package favicon

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

var (
	appleSizes = []string{"57x57", "60x60", "72x72", "76x76", "114x114", "120x120", "144x144", "152x152", "180x180"}
	iconSizes  = [][2]string{{"192x192", "android-icon-192x192.png"}, {"32x32", "favicon-32x32.png"},
		{"96x96", "favicon-96x96.png"}, {"16x16", "favicon-16x16.png"}}
)

// Config is the package config, read from FAVICON_* env vars.
type Config struct {
	// Enabled (FAVICON_ENABLED, default true) registers the routes.
	Enabled bool
	// Favicon (FAVICON_FAVICON) is the Vite source of /favicon.ico, default
	// resources/favicon/favicon.ico. Empty = no /favicon.ico route.
	Favicon string
	// BrowserconfigURL (FAVICON_BROWSERCONFIG_URL), default /browserconfig.xml.
	BrowserconfigURL string
	// TileColor (FAVICON_TILE_COLOR), default #ffffff.
	TileColor string
	// BuildPath is the Vite build directory on disk, default public/build.
	BuildPath string
	// BuildURL is the public URL of the build directory, default /build.
	BuildURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{Enabled: true, Favicon: "resources/favicon/favicon.ico", BrowserconfigURL: "/browserconfig.xml",
		TileColor: "#ffffff", BuildPath: filepath.Join("public", "build"), BuildURL: "/build"}
}

// Link is a <link> tag; Type may be empty.
type Link struct{ Rel, Type, Sizes, Href string }

// Meta is a <meta> tag.
type Meta struct{ Name, Content string }

// Favicon is the package and the service.
type Favicon struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Favicon {
	f := &Favicon{configure: configure, config: DefaultConfig()}
	for _, c := range configure {
		c(&f.config)
	}
	return f
}

// WithConfig returns the service for cfg, without the package's env reading.
func WithConfig(cfg Config) *Favicon { return &Favicon{config: cfg} }

// Register reads FAVICON_*, installs the service and, when enabled, GET /browserconfig.xml and
// GET /favicon.ico (web group).
func (f *Favicon) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.Enabled = env.Bool("FAVICON_ENABLED", true)
	cfg.Favicon = env.String("FAVICON_FAVICON", cfg.Favicon)
	if v := env.String("FAVICON_BROWSERCONFIG_URL", ""); v != "" {
		cfg.BrowserconfigURL = v
	}
	if v := env.String("FAVICON_TILE_COLOR", ""); v != "" {
		cfg.TileColor = v
	}
	for _, c := range f.configure {
		c(&cfg)
	}
	f.config = cfg
	app.Services(f)
	if cfg.Enabled {
		app.Web(func(route *routing.Router, _ *config.Config) {
			route.Get("/browserconfig.xml", f.Browserconfig).Name("favicon.browserconfig")
			if cfg.Favicon != "" {
				route.Get("/favicon.ico", f.Ico).Name("favicon.ico")
			}
		})
	}
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Favicon { return laravel.ServicesOf[*Favicon](ctx) }

// Config returns the settings in use.
func (f *Favicon) Config() Config { return f.config }

// built is the built file of a Vite source (resources/favicon/x.png → assets/x-abc123.png), or
// the source itself when it isn't in the manifest.
func (f *Favicon) built(source string) string {
	var manifest map[string]struct {
		File string `json:"file"`
	}
	if b, err := os.ReadFile(filepath.Join(f.config.BuildPath, "manifest.json")); err == nil && json.Unmarshal(b, &manifest) == nil {
		if entry, ok := manifest[source]; ok && entry.File != "" {
			return entry.File
		}
	}
	return source
}

// Asset is the public URL of a Vite source.
func (f *Favicon) Asset(source string) string {
	return strings.TrimRight(f.config.BuildURL, "/") + "/" + f.built(source)
}

// Content is the bytes of a built Vite source; ok is false when it isn't built.
func (f *Favicon) Content(source string) ([]byte, bool) {
	b, err := os.ReadFile(filepath.Join(f.config.BuildPath, filepath.FromSlash(f.built(source))))
	return b, err == nil
}

func (f *Favicon) icon(file string) string { return f.Asset("resources/favicon/" + file) }

// IconLinks are the PNG icon links.
func (f *Favicon) IconLinks() []Link {
	links := make([]Link, 0, len(iconSizes))
	for _, s := range iconSizes {
		links = append(links, Link{Rel: "icon", Type: "image/png", Sizes: s[0], Href: f.icon(s[1])})
	}
	return links
}

// AppleLinks are the Apple touch icon links.
func (f *Favicon) AppleLinks() []Link {
	links := make([]Link, 0, len(appleSizes))
	for _, size := range appleSizes {
		links = append(links, Link{Rel: "apple-touch-icon", Sizes: size, Href: f.icon("apple-icon-" + size + ".png")})
	}
	return links
}

// MSApplicationMeta are the Windows tile tags.
func (f *Favicon) MSApplicationMeta() []Meta {
	return []Meta{{"msapplication-TileColor", f.config.TileColor}, {"msapplication-TileImage", f.icon("ms-icon-144x144.png")}}
}

// esc escapes HTML/XML attributes like PHP htmlspecialchars (' → &#039;).
func esc(value string) string {
	return strings.NewReplacer("&#39;", "&#039;", "&#34;", "&quot;").Replace(html.EscapeString(value))
}

// Head is every <head> tag, escaped: drop it into a layout ({{ favicon }}).
func (f *Favicon) Head() template.HTML {
	var b strings.Builder
	for _, l := range append(f.IconLinks(), f.AppleLinks()...) {
		kind := ""
		if l.Type != "" {
			kind = ` type="` + l.Type + `"`
		}
		fmt.Fprintf(&b, "<link rel=\"%s\"%s sizes=\"%s\" href=\"%s\">\n", l.Rel, kind, l.Sizes, esc(l.Href))
	}
	for _, m := range f.MSApplicationMeta() {
		fmt.Fprintf(&b, "<meta name=\"%s\" content=\"%s\">\n", m.Name, esc(m.Content))
	}
	fmt.Fprintf(&b, "<meta name=\"msapplication-config\" content=\"%s\">\n", esc(f.config.BrowserconfigURL))
	return template.HTML(b.String())
}

// BrowserconfigXML is the browserconfig.xml document.
func (f *Favicon) BrowserconfigXML() string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<browserconfig>
    <msapplication>
        <tile>
            <square70x70logo src="%s"/>
            <square150x150logo src="%s"/>
            <square310x310logo src="%s"/>
            <TileColor>%s</TileColor>
        </tile>
    </msapplication>
</browserconfig>`, esc(f.icon("ms-icon-70x70.png")), esc(f.icon("ms-icon-150x150.png")),
		esc(f.icon("ms-icon-310x310.png")), esc(f.config.TileColor))
}

// Browserconfig is GET /browserconfig.xml.
func (f *Favicon) Browserconfig(*web.Request) *web.Response {
	res := web.Text(f.BrowserconfigXML())
	res.Header.Set("Content-Type", "application/xml")
	return res
}

// Ico is GET /favicon.ico: the built icon, 404 when it isn't built.
func (f *Favicon) Ico(*web.Request) *web.Response {
	b, ok := f.Content(f.config.Favicon)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	res := web.Text(string(b))
	res.Header.Set("Content-Type", "image/x-icon")
	return res
}
