package loader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSiblingSchema(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"public-api/index.yaml": `openapi: 3.0.0
info: {title: API, version: "1"}
paths:
  /items:
    $ref: 'items.yaml#/paths/~1items'
`,
		"public-api/items.yaml": `openapi: 3.0.0
info: {title: Items, version: "1"}
paths:
  /items:
    post:
      requestBody:
        $ref: '#/components/requestBodies/Item'
      responses:
        "200": {description: OK}
components:
  requestBodies:
    Item:
      content:
        application/json:
          schema:
            type: object
            properties:
              name:
                $ref: '../shared/common.yaml#/components/schemas/Name'
`,
		"shared/common.yaml": `openapi: 3.0.0
info: {title: Shared, version: "1"}
paths: {}
components:
  schemas:
    Name: {type: string}
`,
	}
	for name, data := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	spec, err := New().LoadFromURI(filepath.Join(root, "public-api", "index.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	body := spec.Paths["/items"].Post.RequestBody.Value
	name := body.Content["application/json"].Schema.Value.Properties["name"].Value
	if name == nil || name.Type != "string" {
		t.Errorf("expected a resolved string schema, got %v", name)
	}
}
