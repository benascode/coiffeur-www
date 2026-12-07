// Package build turns the source site (app/) into the published site
// (dist/): one static page per language with real URLs (/, /en/, ...),
// hreflang and canonical links, bundled and minified CSS and JavaScript,
// content-hashed asset names (cacheable for a year) and a sitemap.
package build

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/tdewolff/minify/v2"
	mincss "github.com/tdewolff/minify/v2/css"
	minhtml "github.com/tdewolff/minify/v2/html"
	minjs "github.com/tdewolff/minify/v2/js"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// I18nDir holds one <lang>.json dictionary per language. It is read by
// the build and never published.
const I18nDir = "i18n"

// ConfigFile in the site directory describes the site. It is read by the
// build and never published.
const ConfigFile = "site.json"

// Config describes the site; it is read from site.json.
type Config struct {
	BaseURL     string            `json:"baseURL"`     // https://example.com, no trailing slash
	DefaultLang string            `json:"defaultLang"` // served at /
	Locales     map[string]string `json:"locales"`     // lang -> og:locale, e.g. de -> de_CH
}

// ParseConfig validates site.json.
func ParseConfig(file string, b []byte) (Config, error) {
	var c Config
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("%s: %w", file, err)
	}
	c.BaseURL = strings.TrimSuffix(c.BaseURL, "/")
	if !strings.HasPrefix(c.BaseURL, "https://") || strings.ContainsAny(c.BaseURL[len("https://"):], "/?# ") {
		return c, fmt.Errorf("%s: baseURL must be https://<host>", file)
	}
	if c.DefaultLang == "" {
		return c, fmt.Errorf("%s: defaultLang missing", file)
	}
	return c, nil
}

// fingerprinted are the file types published under a content-hashed name.
// Stylesheets and scripts that pages load are bundled per page; a single
// CSS or JS file is only published when something else refers to it.
var fingerprinted = map[string]bool{
	".css": true, ".js": true, ".woff2": true, ".webp": true, ".jpg": true, ".jpeg": true,
	".png": true, ".svg": true, ".gif": true, ".avif": true, ".mp4": true, ".webm": true,
}

// Builder holds the state of one build.
type Builder struct {
	Cfg Config

	langs   []string                     // default language first
	dicts   map[string]map[string]string // lang -> key -> text
	pages   []string                     // source pages (slash paths)
	transl  map[string]bool              // page -> has translatable text
	files   map[string]string            // source path -> published URL path
	lazy    map[string][]byte            // CSS/JS, published only when referenced
	known   map[string]bool              // all source files that may be published
	written map[string]string            // generated page -> source page
	min     *minify.M
	src     *os.Root  // source directory: reads cannot leave it
	root    *os.Root  // output directory (a temporary one until the build succeeded)
	urls    []pageURL // for the sitemap
}

type pageURL struct {
	loc  string
	alts map[string]string // lang -> URL, empty for a single-language page
}

// Build publishes site into out (out is replaced). The site describes
// itself in site.json.
func Build(site, out string) error {
	b := &Builder{files: map[string]string{}, lazy: map[string][]byte{}, known: map[string]bool{}, written: map[string]string{}, transl: map[string]bool{}}
	b.min = minify.New()
	b.min.AddFunc("text/css", mincss.Minify)
	b.min.AddFunc("application/javascript", minjs.Minify)
	b.min.Add("text/html", &minhtml.Minifier{KeepDocumentTags: true, KeepEndTags: true, KeepQuotes: true, KeepDefaultAttrVals: true})

	// The site is built into a temporary directory next to out, which
	// replaces out only when everything succeeded: a failed build keeps the
	// last good output and never leaves a partial site to deploy.
	outAbs, err := checkDirs(site, out)
	if err != nil {
		return err
	}
	if b.src, err = os.OpenRoot(site); err != nil {
		return err
	}
	defer b.src.Close()
	raw, err := b.readSrc(ConfigFile)
	if err != nil {
		return err
	}
	if b.Cfg, err = ParseConfig(ConfigFile, raw); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outAbs), 0o750); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(outAbs), "."+filepath.Base(outAbs)+"-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }() // gone after the rename; best effort after a failure
	if b.root, err = os.OpenRoot(tmp); err != nil {
		return err
	}
	err = b.run()
	if cerr := b.root.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return replaceDir(tmp, outAbs)
}

