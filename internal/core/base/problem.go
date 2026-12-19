package base

import (
	"crypto/rand"
	"encoding/base32"
	"log"
	"maps"
	"regexp"
	"strconv"
	"strings"

	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
)

// Kind is one type of problem (RFC 9457). Every error answer of the API is one of these, so clients can rely on its
// code, and its page under ProblemDocs explains it.
type Kind struct {
	Slug   string // the last part of its address, and of its page
	Status int
	Code   string // stable, for programs
	Title  string // the same for every problem of this type
	Detail string // said for a server error when the handler has nothing safer to say
	About  string // the page: what happened and what to do
}

var (
	BadRequest       = Kind{"bad-request", 400, "bad_request", "The request is not valid", "That request is not valid. Reload and try again.", product.Name + " could not read the request: a value is missing, has the wrong type, or the body is not valid JSON. Programs should check the request against the API description; people can reload the page and try again."}
	Invalid          = Kind{"validation-failed", 422, "validation_failed", "Some values are not valid", "Some values are not valid. Check them and try again.", "The request was read, but some values were refused. The errors list names each field with a JSON Pointer (for example #/title) and says what is wrong with it."}
	Unauthorized     = Kind{"unauthenticated", 401, "unauthenticated", "Sign-in needed", "Sign in to continue.", "The request has no valid session or token, or it has expired. Sign in again, or ask for a new token."}
	Forbidden        = Kind{"forbidden", 403, "forbidden", "Not allowed", "You don't have access to that.", "The caller is signed in, but their role does not allow this. An admin of the workspace or project can change the role."}
	MethodNotAllowed = Kind{"method-not-allowed", 405, "method_not_allowed", "Method not allowed", "This address does not take that method.", "The address exists, but not for this HTTP method. The Allow header, when sent, lists the ones it takes."}
	NotFound         = Kind{"not-found", 404, "not_found", "Not found", "That does not exist any more. Reload and try again.", "Nothing is at this address, or the caller may not see it. " + product.Name + " answers the same in both cases, so it never tells whether something hidden exists."}
	Conflict         = Kind{"conflict", 409, "conflict", "Conflict", "This changed in the meantime, or it exists already. Reload and try again.", "The request clashes with what is stored now: a name is taken, someone changed the same thing at the same time, or the change is not possible in the current state. Reload, then try again."}
	Gone             = Kind{"gone", 410, "gone", "No longer available", "This is no longer available.", "It existed, but was removed or has expired, for example a used link. Ask for a new one."}
	TooLarge         = Kind{"too-large", 413, "too_large", "Too large", "That is too large.", "The body or file is larger than " + product.Name + " accepts here. Send less, or a smaller file."}
	Dependency       = Kind{"failed-dependency", 424, "failed_dependency", "Something it needs is missing", "Something this needs is not set up yet.", "The request depends on something that is not ready, for example an integration that is not connected. Set that up first."}
	RateLimited      = Kind{"rate-limited", 429, "rate_limited", "Too many requests", "Too many attempts. Wait a moment and try again.", "The caller sent too many requests in a short time. Wait as long as the Retry-After header says, then try again."}
	Internal         = Kind{"internal", 500, "internal", "Internal error", "Something went wrong in " + product.Name + ". Try again.", product.Name + " failed while answering. Nothing about the cause is sent; the requestId leads an admin to the line in the server log. Trying again usually works."}
	Upstream         = Kind{"upstream-failed", 502, "upstream_failed", "Another service failed", "Another service did not answer as expected. Try again later.", product.Name + " asked another service (a code host, Slack, email or storage) and it failed. The detail says which. Try again later."}
	Unavailable      = Kind{"unavailable", 503, "unavailable", "Not available right now", product.Name + " cannot do that right now. Try again in a moment.", "This part of " + product.Name + " is switched off, starting or busy. Wait as long as the Retry-After header says, then try again."}
	// Restricted is a 403 about a linked item in a project the caller may not open (ATL-216).
	Restricted = Kind{"restricted", 403, "restricted", "Restricted", "That is in a project you can't open.", "The request touches an item in a project the caller may not read. " + product.Name + " shows only its key and status."}
)

// Kinds lists every problem type, for their pages and the API description.
var Kinds = []Kind{BadRequest, Invalid, Unauthorized, Forbidden, Restricted, NotFound, MethodNotAllowed, Conflict, Gone, TooLarge, Dependency, RateLimited, Internal, Upstream, Unavailable}

// ProblemDocs is where the page of each problem type is served.
const ProblemDocs = "/docs/problems/"

