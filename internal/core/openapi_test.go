package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"kam/internal/core/base"
	"kam/internal/core/spec"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// The API description is made from the route declarations (ATL-225), and the web app's client (@kam/api) from it.
// TestOpenAPI fails when the description no longer matches the code; KAM_UPDATE_OPENAPI=1 writes it again.
const (
	openAPIFile = "../../docs/openapi.json"
	clientStamp = "../../ui/packages/api/src/generated/openapi.sha256"
)

// undescribed are the areas whose routes are not declared yet. Each area leaves this list when it is done.
var undescribed = map[string]bool{}

func TestOpenAPI(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	document := Describe().Built()
	text, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	var plain spec.Schema
	if err := json.Unmarshal(text, &plain); err != nil {
		t.Fatal(err)
	}
	if problems := spec.Lint(plain); len(problems) > 0 {
		t.Fatalf("the document breaks OpenAPI 3.1:\n%s", strings.Join(problems, "\n"))
	}
	text = append(text, '\n')
	if os.Getenv("KAM_UPDATE_OPENAPI") != "" {
		if err := os.WriteFile(openAPIFile, text, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	saved, err := os.ReadFile(openAPIFile)
	if err != nil || !bytes.Equal(bytes.ReplaceAll(saved, []byte("\r\n"), []byte("\n")), text) {
		t.Errorf("%s does not match the routes. Write it again with KAM_UPDATE_OPENAPI=1 go test ./internal/core -run TestOpenAPI,"+
			" then the web app's client with pnpm --filter @kam/api generate", openAPIFile)
	}
	// The web app's client records the description it was made from; this needs no Java.
	made, _ := os.ReadFile(clientStamp)
	if sum := sha256.Sum256(text); strings.TrimSpace(string(made)) != hex.EncodeToString(sum[:]) {
		t.Errorf("the web app's client was made from another description: run pnpm --filter @kam/api generate in ui/")
	}
}

// TestEveryRouteDeclared fails on a route that does not say what it answers.
func TestEveryRouteDeclared(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	var missing []string
	for _, route := range Describe().Routes {
		if !route.Declared && !undescribed[route.Tag] {
			missing = append(missing, route.Method+" "+route.Path+" ("+route.Handler+")")
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Fatalf("declare what these answer with .Returns, .Raw or .Redirects:\n%s", strings.Join(missing, "\n"))
	}
}

// unchecked are the areas whose bodies do not give the limits of their fields yet. Each leaves this list when done.
var unchecked = map[string]bool{}

// TestBodiesSayTheirLimits fails on a field of a body that base.Bind does not hold to a limit: text and lists need a
// check tag with a max, an enum or a format, so a client learns from the document what it may send, and a wrong
// value is answered with a field error (ATL-225).
func TestBodiesSayTheirLimits(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	var missing []string
	seen := map[reflect.Type]bool{}
	for _, route := range Describe().Routes {
		if route.BodyType != nil && !unchecked[route.Tag] {
			missing = append(missing, unlimited(route.BodyType, route.BodyType.Name(), seen)...)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Fatalf("give these fields a limit, such as check:\"max=200\", enum or format:\n%s", strings.Join(missing, "\n"))
	}
}

func unlimited(t reflect.Type, at string, seen map[reflect.Type]bool) []string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct || seen[t] {
		return nil
	}
	seen[t] = true
	var missing []string
	for field := range t.Fields() {
		field := field
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if !field.IsExported() || name == "-" {
			continue
		}
		if field.Anonymous && name == "" {
			missing = append(missing, unlimited(field.Type, at, seen)...)
			continue
		}
		inner := field.Type
		for inner.Kind() == reflect.Pointer {
			inner = inner.Elem()
		}
		limits := base.ReadLimits(field.Tag.Get("check"))
		bounded := limits.Max != nil || field.Tag.Get("enum") != "" || field.Tag.Get("format") != ""
		switch inner.Kind() {
		case reflect.String, reflect.Map:
			if !bounded {
				missing = append(missing, at+"."+field.Name)
			}
		case reflect.Slice, reflect.Array:
			if !bounded && inner.Elem().Kind() != reflect.Uint8 && inner != reflect.TypeFor[uuid.UUID]() {
				missing = append(missing, at+"."+field.Name)
			}
			missing = append(missing, unlimited(inner.Elem(), at+"."+field.Name, seen)...)
		case reflect.Struct:
			missing = append(missing, unlimited(inner, at+"."+field.Name, seen)...)
		}
	}
	return missing
}

// TestOperationNames fails on an operation named with a number, which a handler serving two routes gets: name the
// route with .Named, so the web app's client says what each call does.
func TestOperationNames(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	var numbered []string
	for path, operations := range Describe().Built()["paths"].(spec.Schema) {
		for method, operation := range operations.(spec.Schema) {
			if id, _ := operation.(spec.Schema)["operationId"].(string); id != "" && id[len(id)-1] >= '0' && id[len(id)-1] <= '9' {
				numbered = append(numbered, id+" ("+method+" "+path+")")
			}
		}
	}
	sort.Strings(numbered)
	if len(numbered) > 0 {
		t.Fatalf("name these routes with .Named:\n%s", strings.Join(numbered, "\n"))
	}
}

// TestFieldsHaveJSONNames fails on a field that goes over the wire under its Go name, such as Kind: a Go field without
// a json tag. Clients send the names the description gives, and field errors point at them.
func TestFieldsHaveJSONNames(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	var bad []string
	var walk func(at string, value any)
	walk = func(at string, value any) {
		switch v := value.(type) {
		case spec.Schema:
			if properties, ok := v["properties"].(spec.Schema); ok {
				for name := range properties {
					if name != "" && name[0] >= 'A' && name[0] <= 'Z' {
						bad = append(bad, at+"."+name)
					}
				}
			}
			if v["in"] == "query" {
				if name, _ := v["name"].(string); name != "" && name[0] >= 'A' && name[0] <= 'Z' {
					bad = append(bad, at+" query "+name)
				}
			}
			for key, inner := range v {
				walk(at+"/"+key, inner)
			}
		case []any:
			for _, inner := range v {
				walk(at, inner)
			}
		}
	}
	walk("#", Describe().Built())
	sort.Strings(bad)
	if len(bad) > 0 {
		t.Fatalf("give these fields a json name:\n%s", strings.Join(bad, "\n"))
	}
}

// notCreates are operations named like creates that make nothing with an address of its own, so they answer no 201.
var notCreates = map[string]string{
	"newCalendarLink":  "replaces the person's calendar link",
	"newOwnSecret":     "replaces the secret of an app",
	"newMachineSecret": "replaces the secret of a machine account",
	"createApp":        "makes the Slack app at Slack",
	"createView":       "a view has no address of its own: the board lists it",
	// Links a repository to the project by its host and id: the link has no address, the project's list shows it.
	"addProjectRepository": "links a repository to a project",
}

// TestCreatesAnswer201 fails on an operation named add, create or new that declares no 201. The check middleware
// fails a 201 without Location, but only sees answers that are 201 already: a create that answers 200 got past it.
func TestCreatesAnswer201(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	var wrong []string
	for path, operations := range Describe().Built()["paths"].(spec.Schema) {
		for method, operation := range operations.(spec.Schema) {
			id, _ := operation.(spec.Schema)["operationId"].(string)
			responses, _ := operation.(spec.Schema)["responses"].(spec.Schema)
			creates := strings.HasPrefix(id, "add") || strings.HasPrefix(id, "create") || strings.HasPrefix(id, "new")
			if _, ok := responses["201"]; creates && !ok && notCreates[id] == "" {
				wrong = append(wrong, id+" ("+method+" "+path+")")
			}
		}
	}
	sort.Strings(wrong)
	if len(wrong) > 0 {
		t.Fatalf("answer 201 with base.Created, or say in notCreates why not:\n%s", strings.Join(wrong, "\n"))
	}
}