// replaceDir moves dir to target. An existing target is moved aside first
// and restored if the move fails, so the last good output is never lost.
func replaceDir(dir, target string) error {
	old := dir + ".old"
	hadOld := true
	if err := os.Rename(target, old); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		hadOld = false
	}
	if err := os.Rename(dir, target); err != nil {
		if hadOld {
			_ = os.Rename(old, target)
		}
		return err
	}
	if hadOld {
		return os.RemoveAll(old)
	}
	return nil
}

// checkDirs makes sure out is neither the site, inside it nor above it,
// also through symbolic links and on case-insensitive file systems, and
// that out itself is no symbolic link (replacing it would remove the
// directory it points to). It returns out as an absolute path.
func checkDirs(site, out string) (string, error) {
	siteAbs, err := filepath.Abs(site)
	if err != nil {
		return "", err
	}
	if siteAbs, err = filepath.EvalSymlinks(siteAbs); err != nil {
		return "", err
	}
	outAbs, err := filepath.Abs(out)
	if err != nil {
		return "", err
	}
	// Resolve the longest existing part of out (it may not exist yet).
	resolved, rest := outAbs, ""
	for {
		r, err := filepath.EvalSymlinks(resolved)
		if err == nil {
			resolved = filepath.Join(r, rest)
			break
		}
		if !errors.Is(err, fs.ErrNotExist) || resolved == filepath.Dir(resolved) {
			return "", err
		}
		resolved, rest = filepath.Dir(resolved), filepath.Join(filepath.Base(resolved), rest)
	}
	if fi, err := os.Lstat(outAbs); err == nil && fi.Mode()&fs.ModeSymlink != 0 {
		return "", fmt.Errorf("output directory %s must not be a symbolic link", out)
	}
	bad := fmt.Errorf("output directory %s must be outside the site directory %s", out, site)
	if resolved == filepath.Dir(resolved) {
		return "", bad
	}
	// Compare directory identities, not names: out must not be the site or
	// one of its parents, and neither the site nor its parents may be an
	// existing part of out.
	siteInfo, err := os.Stat(siteAbs)
	if err != nil {
		return "", err
	}
	for d := resolved; ; d = filepath.Dir(d) {
		if fi, err := os.Stat(d); err == nil && os.SameFile(fi, siteInfo) {
			return "", bad
		}
		if d == filepath.Dir(d) {
			break
		}
	}
	if fi, err := os.Stat(resolved); err == nil {
		for d := siteAbs; ; d = filepath.Dir(d) {
			if di, err := os.Stat(d); err == nil && os.SameFile(di, fi) {
				return "", bad
			}
			if d == filepath.Dir(d) {
				break
			}
		}
	}
	return resolved, nil
}

// readSrc reads a file of the site (slash path). A UTF-8 byte order mark
// is dropped: before <!DOCTYPE> it would push the page into quirks mode
// and the <head> content into the <body>.
func (b *Builder) readSrc(rel string) ([]byte, error) {
	data, err := b.src.ReadFile(filepath.FromSlash(rel))
	return bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), err
}

