package favicon_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-favicon"
)

// build is a fake Vite build: manifest + a hashed favicon.
func build(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"resources/favicon/favicon.ico": {"file": "assets/favicon-abc.ico"},
		"resources/favicon/ms-icon-70x70.png": {"file": "assets/ms-icon-70x70-def.png"}}`
	for name, content := range map[string]string{"manifest.json": manifest, "assets/favicon-abc.ico": "ICO"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestResolvesAssetsAndRendersTags(t *testing.T) {
	cfg := favicon.DefaultConfig()
	cfg.BuildPath, cfg.TileColor = build(t), `#0a0"x`
	f := favicon.WithConfig(cfg)

	if got := f.Asset("resources/favicon/favicon.ico"); got != "/build/assets/favicon-abc.ico" {
		t.Errorf("asset = %s", got)
	}
	if got := f.Asset("resources/favicon/missing.png"); got != "/build/resources/favicon/missing.png" {
		t.Errorf("missing = %s", got)
	}
	if b, ok := f.Content("resources/favicon/favicon.ico"); !ok || string(b) != "ICO" {
		t.Errorf("content = %q %v", b, ok)
	}

	head := string(f.Head())
	for _, want := range []string{
		`<link rel="icon" type="image/png" sizes="32x32" href="/build/resources/favicon/favicon-32x32.png">`,
		`<link rel="apple-touch-icon" sizes="180x180"`,
		`<meta name="msapplication-TileColor" content="#0a0&quot;x">`,
		`<meta name="msapplication-config" content="/browserconfig.xml">`,
	} {
		if !strings.Contains(head, want) {
			t.Errorf("head misses %s", want)
		}
	}
	if n := strings.Count(head, "<link"); n != 13 {
		t.Errorf("links = %d", n)
	}
	xml := f.BrowserconfigXML()
	if !strings.Contains(xml, `<square70x70logo src="/build/assets/ms-icon-70x70-def.png"/>`) ||
		!strings.Contains(xml, "<TileColor>#0a0&quot;x</TileColor>") {
		t.Errorf("xml = %s", xml)
	}
}

func newClient(t *testing.T, env map[string]string) *laraveltest.Client {
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{favicon.New()}}, laraveltest.Env(env))
}

func TestServesBrowserconfigAndAnswers404WithoutABuild(t *testing.T) {
	client := newClient(t, map[string]string{"FAVICON_TILE_COLOR": "#123456"})
	res := client.Get("/browserconfig.xml").AssertOK().AssertHeader("Content-Type", "application/xml")
	if !strings.Contains(res.Body, "<TileColor>#123456</TileColor>") {
		t.Errorf("body = %s", res.Body)
	}
	client.Get("/favicon.ico").AssertStatus(404)
}

func TestServesTheBuiltIcon(t *testing.T) {
	dir := build(t)
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{favicon.New(func(cfg *favicon.Config) { cfg.BuildPath = dir })}})
	if res := client.Get("/favicon.ico").AssertOK().AssertHeader("Content-Type", "image/x-icon"); res.Body != "ICO" {
		t.Errorf("body = %q", res.Body)
	}
}

func TestRoutesCanBeSwitchedOff(t *testing.T) {
	newClient(t, map[string]string{"FAVICON_ENABLED": "false"}).Get("/browserconfig.xml").AssertStatus(404)
	client := newClient(t, map[string]string{"FAVICON_FAVICON": ""})
	client.Get("/browserconfig.xml").AssertOK()
	client.Get("/favicon.ico").AssertStatus(404)
}
