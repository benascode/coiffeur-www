package build

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// site writes a small source site and returns its directory.
func site(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "apps")
	base := map[string]string{
		"site.json": `{"baseURL": "https://example.com/", "defaultLang": "de",
			"locales": {"de": "de_CH", "en": "en_GB"}}`,
		"i18n/de.json": `{"title": "Hallo", "intro": "Ein <em>Test</em>", "ph": "Name", "label": "Sprache"}`,
		"i18n/en.json": `{"title": "Hello", "intro": "A <em>test</em>", "ph": "Name", "label": "Language"}`,
		"index.html": `<!DOCTYPE html><html lang="de"><head>
<title data-i18n="title">Hallo</title>
<meta property="og:locale" content="de_CH">
<meta property="og:image" content="assets/og.jpg">
<link rel="stylesheet" href="css/a.css"><link rel="stylesheet" href="css/b.css">
</head><body>
<div data-i18n="label" data-i18n-attr="aria-label">
<a class="lang-btn" href="index.html" data-lang="de">DE</a>
<a class="lang-btn" href="index.html" data-lang="en">EN</a>
</div>
<p data-i18n="intro">Ein <em>Test</em></p>
<input data-i18n-placeholder="ph">
<img src="assets/logo.webp" alt="">
<a href="pages/legal.html#top">Legal</a> <a href="mailto:a@example.com">Mail</a> <a href="#x">x</a>
<form action="contact.php"></form>
<script src="js/a.js"></script><script src="js/b.js"></script>
</body></html>`,
		"pages/legal.html": "\ufeff" + `<!DOCTYPE html><html lang="fr"><head><title>Legal</title>
<link rel="stylesheet" href="../css/a.css"></head><body><a href="../index.html">Home</a></body></html>`,
		"css/a.css":        `body { background: url("../assets/logo.webp") }`,
		"css/b.css":        `p { color: red }`,
		"js/a.js":          `var a = 1;`,
		"js/b.js":          `var b = 2;`,
		"assets/logo.webp": "logo",
		"assets/og.jpg":    "jpeg",
		"contact.php":      "<?php",
		".htaccess":        "Options -Indexes",
		"robots.txt":       "User-agent: *\nAllow: /\n",
	}
	for k, v := range files {
		base[k] = v
	}
	for name, content := range base {
		if content == "" {
			continue // removed by the test
		}
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mustContain(t *testing.T, what, s string, subs ...string) {
	t.Helper()
	for _, sub := range subs {
		if !strings.Contains(s, sub) {
			t.Errorf("%s: missing %q in\n%s", what, sub, s)
		}
	}
}

func TestBuild(t *testing.T) {
	src := site(t, nil)
	out := filepath.Join(filepath.Dir(src), "dist")
	if err := Build(src, out); err != nil {
		t.Fatal(err)
	}

	de := read(t, out, "index.html")
	en := read(t, out, "en/index.html")
	mustContain(t, "de", de,
		`<html lang="de">`, `<title>Hallo</title>`, `Ein <em>Test</em>`, `aria-label="Sprache"`,
		`<link rel="canonical" href="https://example.com/">`,
		`<link rel="alternate" hreflang="en" href="https://example.com/en/">`,
		`<link rel="alternate" hreflang="x-default" href="https://example.com/">`,
		`href="/pages/legal.html#top"`, `href="mailto:a@example.com"`, `href="#x"`, `action="/contact.php"`,
	)
	mustContain(t, "en", en,
		`<html lang="en">`, `<title>Hello</title>`, `A <em>test</em>`, `aria-label="Language"`,
		`content="en_GB"`, `<link rel="canonical" href="https://example.com/en/">`,
		`<meta property="og:url" content="https://example.com/en/">`,
		`data-lang="de" href="/" hreflang="de"`, `class="lang-btn active" data-lang="en" href="/en/" hreflang="en" aria-current="true"`,
		`id="i18n-data">{"intro":"A \u003cem\u003etest\u003c/em\u003e"`,
	)
	if strings.Contains(en, "data-i18n") {
		t.Error("data-i18n attributes left in the output")
	}
	if strings.Count(en, "<link rel=\"stylesheet\"") != 1 || strings.Count(en, "<script src=") != 1 {
		t.Errorf("stylesheets and scripts not bundled:\n%s", en)
	}
	if !regexp.MustCompile(`content="https://example.com/assets/og\.[0-9a-f]{10}\.jpg"`).MatchString(en) {
		t.Errorf("og:image not absolute and hashed:\n%s", en)
	}

	// Pages without data-i18n exist once, in the default language.
	legal := read(t, out, "pages/legal.html")
	if !strings.HasPrefix(legal, "<!doctype html><html lang=\"fr\"><head><title>") {
		t.Errorf("byte order mark not removed:\n%s", legal)
	}
	mustContain(t, "legal", legal, `<html lang="fr">`, `href="/"`, `<link rel="canonical" href="https://example.com/pages/legal.html">`)
	if strings.Contains(legal, "hreflang") {
		t.Error("untranslated page has hreflang links")
	}
	if _, err := os.Stat(filepath.Join(out, "en", "pages")); err == nil {
		t.Error("untranslated page published per language")
	}

	// Assets: hashed, referenced from the bundled CSS; only bundles are published.
	css, _ := filepath.Glob(filepath.Join(out, "css", "*"))
	js, _ := filepath.Glob(filepath.Join(out, "js", "*"))
	if len(css) != 2 || len(js) != 1 { // index bundle (a+b), legal bundle (a)
		t.Errorf("css %v, js %v", css, js)
	}
	logo, _ := filepath.Glob(filepath.Join(out, "assets", "logo.*.webp"))
	if len(logo) != 1 {
		t.Fatalf("hashed logo: %v", logo)
	}
	mustContain(t, "bundle", read(t, out, strings.TrimPrefix(css[0], out+"/")), `url(/assets/logo.`)

	for _, f := range []string{"site.json", "i18n", "contact.php", ".htaccess"} {
		_, err := os.Stat(filepath.Join(out, f))
		if want := f == "contact.php" || f == ".htaccess"; (err == nil) != want {
			t.Errorf("%s published: %v, want %v", f, err == nil, want)
		}
	}
	mustContain(t, "sitemap", read(t, out, "sitemap.xml"),
		"<loc>https://example.com/en/</loc>", "<loc>https://example.com/pages/legal.html</loc>",
		`<xhtml:link rel="alternate" hreflang="de" href="https://example.com/"/>`)
	mustContain(t, "robots", read(t, out, "robots.txt"), "Sitemap: https://example.com/sitemap.xml")
}

func TestBuildIsDeterministic(t *testing.T) {
	src := site(t, nil)
	a, b := filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")
	if err := Build(src, a); err != nil {
		t.Fatal(err)
	}
	if err := Build(src, b); err != nil {
		t.Fatal(err)
	}
	if read(t, a, "en/index.html") != read(t, b, "en/index.html") {
		t.Error("two builds of the same source differ")
	}
}

func TestBuildErrors(t *testing.T) {
	cases := map[string]struct {
		files map[string]string
		want  string
	}{
		"missing translation": {map[string]string{"i18n/en.json": `{"title": "x", "ph": "x", "label": "x"}`}, `key "intro" missing`},
		"extra translation": {map[string]string{"i18n/en.json": `{"title": "x", "intro": "x", "ph": "x", "label": "x", "new": "x"}`},
			`key "new" not in de.json`},
		"unknown key":      {map[string]string{"pages/legal.html": `<p data-i18n="nope">x</p>`}, `unknown translation key "nope"`},
		"broken link":      {map[string]string{"pages/legal.html": `<a href="missing.html">x</a>`}, `missing.html`},
		"outside the site": {map[string]string{"pages/legal.html": `<img src="../../x.webp">`}, "outside the site"},
		"no locale":        {map[string]string{"site.json": `{"baseURL": "https://example.com", "defaultLang": "de", "locales": {"de": "de_CH"}}`}, `no entry for "en"`},
		"http base URL":    {map[string]string{"site.json": `{"baseURL": "http://example.com", "defaultLang": "de"}`}, "baseURL must be"},
		"unknown setting":  {map[string]string{"site.json": `{"baseURL": "https://example.com", "defaultLang": "de", "typo": 1}`}, "typo"},
		"locale without translations": {map[string]string{"site.json": `{"baseURL": "https://example.com", "defaultLang": "de",
			"locales": {"de": "de_CH", "en": "en_GB", "fr": "fr_CH"}}`}, `locale "fr" has no i18n/fr.json`},
		"language link without translations": {map[string]string{"pages/legal.html": `<a class="lang-btn" href="../index.html" data-lang="fr">FR</a><p data-i18n="title"></p>`},
			`language link "fr"`},
		"contact configuration":   {map[string]string{"coiffeur-contact.json": "{}"}, "must not be in the site directory"},
		"private directory":       {map[string]string{"private/x": "x"}, "must not be in the site directory"},
		"script outside the site": {map[string]string{"pages/legal.html": `<script src="../../x.js"></script>`}, "outside the site"},
		"stylesheet that is no CSS file": {map[string]string{"pages/legal.html": `<link rel="stylesheet" href="../contact.php">`},
			"no .css file"},
		"stylesheet with media": {map[string]string{"pages/legal.html": `<link rel="stylesheet" href="../css/a.css"><link rel="stylesheet" media="print" href="../css/b.css">`},
			"attribute media cannot be bundled"},
		"two sources for one page": {map[string]string{"en/index.html": `<p>x</p>`}, "would overwrite en/index.html"},
		"scripts not next to each other": {map[string]string{"pages/legal.html": `<script src="../js/a.js"></script><script src="https://cdn.example.com/x.js"></script><script src="../js/b.js"></script>`},
			"does not directly follow"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			src := site(t, tc.files)
			err := Build(src, filepath.Join(t.TempDir(), "dist"))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v, want %q", err, tc.want)
			}
		})
	}
}