func (b *Builder) run() error {
	if err := b.loadDicts(); err != nil {
		return err
	}
	var css, other []string
	err := fs.WalkDir(b.src.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil || rel == "." {
			return err
		}
		// The contact form configuration holds the SMTP password and lives
		// outside the web root; it must never reach the output.
		if path.Base(rel) == "private" || strings.HasSuffix(rel, "-contact.json") {
			return fmt.Errorf("%s must not be in the site directory (secrets)", rel)
		}
		if d.IsDir() {
			if rel == I18nDir {
				return filepath.SkipDir
			}
			return nil
		}
		if rel == ConfigFile {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s: only regular files are published", rel)
		}
		b.known[rel] = true
		ext := strings.ToLower(path.Ext(rel))
		switch {
		case ext == ".html":
			b.pages = append(b.pages, rel)
		case ext == ".css" && strings.Contains(rel, "/"):
			css = append(css, rel)
		default:
			other = append(other, rel)
		}
		return nil
	})
	if err != nil {
		return err
	}
	// Plain assets first: CSS refers to them (fonts, images).
	for _, rel := range other {
		if err := b.publishFile(rel); err != nil {
			return err
		}
	}
	for _, rel := range css {
		src, err := b.cssFor(rel)
		if err != nil {
			return err
		}
		out, err := b.minified("text/css", src)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		b.lazy[rel] = out
	}
	// Which pages are translated must be known before any link is rewritten.
	for _, p := range b.pages {
		src, err := b.readSrc(p)
		if err != nil {
			return err
		}
		b.transl[p] = bytes.Contains(src, []byte("data-i18n"))
	}
	for _, p := range b.pages {
		if err := b.publishPage(p); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
	}
	return b.writeSitemap()
}

func (b *Builder) loadDicts() error {
	entries, err := fs.ReadDir(b.src.FS(), I18nDir)
	if err != nil {
		return fmt.Errorf("translations: %w", err)
	}
	b.dicts = map[string]map[string]string{}
	for _, e := range entries {
		lang, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || e.IsDir() {
			continue
		}
		raw, err := b.readSrc(I18nDir + "/" + e.Name())
		if err != nil {
			return err
		}
		var d map[string]string
		if err := json.Unmarshal(raw, &d); err != nil {
			return fmt.Errorf("%s/%s: %w", I18nDir, e.Name(), err)
		}
		b.dicts[lang] = d
		if lang != b.Cfg.DefaultLang {
			b.langs = append(b.langs, lang)
		}
	}
	def, ok := b.dicts[b.Cfg.DefaultLang]
	if !ok {
		return fmt.Errorf("%s/%s.json missing (default language)", I18nDir, b.Cfg.DefaultLang)
	}
	sort.Strings(b.langs)
	b.langs = append([]string{b.Cfg.DefaultLang}, b.langs...)
	// Every language must translate every key: a gap would silently show
	// the key or another language on a live page.
	for _, lang := range b.langs {
		for k := range def {
			if _, ok := b.dicts[lang][k]; !ok {
				return fmt.Errorf("%s/%s.json: key %q missing", I18nDir, lang, k)
			}
		}
		for k := range b.dicts[lang] {
			if _, ok := def[k]; !ok {
				return fmt.Errorf("%s/%s.json: key %q not in %s.json", I18nDir, lang, k, b.Cfg.DefaultLang)
			}
		}
		if _, ok := b.Cfg.Locales[lang]; !ok {
			return fmt.Errorf("site.json: locales has no entry for %q", lang)
		}
	}
	for lang := range b.Cfg.Locales {
		if _, ok := b.dicts[lang]; !ok {
			return fmt.Errorf("site.json: locale %q has no %s/%s.json", lang, I18nDir, lang)
		}
	}
	return nil
}

// publishFile copies a file; files in subdirectories with a cacheable
// type get a content-hashed name.
func (b *Builder) publishFile(rel string) error {
	data, err := b.readSrc(rel)
	if err != nil {
		return err
	}
	if !strings.Contains(rel, "/") || !fingerprinted[strings.ToLower(path.Ext(rel))] {
		b.files[rel] = "/" + rel
		return b.write(rel, data)
	}
	if strings.HasSuffix(rel, ".js") {
		if b.lazy[rel], err = b.minified("application/javascript", data); err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		return nil
	}
	b.files[rel], err = b.writeHashed(rel, data)
	return err
}

// write stores a file below the output directory. os.Root refuses paths
// that would leave it. rsync sets the permissions on the server.
func (b *Builder) write(rel string, data []byte) error {
	name := filepath.FromSlash(rel)
	if err := b.root.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		return err
	}
	return b.root.WriteFile(name, data, 0o600)
}

// writeHashed writes data as dir/name.<hash>.ext and returns its URL path.
func (b *Builder) writeHashed(rel string, data []byte) (string, error) {
	sum := sha256.Sum256(data)
	ext := path.Ext(rel)
	name := strings.TrimSuffix(rel, ext) + "." + hex.EncodeToString(sum[:])[:10] + ext
	return "/" + name, b.write(name, data)
}

