package base

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestProblem(t *testing.T) {
	gin.SetMode(gin.TestMode)
	answer := func(handler gin.HandlerFunc, header string) (*httptest.ResponseRecorder, map[string]any) {
		router := gin.New()
		router.Use(RequestIDs("https://kam.example.test/"), gin.CustomRecovery(Recover))
		router.GET("/x", handler)
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/x", nil)
		if header != "" {
			r.Header.Set(RequestIDHeader, header)
		}
		router.ServeHTTP(w, r)
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		return w, body
	}

	w, body := answer(func(c *gin.Context) { Problem(c, NotFound, "That item was deleted.") }, "")
	id := w.Header().Get(RequestIDHeader)
	if w.Code != 404 || w.Header().Get("Content-Type") != "application/problem+json" || len(id) < 8 {
		t.Fatalf("status %d, type %q, id %q", w.Code, w.Header().Get("Content-Type"), id)
	}
	want := map[string]any{"type": "https://kam.example.test/docs/problems/not-found", "title": "Not found", "status": 404.0,
		"detail": "That item was deleted.", "instance": "/x", "code": "not_found", "requestId": id, "error": "That item was deleted."}
	for k, v := range want {
		if body[k] != v {
			t.Errorf("%s = %v, want %v", k, body[k], v)
		}
	}

	// Without a detail, the old error member still says something, for clients from before problems.
	_, body = answer(func(c *gin.Context) { Fields(c, "", FieldError{Pointer: "#/url", Detail: "Give this."}) }, "")
	if body["error"] != Invalid.Detail || body["detail"] != nil {
		t.Fatalf("a problem without a detail: %v", body)
	}

	w, body = answer(func(c *gin.Context) { Problem(c, Internal, "pq: relation secret_table does not exist") }, "proxy-id-12345")
	if w.Code != 500 || body["detail"] != Internal.Detail || strings.Contains(w.Body.String(), "secret_table") || body["requestId"] != "proxy-id-12345" {
		t.Fatalf("500 leaked or lost its id: %s", w.Body.String())
	}
	_, body = answer(func(c *gin.Context) { panic("boom") }, "")
	if body["code"] != "internal" {
		t.Fatalf("a panic should answer a problem: %v", body)
	}

	for _, k := range []Kind{RateLimited, Unavailable} {
		w, _ = answer(func(c *gin.Context) { Problem(c, k, "") }, "")
		if s, err := strconv.Atoi(w.Header().Get("Retry-After")); err != nil || s <= 0 {
			t.Fatalf("%d without Retry-After", k.Status)
		}
	}

	_, body = answer(func(c *gin.Context) { Fields(c, "", FieldError{Pointer: "#/title", Detail: "Give it a title."}) }, "")
	if errs, _ := body["errors"].([]any); body["status"] != 422.0 || len(errs) != 1 || errs[0].(map[string]any)["pointer"] != "#/title" {
		t.Fatalf("field errors: %v", body)
	}
	if KindFor(http.StatusTeapot) != BadRequest {
		t.Fatal("an unknown 4xx is a bad request")
	}
}

func TestProblemPages(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestIDs("https://kam.example.test"))
	router.GET("/docs/problems", ProblemPage)
	router.GET("/docs/problems/:slug", ProblemPage)
	for _, k := range Kinds {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", "/docs/problems/"+k.Slug, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), k.Code) || !strings.Contains(w.Body.String(), "https://kam.example.test/docs/problems/"+k.Slug) {
			t.Fatalf("page of %s: %d %s", k.Slug, w.Code, w.Body.String())
		}
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/docs/problems", nil))
	if w.Code != 200 || strings.Count(w.Body.String(), "<tr>") != len(Kinds)+1 {
		t.Fatalf("index: %d", w.Code)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/docs/problems/nonsense", nil))
	if w.Code != 404 {
		t.Fatalf("unknown type: %d", w.Code)
	}
}

// Answers that keep a protocol's own error format: OAuth (RFC 6749), JSON-RPC (MCP), and 416 for a video range.
var ownFormat = map[string]bool{
	"accounts/handlers_oauth.go:oauthError": true, "accounts/handlers_oauth.go:renewWeb": true, "apps/handlers_apps.go:authorizationError": true,
	"mcp/handlers_mcp.go:Handle": true, "base/files.go:videoRange": true,
	// The schema of the problem itself, which describes the old error member.
	"spec/document.go:problemSchema": true,
}

// TestErrorsAreProblems fails when a controller answers an error in any other way than with Problem.
func TestErrorsAreProblems(t *testing.T) {
	statusOf := func(e ast.Expr) int {
		switch v := e.(type) {
		case *ast.BasicLit:
			n, _ := strconv.Atoi(v.Value)
			return n
		case *ast.SelectorExpr:
			if x, ok := v.X.(*ast.Ident); ok && x.Name == "http" {
				for code := 400; code < 600; code++ {
					if text := http.StatusText(code); text != "" && "Status"+strings.NewReplacer(" ", "", "-", "", "'", "").Replace(text) == v.Sel.Name {
						return code
					}
				}
			}
		}
		return 0
	}
	for _, dir := range []string{"..", "../../http"} {
		_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || filepath.Base(path) == "problem.go" {
				return nil
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			rel := strings.TrimPrefix(strings.TrimPrefix(filepath.ToSlash(path), "../../http/"), "../")
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || ownFormat[rel+":"+fn.Name.Name] {
					continue
				}
				ast.Inspect(fn, func(n ast.Node) bool {
					switch v := n.(type) {
					case *ast.CompositeLit:
						for _, el := range v.Elts {
							if kv, ok := el.(*ast.KeyValueExpr); ok {
								if key, ok := kv.Key.(*ast.BasicLit); ok && key.Value == `"error"` {
									t.Errorf("%s: %s writes {\"error\": ...}; answer with base.Problem", fset.Position(v.Pos()), fn.Name.Name)
								}
							}
						}
					case *ast.CallExpr:
						sel, ok := v.Fun.(*ast.SelectorExpr)
						if !ok || len(v.Args) == 0 {
							return true
						}
						switch sel.Sel.Name {
						case "Status", "AbortWithStatus", "JSON", "AbortWithStatusJSON", "PureJSON", "IndentedJSON", "String", "Data":
							if statusOf(v.Args[0]) >= 400 {
								t.Errorf("%s: %s answers %d without a problem; use base.Problem", fset.Position(v.Pos()), fn.Name.Name, statusOf(v.Args[0]))
							}
						}
					}
					return true
				})
			}
			return nil
		})
	}
}

// A calendar feed or an upload has its secret in the address, which must not reach the log.
func TestLogLeavesTokensOut(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var written strings.Builder
	log.SetOutput(&written)
	defer log.SetOutput(os.Stderr)
	router := gin.New()
	router.Use(gin.CustomRecoveryWithWriter(io.Discard, Recover))
	router.GET("/fails/:token", func(c *gin.Context) { Problem(c, Internal, "broken") })
	router.GET("/panics/:token", func(c *gin.Context) { panic("boom") })
	for _, path := range []string{"/fails/", "/panics/"} {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path+"s3cret", nil))
	}
	if got := written.String(); strings.Contains(got, "s3cret") || !strings.Contains(got, "/fails/:token: broken") || !strings.Contains(got, "/panics/:token panicked") {
		t.Fatal(got)
	}
}