func TestBuildRefusesOutputInsideSite(t *testing.T) {
	src := site(t, nil)
	for _, out := range []string{src, filepath.Join(src, "dist"), filepath.Dir(src)} {
		if err := Build(src, out); err == nil || !strings.Contains(err.Error(), "outside the site") {
			t.Errorf("out %s: error %v", out, err)
		}
	}
	if _, err := os.Stat(filepath.Join(src, "index.html")); err != nil {
		t.Fatal("source was touched:", err)
	}
}

func TestBuildKeepsOldOutputOnError(t *testing.T) {
	out := filepath.Join(t.TempDir(), "dist")
	if err := Build(site(t, nil), out); err != nil {
		t.Fatal(err)
	}
	before := read(t, out, "index.html")
	broken := site(t, map[string]string{"pages/legal.html": `<a href="missing.html">x</a>`})
	if err := Build(broken, out); err == nil {
		t.Fatal("broken site built")
	}
	if read(t, out, "index.html") != before {
		t.Error("failed build changed the old output")
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(out), ".dist-*")); len(left) > 0 {
		t.Errorf("temporary directories left: %v", left)
	}
}

func TestBuildRefusesOutputThroughSymlink(t *testing.T) {
	src := site(t, nil)
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(filepath.Dir(src), link); err != nil {
		t.Skip("symlinks not supported:", err)
	}
	// link/apps is the source directory itself.
	if err := Build(src, filepath.Join(link, "apps")); err == nil || !strings.Contains(err.Error(), "outside the site") {
		t.Fatalf("error %v", err)
	}
	if _, err := os.Stat(filepath.Join(src, "index.html")); err != nil {
		t.Fatal("source was deleted:", err)
	}
}

