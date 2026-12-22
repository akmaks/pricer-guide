// Command build renders the static site from src/*.html templates and src/{ru,cs,en}.json catalogs.
// Usage: go run ./build            (writes index.html files into the repo root)
// Texts live in the catalogs, one key per phrase, all three languages must have the same keys.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// base is the path prefix of the site: empty, the site is served at the root of its custom domain (CNAME).
// mcpURL is a placeholder — the owner gives the real address.
const (
	base   = ""
	mcpURL = "https://YOUR-SERVER/mcp"
)

type language struct{ Code, Suffix, Label string }

var languages = []language{{"ru", "", "RU"}, {"cs", "/cs", "CS"}, {"en", "/en", "EN"}}

type kind struct{ Name, Title, Base string }

var kinds = []kind{{"home", "home.title", ""}, {"guide", "guide.title", "/guide"}, {"features", "features.title", "/features"}, {"privacy", "privacy.title", "/privacy"}}

func path(k kind, l language) string {
	if p := k.Base + l.Suffix; p != "" {
		return p
	}
	return "/"
}

func pathOf(name string, l language) string {
	for _, k := range kinds {
		if k.Name == name {
			return path(k, l)
		}
	}
	return ""
}

type langLink struct {
	Path, Label string
	Current     bool
}

func main() {
	layout := read("src/layout.html")
	for _, l := range languages {
		cat := read("src/" + l.Code + ".json")
		for _, k := range kinds {
			page, err := render(layout+read("src/"+k.Name+".html"), k, l, []byte(cat))
			if err != nil {
				fail(fmt.Errorf("%s/%s: %w", k.Name, l.Code, err))
			}
			dir := filepath.Join(".", path(k, l))
			fail(os.MkdirAll(dir, 0o755))
			fail(os.WriteFile(filepath.Join(dir, "index.html"), []byte(page), 0o644))
		}
	}
}

func read(p string) string {
	b, err := os.ReadFile(p)
	fail(err)
	return string(b)
}

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		os.Exit(1)
	}
}

var absLink = regexp.MustCompile(`(href|src)="/`)

// render builds one page; a missing catalog key is an error, not an empty spot.
func render(tpl string, k kind, lang language, rawCatalog []byte) (string, error) {
	var cat map[string]string
	if err := json.Unmarshal(rawCatalog, &cat); err != nil {
		return "", fmt.Errorf("catalog: %w", err)
	}
	var missing []string
	text := func(key string) string {
		v, ok := cat[key]
		if !ok {
			missing = append(missing, key)
		}
		return v
	}
	funcs := template.FuncMap{
		"t": func(key string) template.HTML { return template.HTML(text(key)) },
		"say": func(key string) template.HTML {
			v := html.EscapeString(text(key))
			return template.HTML(`<div class="say"><div class="copy" data-copy="` + v + `"><span>` + v +
				`</span><button data-done="` + html.EscapeString(text("copied")) + `">` + html.EscapeString(text("copy")) + `</button></div></div>`)
		},
		"shot": func(file, key string) template.HTML {
			c := html.EscapeString(text(key))
			return template.HTML(`<figure class="shot"><img src="/guide/img/` + file + `" alt="` + c +
				`"><figcaption>` + c + `</figcaption></figure>`)
		},
	}
	t, err := template.New("page").Funcs(funcs).Parse(tpl)
	if err != nil {
		return "", fmt.Errorf("template: %w", err)
	}
	links := make([]langLink, 0, len(languages))
	for _, l := range languages {
		links = append(links, langLink{Path: path(k, l), Label: l.Label, Current: l.Code == lang.Code})
	}
	var buf bytes.Buffer
	data := map[string]any{"Lang": lang.Code, "Langs": links, "MCPURL": mcpURL, "Kind": k.Name, "Title": k.Title,
		"HomePath": pathOf("home", lang), "GuidePath": pathOf("guide", lang), "FeaturesPath": pathOf("features", lang),
		"PrivacyPath": pathOf("privacy", lang)}
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute: %w", err)
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("missing keys: %s", strings.Join(missing, ", "))
	}
	return absLink.ReplaceAllString(buf.String(), `$1="`+base+`/`), nil
}
