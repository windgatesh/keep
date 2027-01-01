package server

import (
	"crypto/sha256"
	"encoding/base64"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
)

const (
	pageHome     = "index.html"
	pageMissing  = "404.html"
	pageSuffix   = ".html"
	pathAssets   = "_next/static/"
	cacheForever = "public, max-age=31536000, immutable"
	cacheCheck   = "no-cache"
)

var inlineScript = regexp.MustCompile(`(?s)<script(?: [^>]*)?>(.*?)</script>`)

type pages struct {
	files    fs.FS
	policies map[string]string
}

func newPages(files fs.FS) *pages {
	loaded := &pages{files: files, policies: map[string]string{}}

	fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path.Ext(name) != pageSuffix {
			return nil
		}

		source, err := fs.ReadFile(files, name)

		if err != nil {
			return nil
		}

		loaded.policies[name] = policyFor(source)
		return nil
	})

	return loaded
}

func policyFor(source []byte) string {
	var hashes strings.Builder

	for _, script := range inlineScript.FindAllSubmatch(source, -1) {
		if len(script[1]) == 0 {
			continue
		}

		sum := sha256.Sum256(script[1])
		hashes.WriteString(" 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'")
	}

	return "default-src 'self'; script-src 'self'" + hashes.String() + "; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
}

func (pages *pages) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodHead {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimPrefix(path.Clean(request.URL.Path), "/")

	if name == "" {
		name = pageHome
	}

	if _, page := pages.policies[name+pageSuffix]; page {
		name += pageSuffix
	}

	header := writer.Header()
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Referrer-Policy", "no-referrer")
	header.Set(headerCache, cacheCheck)

	if info, err := fs.Stat(pages.files, name); err != nil || info.IsDir() {
		pages.missing(writer)
		return
	}

	if strings.HasPrefix(name, pathAssets) {
		header.Set(headerCache, cacheForever)
	}

	if policy, page := pages.policies[name]; page {
		header.Set("Content-Security-Policy", policy)
	}

	http.ServeFileFS(writer, request, pages.files, name)
}

func (pages *pages) missing(writer http.ResponseWriter) {
	source, err := fs.ReadFile(pages.files, pageMissing)

	if err != nil {
		http.Error(writer, "not found", http.StatusNotFound)
		return
	}

	writer.Header().Set("Content-Security-Policy", pages.policies[pageMissing])
	writer.Header().Set(headerContentType, typeHTML)
	writer.WriteHeader(http.StatusNotFound)
	writer.Write(source)
}
