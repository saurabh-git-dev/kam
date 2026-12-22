package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
	"kam/internal/core"
)

// kam openapi writes what the server gives at /api/v1/openapi.json, so the web app's client is made from what it calls.
func TestOpenAPIIsWhatTheServerGives(t *testing.T) {
	var out bytes.Buffer
	if err := printOpenAPI(&out); err != nil {
		t.Fatal(err)
	}
	// The answer of the route without its middleware, which needs a database.
	answer := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(answer)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/openapi.json", nil)
	core.Describe().Serve(c)
	if answer.Code != http.StatusOK {
		t.Fatalf("the server answered %d: %s", answer.Code, answer.Body)
	}
	var written, served map[string]any
	if err := json.Unmarshal(out.Bytes(), &written); err != nil {
		t.Fatalf("kam openapi wrote no JSON: %v", err)
	}
	if err := json.Unmarshal(answer.Body.Bytes(), &served); err != nil {
		t.Fatal(err)
	}
	if written["openapi"] == nil || len(written["paths"].(map[string]any)) == 0 {
		t.Fatal("kam openapi wrote a description without paths")
	}
	if !reflect.DeepEqual(written, served) {
		t.Error("kam openapi writes another description than the server gives")
	}
	if !bytes.HasSuffix(out.Bytes(), []byte("}\n")) {
		t.Error("kam openapi should end the description with a newline")
	}
}
