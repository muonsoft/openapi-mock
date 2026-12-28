package loader

import (
	"net/url"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestAutoLoader_LoadFromURI_FileName_SpecificationLoadedFromFile(t *testing.T) {
	const filename = "/file/path/specification #1.json"
	swaggerLoader := &mockExternalLoader{}
	loader := &autoLoader{loader: swaggerLoader}
	expectedSwagger := &openapi3.T{}
	swaggerLoader.On("LoadFromURI", &url.URL{Path: filename}).Return(expectedSwagger, nil)

	swagger, err := loader.LoadFromURI(filename)

	assert.NoError(t, err)
	assert.NotNil(t, swagger)
	swaggerLoader.AssertExpectations(t)
}

func TestAutoLoader_LoadFromURI_URL_SpecificationLoadedFromURL(t *testing.T) {
	swaggerLoader := &mockExternalLoader{}
	loader := &autoLoader{loader: swaggerLoader}
	expectedSwagger := &openapi3.T{}
	swaggerLoader.On("LoadFromURI", mock.Anything).Return(expectedSwagger, nil)

	swagger, err := loader.LoadFromURI("http://localhost/specification.json")

	assert.NoError(t, err)
	assert.NotNil(t, swagger)
	swaggerLoader.AssertExpectations(t)
}
