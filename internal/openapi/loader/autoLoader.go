package loader

import (
	"net/url"
	"path/filepath"

	"github.com/getkin/kin-openapi/openapi3"
)

type autoLoader struct {
	loader externalLoader
}

func (loader *autoLoader) LoadFromURI(uri string) (*openapi3.T, error) {
	specificationURL, err := url.Parse(uri)
	if err != nil || specificationURL.Scheme == "" {
		// LoadFromFile assumes every referenced file is under the entry
		// directory. A path-only URL also permits references to siblings.
		specificationURL = &url.URL{Path: filepath.ToSlash(uri)}
	}

	return loader.loader.LoadFromURI(specificationURL)
}