func (b *Builder) minified(mime string, data []byte) ([]byte, error) {
	var out bytes.Buffer
	if err := b.min.Minify(mime, &out, bytes.NewReader(data)); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

var cssURL = regexp.MustCompile(`url\(\s*(["']?)([^"')]+)(["']?)\s*\)`)

// cssFor returns a stylesheet with every local url() pointing to the
// published (hashed, root-absolute) file, so it works from any page and
// inside a bundle.
func (b *Builder) cssFor(rel string) ([]byte, error) {
	data, err := b.readSrc(rel)
	if err != nil {
		return nil, err
	}
	var bad error
	out := cssURL.ReplaceAllFunc(data, func(m []byte) []byte {
		sub := cssURL.FindSubmatch(m)
		ref := string(sub[2])
		if !isLocal(ref) {
			return m
		}
		u, err := b.resolve(path.Dir(rel), ref, "")
		if err != nil {
			bad = errors.Join(bad, fmt.Errorf("%s: %w", rel, err))
			return m
		}
		return []byte(`url("` + u + `")`)
	})
	return out, bad
}

func isLocal(ref string) bool {
	if ref == "" || strings.HasPrefix(ref, "#") || strings.HasPrefix(ref, "//") {
		return false
	}
	if i := strings.IndexAny(ref, ":/?#"); i >= 0 && ref[i] == ':' {
		return false // scheme: https:, mailto:, tel:, data:, javascript:
	}
	return true
}

// resolve maps a local reference (relative to dir) to its published URL
// path; pages map to their URL in lang ("" = default language).
func (b *Builder) resolve(dir, ref, lang string) (string, error) {
	rel, suffix, err := localRel(dir, ref)
	if err != nil {
		return "", err
	}
	if slices.Contains(b.pages, rel) {
		return b.pageURL(rel, lang) + suffix, nil
	}
	if u, ok := b.files[rel]; ok {
		return u + suffix, nil
	}
	if data, ok := b.lazy[rel]; ok {
		u, err := b.writeHashed(rel, data)
		if err != nil {
			return "", err
		}
		b.files[rel] = u
		return u + suffix, nil
	}
	return "", fmt.Errorf("%q: %s does not exist", ref, rel)
}

// localRel turns a local reference into a slash path inside the site and
// its ?query#fragment suffix.
func localRel(dir, ref string) (rel, suffix string, err error) {
	target := ref
	if i := strings.IndexAny(ref, "?#"); i >= 0 {
		target, suffix = ref[:i], ref[i:]
	}
	if strings.HasPrefix(target, "/") {
		rel = path.Clean(strings.TrimPrefix(target, "/"))
	} else {
		rel = path.Clean(path.Join(dir, target))
	}
	if strings.HasPrefix(rel, "../") || rel == ".." {
		return "", "", fmt.Errorf("%q points outside the site", ref)
	}
	if rel == "." {
		rel = "index.html"
	} else if strings.HasSuffix(target, "/") {
		rel += "/index.html"
	}
	return rel, suffix, nil
}

// pageURL is the URL path of a page in lang. index.html is served as its
// directory; pages without translatable text exist in the default
// language only.
func (b *Builder) pageURL(page, lang string) string {
	if lang == "" || lang == b.Cfg.DefaultLang || !b.transl[page] {
		lang = ""
	}
	u := "/" + page
	if lang != "" {
		u = "/" + lang + u
	}
	if path.Base(u) == "index.html" {
		u = strings.TrimSuffix(u, "index.html")
	}
	return u
}

func (b *Builder) outPath(page, lang string) string {
	if lang == b.Cfg.DefaultLang {
		return page
	}
	return lang + "/" + page
}

// publishPage writes one page per language (only the default language for
// pages without data-i18n).
func (b *Builder) publishPage(page string) error {
	src, err := b.readSrc(page)
	if err != nil {
		return err
	}
	langs := b.langs
	if !b.transl[page] {
		langs = langs[:1]
	}
	alts := map[string]string{}
	if b.transl[page] {
		for _, l := range langs {
			alts[l] = b.Cfg.BaseURL + b.pageURL(page, l)
		}
	}
	for _, lang := range langs {
		doc, err := html.Parse(bytes.NewReader(src))
		if err != nil {
			return err
		}
		if err := b.render(doc, page, lang, alts); err != nil {
			return err
		}
		var buf bytes.Buffer
		if err := html.Render(&buf, doc); err != nil {
			return err
		}
		out, err := b.minified("text/html", buf.Bytes())
		if err != nil {
			return err
		}
		target := b.outPath(page, lang)
		if prev, ok := b.written[target]; ok {
			return fmt.Errorf("%s would overwrite %s, generated from %s", page, target, prev)
		}
		b.written[target] = page
		if err := b.write(target, out); err != nil {
			return err
		}
		b.urls = append(b.urls, pageURL{loc: b.Cfg.BaseURL + b.pageURL(page, lang), alts: alts})
	}
	return nil
}

// render translates and rewrites one parsed page for lang.
func (b *Builder) render(doc *html.Node, page, lang string, alts map[string]string) error {
	dict := b.dicts[lang]
	dir := path.Dir(page)
	var head, body *html.Node
	var styles, scripts []*html.Node
	var errs error
	walk(doc, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		switch n.DataAtom {
		case atom.Html:
			// Untranslated pages keep the language of their source.
			if b.transl[page] {
				setAttr(n, "lang", lang)
			}
		case atom.Head:
			head = n
		case atom.Body:
			body = n
		}
		errs = errors.Join(errs, translate(n, dict))
		if hasClass(n, "lang-btn") {
			l := attr(n, "data-lang")
			if _, ok := b.dicts[l]; !ok {
				errs = errors.Join(errs, fmt.Errorf("language link %q: no %s/%s.json", l, I18nDir, l))
			}
			setAttr(n, "href", b.pageURL(page, l))
			setAttr(n, "hreflang", l)
			if l == lang {
				setAttr(n, "aria-current", "true")
				addClass(n, "active")
			} else {
				delAttr(n, "aria-current")
				removeClass(n, "active")
			}
		}
		switch {
		case n.DataAtom == atom.Link && attr(n, "rel") == "stylesheet" && isLocal(attr(n, "href")):
			styles = append(styles, n)
			return
		case n.DataAtom == atom.Script && attr(n, "src") != "" && isLocal(attr(n, "src")):
			scripts = append(scripts, n)
			return
		case n.DataAtom == atom.Meta && (attr(n, "property") == "og:locale"):
			setAttr(n, "content", b.Cfg.Locales[lang])
		case n.DataAtom == atom.Meta && (attr(n, "property") == "og:image" || attr(n, "name") == "twitter:image"):
			if ref := attr(n, "content"); isLocal(ref) {
				u, err := b.resolve(dir, ref, lang)
				errs = errors.Join(errs, err)
				setAttr(n, "content", b.Cfg.BaseURL+u)
			}
		}
		for _, key := range []string{"href", "src", "poster", "action"} {
			ref := attr(n, key)
			if !hasAttr(n, key) || !isLocal(ref) || (key == "href" && hasClass(n, "lang-btn")) {
				continue
			}
			u, err := b.resolve(dir, ref, lang)
			if err != nil {
				errs = errors.Join(errs, err)
				continue
			}
			setAttr(n, key, u)
		}
	})
	if errs != nil {
		return errs
	}
	if head == nil || body == nil {
		return errors.New("page without <head> or <body>")
	}
	if err := b.bundle(styles, "text/css", dir, "href"); err != nil {
		return err
	}
	if len(scripts) > 0 {
		// The runtime (form messages) reads its texts from this block.
		// json.Marshal escapes <, > and &, so no text can end the element.
		data, err := json.Marshal(dict)
		if err != nil {
			return err
		}
		js := &html.Node{Type: html.ElementNode, Data: "script", DataAtom: atom.Script,
			Attr: []html.Attribute{{Key: "type", Val: "application/json"}, {Key: "id", Val: "i18n-data"}}}
		js.AppendChild(&html.Node{Type: html.RawNode, Data: string(data)})
		scripts[0].Parent.InsertBefore(js, scripts[0])
	}
	if err := b.bundle(scripts, "application/javascript", dir, "src"); err != nil {
		return err
	}
	b.addHeadLinks(head, page, lang, alts)
	return nil
}

