package commands

import (
	"strings"

	"github.com/cedaniel200/atlasctl/internal/content"
)

// relocateDocs moves the bundle's docs/ tree under the project's declared docs
// route and rewrites project-relative docs/ references. Engine documentation
// under .atlas/docs/ is preserved. With no docs route, the docs tree is not
// published.
func relocateDocs(snapshot *content.Snapshot, docsRoot string) (*content.Snapshot, error) {
	docsRoot = strings.TrimSuffix(strings.TrimSpace(docsRoot), "/")
	if docsRoot == "" {
		return snapshot.Omit("docs/"), nil
	}
	if docsRoot == "docs" {
		return snapshot, nil
	}
	return snapshot.Map(func(file content.File) (content.File, error) {
		if strings.HasPrefix(file.Path, "docs/") {
			file.Path = docsRoot + strings.TrimPrefix(file.Path, "docs")
		}
		file.Data = rewriteDocsReferences(file.Data, docsRoot)
		return file, nil
	})
}

func rewriteDocsReferences(data []byte, docsRoot string) []byte {
	const sentinel = "\x00ATLAS_DOCS\x00"
	text := strings.ReplaceAll(string(data), ".atlas/docs/", sentinel)
	text = strings.ReplaceAll(text, "docs/", docsRoot+"/")
	text = strings.ReplaceAll(text, sentinel, ".atlas/docs/")
	return []byte(text)
}
