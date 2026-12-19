package core

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// docs/routes.md lists every address by area with the handler that answers it, so a route can be followed from
// core/router.go to its area's routes.go, handlers, service and SQL. TestRoutesDocument fails when the list no longer
// matches the routes; KAM_UPDATE_ROUTES=1 writes it again.
const routesFile = "../../docs/routes.md"

func TestRoutesDocument(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	text := routesDocument()
	if os.Getenv("KAM_UPDATE_ROUTES") != "" {
		if err := os.WriteFile(routesFile, text, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	saved, err := os.ReadFile(routesFile)
	if err != nil || !bytes.Equal(bytes.ReplaceAll(saved, []byte("\r\n"), []byte("\n")), text) {
		t.Errorf("%s does not match the routes. Write it again with KAM_UPDATE_ROUTES=1 go test ./internal/core -run TestRoutesDocument", routesFile)
	}
}

func routesDocument() []byte {
	var b strings.Builder
	b.WriteString(`# Routes

Written by ` + "`KAM_UPDATE_ROUTES=1 go test ./internal/core -run TestRoutesDocument`" + `. Do not edit.

Every address, by area, with the file and handler that answers it, what it reads and what it answers. A route of
core goes ` + "`internal/core/router.go`" + ` → ` + "`internal/core/<area>/routes.go`" + ` → the handler in
` + "`handlers*.go`" + ` → the service in ` + "`service*.go`" + ` → its SQL in ` + "`<area>.sql`" + `. A route of an integration is in its own folder,
` + "`internal/integrations/<vendor>`" + `, mounted by ` + "`internal/core/providers.go`" + `.
`)
	files := handlerFiles{}
	var areas []string
	byArea := map[string][]string{}
	for _, route := range Describe().Routes {
		// A handler made by a function, such as StartSignIn(kind), is named after that function.
		handler := strings.TrimSuffix(strings.TrimPrefix(route.Handler, "kam/internal/"), "-fm")
		if dot := strings.LastIndex(handler, ".func"); dot > 0 {
			handler = handler[:dot]
		}
		if _, seen := byArea[route.Tag]; !seen {
			areas = append(areas, route.Tag)
		}
		var reads []string
		for _, t := range []reflect.Type{route.BodyType, route.QueryType} {
			if t != nil {
				reads = append(reads, typeName(t))
			}
		}
		if route.BodyRaw != "" {
			reads = append(reads, route.BodyRaw)
		}
		var answers []string
		statuses := make([]int, 0, len(route.Answers))
		for status := range route.Answers {
			statuses = append(statuses, status)
		}
		slices.Sort(statuses)
		for _, status := range statuses {
			answer := route.Answers[status]
			what := answer.Raw
			if answer.Type != nil {
				what = typeName(answer.Type)
			}
			answers = append(answers, strings.TrimSpace(fmt.Sprintf("%d %s", status, what)))
		}
		byArea[route.Tag] = append(byArea[route.Tag], fmt.Sprintf("| %s `%s` | `%s` `%s` | %s | %s |\n", route.Method, route.Path,
			files.of(handler), handler[strings.LastIndex(handler, ".")+1:], strings.Join(reads, ", "), strings.Join(answers, ", ")))
	}
	slices.Sort(areas)
	for _, area := range areas {
		fmt.Fprintf(&b, "\n## %s\n\n| Route | Handler | Reads | Answers |\n| --- | --- | --- | --- |\n", area)
		for _, line := range byArea[area] {
			b.WriteString(line)
		}
	}
	return []byte(b.String())
}

func typeName(t reflect.Type) string {
	return strings.ReplaceAll(t.String(), "kam/internal/", "")
}

// handlerFiles finds the file of a handler, such as core/board.Handlers.CreateLabel, by reading its folder.
type handlerFiles map[string]map[string]string

func (h handlerFiles) of(handler string) string {
	dot := strings.Index(handler, ".")
	dir, method := handler[:dot], handler[dot+1:]
	if h[dir] == nil {
		h[dir] = map[string]string{}
		fset := token.NewFileSet()
		names, _ := filepath.Glob(filepath.Join("..", filepath.FromSlash(dir), "*.go"))
		for _, name := range names {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
			if err != nil {
				continue
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				key := fn.Name.Name
				if fn.Recv != nil && len(fn.Recv.List) == 1 {
					recv := fn.Recv.List[0].Type
					if star, ok := recv.(*ast.StarExpr); ok {
						recv = star.X
					}
					if id, ok := recv.(*ast.Ident); ok {
						key = id.Name + "." + key
					}
				}
				h[dir][key] = "internal/" + dir + "/" + filepath.Base(name)
			}
		}
	}
	if file, ok := h[dir][method]; ok {
		return file
	}
	return "internal/" + dir
}