// bundle replaces the given <link>/<script> elements by one element that
// loads their concatenated, minified files under a hashed name.
func (b *Builder) bundle(nodes []*html.Node, mime, dir, key string) error {
	if len(nodes) == 0 {
		return nil
	}
	if err := bundleable(nodes, key); err != nil {
		return err
	}
	var all bytes.Buffer
	var names []string
	for _, n := range nodes {
		ref := attr(n, key)
		rel, _, err := localRel(dir, ref)
		if err != nil {
			return err
		}
		want := map[string]string{"text/css": ".css", "application/javascript": ".js"}[mime]
		if !b.known[rel] || path.Ext(rel) != want {
			return fmt.Errorf("%q: no %s file %s in the site", ref, want, rel)
		}
		var data []byte
		if mime == "text/css" {
			data, err = b.cssFor(rel)
		} else {
			data, err = b.readSrc(rel)
		}
		if err != nil {
			return err
		}
		all.Write(data)
		all.WriteString("\n")
		if mime == "application/javascript" {
			all.WriteString(";\n")
		}
		names = append(names, rel)
	}
	out, err := b.minified(mime, all.Bytes())
	if err != nil {
		return fmt.Errorf("bundle %s: %w", strings.Join(names, ", "), err)
	}
	ext := ".css"
	if mime != "text/css" {
		ext = ".js"
	}
	u, err := b.writeHashed(path.Join(path.Dir(names[0]), "bundle"+ext), out)
	if err != nil {
		return err
	}
	setAttr(nodes[0], key, u)
	for _, n := range nodes[1:] {
		n.Parent.RemoveChild(n)
	}
	return nil
}