func TestPageURL(t *testing.T) {
	b := &Builder{Cfg: Config{DefaultLang: "de"}, transl: map[string]bool{"index.html": true, "price-index.html": true, "a/index.html": true}}
	for _, tc := range []struct{ page, lang, want string }{
		{"index.html", "de", "/"},
		{"index.html", "en", "/en/"},
		{"a/index.html", "en", "/en/a/"},
		{"price-index.html", "de", "/price-index.html"},
		{"price-index.html", "en", "/en/price-index.html"},
		{"legal.html", "en", "/legal.html"}, // untranslated: default language only
	} {
		if got := b.pageURL(tc.page, tc.lang); got != tc.want {
			t.Errorf("pageURL(%s, %s) = %s, want %s", tc.page, tc.lang, got, tc.want)
		}
	}
}

func TestBuildRefusesSymlinkedOutput(t *testing.T) {
	src := site(t, nil)
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "keep"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "dist")
	if err := os.Symlink(other, link); err != nil {
		t.Skip("symlinks not supported:", err)
	}
	if err := Build(src, link); err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("error %v", err)
	}
	if _, err := os.Stat(filepath.Join(other, "keep")); err != nil {
		t.Fatal("link target was touched:", err)
	}
}

func TestLocalRel(t *testing.T) {
	for _, tc := range []struct{ dir, ref, rel, suffix string }{
		{".", "index.html#a", "index.html", "#a"},
		{"pages", "../index.html", "index.html", ""},
		{"pages", "/", "index.html", ""},
		{".", "section/", "section/index.html", ""},
		{".", "img/a.webp?v=1", "img/a.webp", "?v=1"},
	} {
		rel, suffix, err := localRel(tc.dir, tc.ref)
		if err != nil || rel != tc.rel || suffix != tc.suffix {
			t.Errorf("localRel(%s, %s) = %s, %s, %v", tc.dir, tc.ref, rel, suffix, err)
		}
	}
}