// KindFor gives the kind of an error status, for the few answers whose status is worked out at run time.
func KindFor(status int) Kind {
	for _, k := range Kinds {
		if k.Status == status && k != Restricted {
			return k
		}
	}
	switch {
	case status >= 500:
		return Internal
	default:
		return BadRequest
	}
}

// FieldError says what is wrong with one field. Pointer is a JSON Pointer into the request body, such as "#/title".
type FieldError struct {
	Pointer string `json:"pointer"`
	Detail  string `json:"detail"`
}

// Extra adds members to a problem, for clients that need more than the code (RFC 9457 extension members).
type Extra map[string]any

// Problem answers with a problem of this kind and stops the request. detail is the sentence people see; empty uses
// the kind's own. A 500 never shows its detail: it is logged with the request id instead.
func Problem(c *gin.Context, k Kind, detail string, extras ...Extra) {
	if k.Status >= 500 && k.Status != 502 && k.Status != 503 {
		if detail != "" {
			log.Printf("request %s: %s %s: %s", RequestID(c), c.Request.Method, c.Request.URL.Path, detail)
		}
		detail = ""
	}
	// A server error always says something safe. Otherwise detail is left out when the handler has nothing more
	// exact than the title, so that each client can say it in the words of what the person was doing.
	if detail == "" && k.Status >= 500 {
		detail = k.Detail
	}
	body := gin.H{}
	for _, extra := range extras {
		maps.Copy(body, extra)
	}
	maps.Copy(body, gin.H{
		"type": problemType(c, k), "title": k.Title, "status": k.Status,
		"instance": c.Request.URL.Path, "code": k.Code, "requestId": RequestID(c),
	})
	// The answer before ATL-225, kept on every problem for one release so older clients (scripts, the Slack app,
	// MCP) still read a sentence: the detail, or the kind's own.
	body["error"] = k.Detail
	if detail != "" {
		body["detail"] = detail
		body["error"] = detail
	}
	if (k.Status == 429 || k.Status == 503) && c.Writer.Header().Get("Retry-After") == "" {
		c.Header("Retry-After", strconv.Itoa(retryAfter(k)))
	}
	c.Header("Content-Type", "application/problem+json")
	c.AbortWithStatusJSON(k.Status, body)
	// AbortWithStatusJSON sets application/json; the problem type wins.
	c.Writer.Header().Set("Content-Type", "application/problem+json")
}

// Fields answers 422 with what is wrong with each field.
func Fields(c *gin.Context, detail string, fields ...FieldError) {
	Problem(c, Invalid, detail, Extra{"errors": fields})
}

// Status answers a problem for a status worked out at run time.
func Status(c *gin.Context, status int, detail string, extras ...Extra) {
	Problem(c, KindFor(status), detail, extras...)
}

// Fail answers 500 and logs err with the request id; nothing about it reaches the client.
func Fail(c *gin.Context, err error) {
	detail := ""
	if err != nil {
		detail = err.Error()
	}
	Problem(c, Internal, detail)
}

func retryAfter(k Kind) int {
	if k.Status == 429 {
		return 30
	}
	return 10
}

func problemType(c *gin.Context, k Kind) string {
	origin, _ := c.Get(originKey)
	base, _ := origin.(string)
	return strings.TrimRight(base, "/") + ProblemDocs + k.Slug
}

const (
	requestIDKey = "requestId"
	originKey    = "problemOrigin"
	// RequestIDHeader is sent with every answer, and read from a proxy that set it.
	RequestIDHeader = "X-Request-Id"
)

var goodRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{8,64}$`)

// RequestIDs gives every request an id: the proxy's when it sent a sensible one, otherwise a new one. It is in the
// X-Request-Id header of the answer, in every problem and in the server log. origin is this kam's own address,
// which problem types point to.
func RequestIDs(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHeader)
		if !goodRequestID.MatchString(id) {
			id = newRequestID()
		}
		c.Set(requestIDKey, id)
		c.Set(originKey, origin)
		c.Header(RequestIDHeader, id)
		c.Next()
	}
}

// RequestID is the id of this request, for log lines.
func RequestID(c *gin.Context) string {
	return c.GetString(requestIDKey)
}

// Recover answers a panic with a 500 problem and logs it with the request id.
func Recover(c *gin.Context, err any) {
	log.Printf("request %s: %s %s panicked: %v", RequestID(c), c.Request.Method, c.Request.URL.Path, err)
	if !c.Writer.Written() {
		Problem(c, Internal, "")
		return
	}
	c.Abort()
}

func newRequestID() string {
	b := make([]byte, 15)
	_, _ = rand.Read(b)
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b))
}