// bundleable allows only what a bundle keeps working the same way:
// elements that follow each other directly (only white space and comments
// between them) and carry no attributes besides the file reference (no
// media, defer, async, type, integrity, ...).
func bundleable(nodes []*html.Node, key string) error {
	for i, n := range nodes {
		for _, a := range n.Attr {
			plainType := a.Key == "type" && (a.Val == "text/css" || a.Val == "text/javascript")
			if a.Key != key && (a.Key != "rel" || key != "href") && !plainType {
				return fmt.Errorf("<%s %s=%q>: attribute %s cannot be bundled", n.Data, key, attr(n, key), a.Key)
			}
		}
		if i == 0 {
			continue
		}
		for s := nodes[i-1].NextSibling; s != n; s = s.NextSibling {
			if s == nil || (s.Type == html.ElementNode) || (s.Type == html.TextNode && strings.TrimSpace(s.Data) != "") {
				return fmt.Errorf("<%s %s=%q> does not directly follow the previous one; bundling would change the order", n.Data, key, attr(n, key))
			}
		}
	}
	return nil
}

func (b *Builder) addHeadLinks(head *html.Node, page, lang string, alts map[string]string) {
	add := func(attrs ...string) {
		n := &html.Node{Type: html.ElementNode, Data: "link", DataAtom: atom.Link}
		for i := 0; i+1 < len(attrs); i += 2 {
			n.Attr = append(n.Attr, html.Attribute{Key: attrs[i], Val: attrs[i+1]})
		}
		head.AppendChild(n)
	}
	self := b.Cfg.BaseURL + b.pageURL(page, lang)
	walk(head, func(n *html.Node) {
		if (n.DataAtom == atom.Link && attr(n, "rel") == "canonical") || (n.DataAtom == atom.Meta && attr(n, "property") == "og:url") {
			n.Parent.RemoveChild(n)
		}
	})
	add("rel", "canonical", "href", self)
	if len(alts) > 0 {
		for _, l := range b.langs {
			add("rel", "alternate", "hreflang", l, "href", alts[l])
		}
		add("rel", "alternate", "hreflang", "x-default", "href", alts[b.Cfg.DefaultLang])
	}
	og := &html.Node{Type: html.ElementNode, Data: "meta", DataAtom: atom.Meta,
		Attr: []html.Attribute{{Key: "property", Val: "og:url"}, {Key: "content", Val: self}}}
	head.AppendChild(og)
}

func (b *Builder) writeSitemap() error {
	var s strings.Builder
	s.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	s.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">` + "\n")
	for _, u := range b.urls {
		s.WriteString("  <url>\n    <loc>" + xmlEscape(u.loc) + "</loc>\n")
		for _, l := range b.langs {
			if href, ok := u.alts[l]; ok {
				s.WriteString(`    <xhtml:link rel="alternate" hreflang="` + l + `" href="` + xmlEscape(href) + `"/>` + "\n")
			}
		}
		s.WriteString("  </url>\n")
	}
	s.WriteString("</urlset>\n")
	if err := b.write("sitemap.xml", []byte(s.String())); err != nil {
		return err
	}
	// robots.txt points crawlers to the sitemap.
	robots, err := b.readSrc("robots.txt")
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	robots = append(bytes.TrimRight(robots, "\n"), []byte("\n\nSitemap: "+b.Cfg.BaseURL+"/sitemap.xml\n")...)
	return b.write("robots.txt", robots)
}

var xmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")

func xmlEscape(s string) string { return xmlEscaper.Replace(s) }

// translate fills an element from the dictionary:
//
//	data-i18n="key"                     text (or HTML) content
//	data-i18n="key" data-i18n-attr="a"  attribute a instead of the content
//	data-i18n-placeholder="key"         placeholder attribute
func translate(n *html.Node, dict map[string]string) error {
	if key := attr(n, "data-i18n-placeholder"); key != "" {
		v, ok := dict[key]
		if !ok {
			return fmt.Errorf("unknown translation key %q", key)
		}
		setAttr(n, "placeholder", v)
		delAttr(n, "data-i18n-placeholder")
	}
	key := attr(n, "data-i18n")
	if key == "" {
		return nil
	}
	v, ok := dict[key]
	if !ok {
		return fmt.Errorf("unknown translation key %q", key)
	}
	delAttr(n, "data-i18n")
	if a := attr(n, "data-i18n-attr"); a != "" {
		setAttr(n, a, v)
		delAttr(n, "data-i18n-attr")
		return nil
	}
	for c := n.FirstChild; c != nil; c = n.FirstChild {
		n.RemoveChild(c)
	}
	if !strings.ContainsAny(v, "<&") {
		n.AppendChild(&html.Node{Type: html.TextNode, Data: v})
		return nil
	}
	nodes, err := html.ParseFragment(strings.NewReader(v), n)
	if err != nil {
		return fmt.Errorf("translation %q: %w", key, err)
	}
	for _, c := range nodes {
		n.AppendChild(c)
	}
	return nil
}

func walk(n *html.Node, fn func(*html.Node)) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling // fn may remove c
		fn(c)
		if c.Parent != nil {
			walk(c, fn)
		}
		c = next
	}
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	return slices.ContainsFunc(n.Attr, func(a html.Attribute) bool { return a.Namespace == "" && a.Key == key })
}

func setAttr(n *html.Node, key, val string) {
	for i, a := range n.Attr {
		if a.Namespace == "" && a.Key == key {
			n.Attr[i].Val = val
			return
		}
	}
	n.Attr = append(n.Attr, html.Attribute{Key: key, Val: val})
}

func delAttr(n *html.Node, key string) {
	n.Attr = slices.DeleteFunc(n.Attr, func(a html.Attribute) bool { return a.Namespace == "" && a.Key == key })
}

func hasClass(n *html.Node, c string) bool {
	return slices.Contains(strings.Fields(attr(n, "class")), c)
}

func addClass(n *html.Node, c string) {
	if !hasClass(n, c) {
		setAttr(n, "class", strings.TrimSpace(attr(n, "class")+" "+c))
	}
}

func removeClass(n *html.Node, c string) {
	if hasAttr(n, "class") {
		setAttr(n, "class", strings.Join(slices.DeleteFunc(strings.Fields(attr(n, "class")), func(s string) bool { return s == c }), " "))
	}
}
