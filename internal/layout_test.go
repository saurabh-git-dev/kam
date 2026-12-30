package internal

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/points/externalconversation"
	"kam/internal/contracts/points/importer"
	"kam/internal/database/migration/rules"
	"kam/internal/integrations/all"
	"kam/internal/platform/product"
)

func TestLayout(t *testing.T) {
	read := 0
	err := walkGo(func(name, file string) error {
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		var imports []string
		for _, one := range parsed.Imports {
			used, err := strconv.Unquote(one.Path.Value)
			if err != nil {
				return err
			}
			imports = append(imports, used)
		}
		read++
		for _, problem := range misplaced(name, imports) {
			t.Errorf("%s: %s", name, problem)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if read < 100 {
		t.Errorf("read only %d files", read)
	}
}

func walkGo(fn func(name, file string) error) error {
	return filepath.WalkDir(".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(file, ".go") {
			return err
		}
		return fn(filepath.ToSlash(file), file)
	})
}

// TestOneStepUp keeps the step-up check in one place: only core/access's StepUp asks whether a session proved recently that
// it is the person, so no feature picks its own window.
func TestOneStepUp(t *testing.T) {
	err := filepath.WalkDir(".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(name, ".go") {
			return err
		}
		dir := filepath.ToSlash(filepath.Dir(name))
		if dir == "core/access" || dir == "core/access/queries" || name == "layout_test.go" {
			return nil
		}
		text, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		for _, call := range []string{".GrantRecent(", ".ProveGrant("} {
			if strings.Contains(string(text), call) {
				t.Errorf("%s: ask core/access's StepUp instead of %s", name, strings.Trim(call, ".("))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestMisplaced(t *testing.T) {
	for _, one := range []struct {
		name, used string
		wrong      bool
	}{
		{"core/board/service.go", "testing", true},
		{"services/items.go", "fmt", true},
		{"services/items/board.go", "github.com/gin-gonic/gin", true},
		{"services/items/board.go", "kam/internal/core/base", true},
		{"jobs/push.go", "kam/internal/core", true},
		{"app/start.go", "kam/internal/core", false},
		{"app/start.go", "kam/internal/core/base", true},
		{"core/board/handlers.go", "kam/internal/core/base", false},
		{"core/board/handlers.go", "github.com/gin-gonic/gin", false},
		{"core/board/service.go", "github.com/gin-gonic/gin", true},
		{"core/board/service.go", "kam/internal/core/base", true},
		{"core/board/handlers_board.go", "github.com/gin-gonic/gin", false},
		{"core/board/handlers_board.go", "kam/internal/core/base", false},
		{"core/board/service_fields.go", "github.com/gin-gonic/gin", true},
		{"core/board/service.go", "kam/internal/core/base", true},
		{"platform/email/email.go", "kam/internal/platform/support", false},
		{"platform/email/email.go", "kam/internal/core/accounts", true},
		{"core/spec/routes.go", "github.com/gin-gonic/gin", false},
		{"core/router.go", "kam/internal/core/board", false},
		{"services/chat/items.go", "kam/internal/core/items", false},
		{"services/chat/test.go", "testing", true},
		{"services/chat/items_test.go", "testing", false},
		{"integrations/gitlab/gitlab.go", "kam/internal/contracts/points/codehost", false},
		{"integrations/github/service.go", "kam/internal/integrations/github/store", false},
		{"integrations/github/service.go", "github.com/gin-gonic/gin", false},
		{"integrations/github/service.go", "kam/internal/core/base", true},
		{"integrations/github/store/db.go", "kam/internal/core/store", true},
		{"integrations/gitlab/gitlab.go", "kam/internal/integrations/github/queries", true},
		{"services/codehosts/site.go", "kam/internal/integrations/github/queries", true},
		{"contracts/provider/web.go", "github.com/gin-gonic/gin", false},
		{"integrations/gitlab/gitlab.go", "kam/internal/platform/outside", false},
		{"integrations/gitlab/gitlab.go", "kam/internal/core/store", true},
		{"integrations/gitlab/gitlab.go", "kam/internal/core/app", true},
		{"integrations/gitlab/gitlab.go", "kam/internal/core/items", true},
		{"integrations/gitlab/gitlab.go", "kam/internal/contracts/points/ai", false},
		{"integrations/gitlab/gitlab.go", "kam/internal/integrations/anthropic", true},
		{"integrations/openai/openai.go", "kam/internal/libs/openaicompat", false},
		{"integrations/openai/openai.go", "kam/internal/integrations/anthropic", true},
		{"integrations/anthropic/anthropic.go", "kam/internal/core/pilot", true},
		{"integrations/anthropic/anthropic.go", "github.com/anthropics/anthropic-sdk-go/v2", false},
		{"core/pilot/engine/providers.go", "kam/internal/integrations/anthropic", true},
		{"core/pilot/engine/providers.go", "kam/internal/contracts/points/ai", false},
		{"integrations/all/all.go", "kam/internal/integrations/anthropic", false},
		{"integrations/mycustom/mycustom.go", "kam/internal/contracts/points/codehost", false},
		{"integrations/mycustom/mycustom.go", "kam/internal/core/app", true},
		{"integrations/mycustom/store/db.go", "kam/internal/core/store", true},
		{"signin/oidc/oidc.go", "kam/internal/signin/openid", false},
		{"integrations/gitlab/gitlab.go", "kam/internal/signin/openid", true},
		{"integrations/slack/bot.go", "kam/internal/libs/slack", false},
		{"integrations/slack/bot.go", "kam/internal/contracts/points/externalconversation", false},
		{"integrations/slack/bot.go", "kam/internal/contracts/points/codehost", false},
		{"integrations/slack/pilot_ask.go", "kam/internal/contracts/points/pilot", false},
		{"integrations/slack/pilot_ask.go", "kam/internal/core/pilot", true},
		{"core/externalconversations/service_providers.go", "kam/internal/core/pilot", false},
		{"core/externalconversations/service_providers.go", "kam/internal/core/pilot/engine", true},
		{"core/pilot/service_questions.go", "kam/internal/contracts/points/pilot", false},
		{"core/pilot/service_questions.go", "kam/internal/contracts/points/externalconversation", true},
		{"core/pilot/engine/chat.go", "kam/internal/libs/slack", true},
		{"core/pilot/engine/chat.go", "kam/internal/contracts/kit/commands", true},
		{"core/externalconversations/service_rules.go", "kam/internal/contracts/kit/commands", false},
		{"core/externalconversations/service_rules.go", "kam/internal/core/pilot/intent", true},
		{"libs/slack/blocks.go", "kam/internal/platform/support", false},
		{"libs/slack/blocks.go", "kam/internal/contracts/points/externalconversation", false},
		{"libs/slack/blocks.go", "kam/internal/core/app", true},
		{"libs/slack/blocks.go", "kam/internal/integrations/slack/store", true},
		{"libs/gitea/client.go", "kam/internal/libs/openaicompat", false},
		{"signin/google/google.go", "kam/internal/contracts/points/codehost", true},
		{"libs/openaicompat/client.go", "kam/internal/contracts/points/ai", false},
		{"libs/openaicompat/client.go", "kam/internal/core/store", true},
		{"contracts/points/ai/model.go", "kam/internal/core/pilot/engine", true},
		{"contracts/points/ai/model.go", "kam/internal/contracts/extension", false},
		{"contracts/points/codehost/codehost.go", "kam/internal/core/store", true},
		{"contracts/points/codehost/codehost.go", "kam/internal/platform/outside", false},
		{"core/notifications/service_channels.go", "kam/internal/contracts/points/notification", false},
		{"core/notifications/channels/email/email.go", "kam/internal/contracts/points/ai", true},
		{"core/notifications/service_channels.go", "kam/internal/core/pilot", true},
		{"contracts/points/notification/notification.go", "kam/internal/contracts/points/pilot", true},
		{"integrations/slack/notify_send.go", "kam/internal/contracts/points/notification", false},
		{"imports/jira/jira.go", "kam/internal/contracts/points/importer", false},
		{"imports/jira/jira.go", "kam/internal/platform/outside", false},
		{"imports/jira/jira.go", "kam/internal/core/imports", true},
		{"imports/jira/jira.go", "kam/internal/core/store", true},
		{"imports/jira/jira.go", "kam/internal/contracts/points/codehost", true},
		{"imports/jira/jira.go", "kam/internal/imports/linear", true},
		{"imports/github/github.go", "kam/internal/integrations/github", true},
		{"integrations/github/service.go", "kam/internal/imports/github", true},
		{"core/imports/service.go", "kam/internal/imports/csv", true},
		{"integrations/all/all.go", "kam/internal/imports/csv", false},
		{"integrations/slack/notify_send.go", "kam/internal/contracts/points/pilot", true},
		{"contracts/kit/commands/parse.go", "kam/internal/platform/support", false},
		{"contracts/kit/commands/parse.go", "kam/internal/contracts/points/externalconversation", true},
		{"contracts/kit/commands/parse.go", "kam/internal/core/app", true},
		{"contracts/kit/commands/parse.go", "kam/internal/contracts/host", true},
		{"integrations/slack/bot.go", "kam/internal/contracts/kit/commands", false},
	} {
		if got := misplaced(one.name, []string{one.used}); (len(got) > 0) != one.wrong {
			t.Errorf("%s with %s: %q", one.name, one.used, got)
		}
	}
}

func misplaced(name string, imports []string) (problems []string) {
	const own = "kam/internal/"
	dir := path.Dir(name)
	if dir == "http" || dir == "services" {
		problems = append(problems, "put this in the package of its area, such as "+dir+"/items")
	}
	// A folder below a provider, such as its store, is part of it.
	owner, point, _, isProvider := providerOf(dir)
	// Providers answer their own addresses through what Plug hands them, so they may use gin too.
	// An area of core keeps its handlers and its service side by side; only the handlers answer requests.
	area := isArea(dir)
	service := area && strings.HasPrefix(path.Base(name), "service")
	web := area && !service || dir == "core/spec" || dir == "core/base" || dir == "core/middleware" || dir == "core" || dir == "contracts/provider" || isProvider
	// The fakes and the contract tests in test/ are only for tests.
	test := strings.HasSuffix(name, "_test.go")
	for _, used := range imports {
		switch {
		case !test && (used == "testing" || strings.HasPrefix(used, "kam/test/")):
			problems = append(problems, "Go runs tests only from files that end in _test.go")
		case service && (used == "github.com/gin-gonic/gin" || used == own+"core/base" || used == own+"core/spec"):
			problems = append(problems, "a service knows nothing of HTTP, because Slack, MCP, Pilot and jobs call it too: keep the part that answers a request in handlers_*.go")
		case !web && used == "github.com/gin-gonic/gin":
			problems = append(problems, "only handlers and core's router may use gin, so keep the part that answers a request in an area's handlers_*.go")
		// app starts kam, so it is the one place outside core that hands the shared app to the router.
		case dir == "app" && used == own+"core":
		case !web && (used == own+"core/base" || used == own+"core/middleware" || used == own+"core"):
			problems = append(problems, "nothing outside the handlers and core's router may use "+used+", so move the shared rule to a service")
		case !test && strings.HasPrefix(dir, "contracts/") && strings.HasPrefix(used, own) && !strings.HasPrefix(used, own+"contracts/") &&
			!strings.HasPrefix(used, own+"platform/") && !strings.HasPrefix(used, own+"libs/"):
			problems = append(problems, "a contract is interfaces and registries, and uses only contracts, platform and libs, never "+used)
		// kam's bot asks Pilot only through contracts/points/pilot, and Pilot knows nothing of an external conversation.
		case within(dir, "core/externalconversations") && strings.HasPrefix(used, own+"core/pilot/"):
			problems = append(problems, "the bot asks Pilot through contracts/points/pilot, never "+used)
		case within(dir, "core/pilot") && (strings.Contains(used, "slack") || used == own+"contracts/points/externalconversation" || used == own+"contracts/kit/commands" || within(strings.TrimPrefix(used, own), "core/externalconversations")):
			problems = append(problems, "Pilot knows nothing of an external conversation, so it may not use "+used)
		// Telling people of changes never asks an AI (AGENTS.md): not the point, nor core's delivery, nor a channel.
		case (within(dir, "contracts/points/notification") || within(dir, "core/notifications") || isProvider && strings.Contains(path.Base(name), "notif")) &&
			(within(strings.TrimPrefix(used, own), "core/pilot") || used == own+"contracts/points/pilot" || used == own+"contracts/points/ai"):
			problems = append(problems, "delivering notifications never asks an AI, so it may not use "+used)
		case strings.HasPrefix(dir, "platform/") && strings.HasPrefix(used, own) &&
			!strings.HasPrefix(used, own+"platform/") && !strings.HasPrefix(used, own+"libs/"):
			problems = append(problems, "platform holds building blocks with no rules of kam and uses only platform and libs, never "+used)
		}
		problems = append(problems, providerProblems(dir, owner, point, isProvider, test, used)...)
	}
	return problems
}

func within(dir, folder string) bool { return dir == folder || strings.HasPrefix(dir, folder+"/") }

// isArea tells whether a folder is an area of core, such as core/board, rather than core's own HTTP frame.
func isArea(dir string) bool {
	rest, found := strings.CutPrefix(dir, "core/")
	return found && !strings.Contains(rest, "/") && !slices.Contains([]string{"app", "base", "middleware", "spec", "services"}, rest)
}

// providerOf tells whether a folder is part of an integration, internal/integrations/<vendor>, of a sign-in provider,
// signin/<vendor>, or of an importer, imports/<name>, and which. openid is shared by the sign-in providers and is none
// itself.
func providerOf(dir string) (owner, point string, shared, ok bool) {
	if rest, found := strings.CutPrefix(dir, "integrations/"); found && dir != "integrations/all" {
		vendor, _, _ := strings.Cut(rest, "/")
		return "integrations/" + vendor, "", false, true
	}
	if rest, found := strings.CutPrefix(dir, "signin/"); found {
		vendor, _, _ := strings.Cut(rest, "/")
		return "signin/" + vendor, "contracts/points/auth", vendor == "openid", true
	}
	if rest, found := strings.CutPrefix(dir, "imports/"); found {
		name, _, _ := strings.Cut(rest, "/")
		return "imports/" + name, "contracts/points/importer", false, true
	}
	return "", "", false, false
}

var points = []string{"contracts/points/auth", "contracts/points/externalconversation", "contracts/points/codehost", "contracts/points/importer", "contracts/points/ai", "contracts/points/notification"}

// providerProblems are the rules of the plan's §4.3 and §4.3c: a provider gets what Plug hands it and never the database,
// the app or another point's providers; only integrations/all lists providers; the ai point knows no Pilot.
func providerProblems(dir, owner, point string, isProvider, test bool, used string) []string {
	inner, ours := strings.CutPrefix(used, "kam/internal/")
	if !ours || test {
		return nil
	}
	usedOwner, _, usedShared, usedProvider := providerOf(inner)
	lib := strings.HasPrefix(inner, "libs/")
	allowed := []string{"contracts/provider", "contracts/extension", "contracts/kit/icon", "contracts/kit/commands", "platform/product", "platform/outside", "platform/support", "platform/imaging"}
	switch {
	case strings.HasPrefix(dir, "libs/") && !lib && !slices.Contains(allowed, inner) && !slices.Contains(points, inner):
		return []string{"a library uses only the points' types, provider, extension, icon, product, outside, support and other libraries: keep what needs more of kam in the integration"}
	case isProvider && usedProvider && usedOwner == owner:
		return nil
	case usedProvider && inner != usedOwner:
		return []string{"only its provider may use " + used}
	case isProvider && usedProvider && !(usedShared && point == "contracts/points/auth"):
		return []string{"an integration or provider may not use another; share code in internal/libs instead"}
	case isProvider && !usedProvider && !lib && !slices.Contains(allowed, inner) &&
		!(point == "" && (slices.Contains(points, inner) || inner == "contracts/points/pilot" || inner == "contracts/host")) && inner != point:
		return []string{"an integration gets what Plug hands it, never " + used + " (the plan's §4.3)"}
	case !isProvider && usedProvider && dir != "integrations/all":
		return []string{"only integrations/all lists providers; use the extension point instead of " + used}
	case dir == "contracts/points/ai" && inner != "contracts/extension":
		return []string{"ai is what Pilot needs from a model and uses nothing of kam but extension"}
	case dir == "contracts/kit/commands" && inner != "platform/support" && inner != "platform/product":
		return []string{"the commands library reads only the text and what the provider hands it, so it uses nothing of kam but support and product"}
	}
	return nil
}

// TestAreasUseServices keeps each area readable on its own: an area uses another area's service, never its handlers.
// Only core's router builds the handlers.
func TestAreasUseServices(t *testing.T) {
	err := walkGo(func(name, file string) error {
		dir := path.Dir(name)
		if !isArea(dir) {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		areas := map[string]string{}
		for _, one := range parsed.Imports {
			used, _ := strconv.Unquote(one.Path.Value)
			inner, ours := strings.CutPrefix(used, "kam/internal/")
			if !ours || !isArea(inner) || inner == dir {
				continue
			}
			local := path.Base(inner)
			if one.Name != nil {
				local = one.Name.Name
			}
			areas[local] = inner
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if id, ok := sel.X.(*ast.Ident); ok && areas[id.Name] != "" && strings.Contains(sel.Sel.Name, "Handlers") {
					t.Errorf("%s: uses %s.%s; use the service of %s instead", name, id.Name, sel.Sel.Name, areas[id.Name])
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestProviderContracts checks that every provider runs the contract test of test/contracts/provider.
func TestProviderContracts(t *testing.T) {
	for _, parent := range []string{"integrations", "signin"} {
		list, err := os.ReadDir(parent)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range list {
			dir := parent + "/" + entry.Name()
			if _, _, shared, ok := providerOf(dir); !entry.IsDir() || !ok || shared {
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, "contract_test.go")); err != nil {
				t.Errorf("%s has no contract_test.go that runs contract.Run(t, New()) from test/contracts/provider", dir)
			}
		}
	}
}

// hostServices are the fields of host.Services, which every Plug hands, and As, which binds the services of
// actingServices to a person.
var hostServices = []string{"People", "Items", "Files", "Brand", "ExternalConversations", "As"}

// actingServices are the fields of host.PersonServicesInTx and host.PersonServices, the services As binds to a person, in a unit of
// work or outside one. A provider asks one as As.<field>, from host.Services.As or Tx.As.
var actingServices = []string{"People", "Items", "Edits", "Files", "Reminders", "ExternalConversations"}

// workServices are the methods of host.Tx that give a service of no person in the unit. A provider asks one as the
// host service of the same name.
var workServices = []string{"People", "ExternalConversations"}

// hostGrants are the host services each provider may ask, by its folder, the bound ones as As.<field>. Every other
// provider asks none.
var hostGrants = map[string][]string{
	"integrations/slack": {"People", "Items", "Files", "Brand", "ExternalConversations", "As",
		"As.People", "As.Items", "As.Edits", "As.Files", "As.Reminders", "As.ExternalConversations"},
}

// boundBy says whether a call gives the services bound to a person: Host.As, or a provider's own method named as that
// wraps it.
func boundBy(call *ast.CallExpr) bool {
	fun, ok := call.Fun.(*ast.SelectorExpr)
	return ok && (fun.Sel.Name == "As" || fun.Sel.Name == "as")
}

// TestProviderAsksGrantedHosts keeps a provider to the host services hostGrants gives it. The Plug hands every provider
// all of them, so a new use of one is a choice to make here, where it shows in review.
// contractKinds are the folders of internal/contracts: the extension points, the libraries a provider may use, what core
// offers every provider, and the mechanism of providers and points.
var contractKinds = []string{"points", "kit", "host", "provider", "extension"}

// TestContractKinds keeps internal/contracts grouped by kind: every folder directly under contracts/points declares
// exactly one extension.Point, and nothing else in contracts declares one.
func TestContractKinds(t *testing.T) {
	declared := map[string]int{}
	err := walkGo(func(name, file string) error {
		rest, found := strings.CutPrefix(name, "contracts/")
		if !found || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		kind, inner, _ := strings.Cut(rest, "/")
		if !slices.Contains(contractKinds, kind) || (kind == "points" || kind == "kit") && !strings.Contains(inner, "/") {
			t.Errorf("%s: a contract goes in a folder of contracts/points or contracts/kit, or in contracts/host, contracts/provider or contracts/extension", name)
		}
		folder := path.Dir(name)
		if kind == "points" {
			point, _, _ := strings.Cut(inner, "/")
			folder = "contracts/points/" + point
			declared[folder] += 0
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			index, ok := lit.Type.(*ast.IndexExpr)
			if !ok {
				return true
			}
			if sel, ok := index.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "Point" {
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "extension" {
					declared[folder]++
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(declared) == 0 {
		t.Fatal("read no contracts")
	}
	for folder, n := range declared {
		switch points := strings.HasPrefix(folder, "contracts/points/"); {
		case points && n != 1:
			t.Errorf("%s declares %d extension points; a folder of contracts/points declares exactly one", folder, n)
		case !points && n > 0:
			t.Errorf("%s declares an extension point; points go in contracts/points", folder)
		}
	}
}

func TestProviderAsksGrantedHosts(t *testing.T) {
	err := walkGo(func(name, file string) error {
		owner, _, _, ok := providerOf(path.Dir(name))
		if !ok || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		local := ""
		for _, one := range parsed.Imports {
			if used, _ := strconv.Unquote(one.Path.Value); used == "kam/internal/contracts/host" {
				local = "host"
				if one.Name != nil {
					local = one.Name.Name
				}
			}
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			id, isIdent := sel.X.(*ast.Ident)
			inner, isField := sel.X.(*ast.SelectorExpr)
			call, isCall := sel.X.(*ast.CallExpr)
			fromHost := (isIdent && local != "" && id.Name == local) || (isField && inner.Sel.Name == "Host")
			asked := ""
			switch {
			case fromHost && (sel.Sel.Name == "Bind" || sel.Sel.Name == "RunInTx"):
				t.Errorf("%s: calls host.Services.%s, which core sets; a provider calls As and InTx", name, sel.Sel.Name)
			case fromHost && slices.Contains(hostServices, sel.Sel.Name):
				asked = sel.Sel.Name
			case isCall && boundBy(call) && slices.Contains(actingServices, sel.Sel.Name):
				asked = "As." + sel.Sel.Name
			case isCall && len(call.Args) == 0 && slices.Contains(workServices, sel.Sel.Name):
				asked = sel.Sel.Name
			}
			if asked != "" && !slices.Contains(hostGrants[owner], asked) {
				t.Errorf("%s: asks the host service %s, which hostGrants does not give %s", name, asked, owner)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// actingNames are the names a parameter of contracts/host may not have: the person whose rights apply is bound once,
// by host.Services.As, and never passed to a method. A parameter about a person the call is about, not who makes it, is
// named for who that is, such as sender, assignee or people.
var actingNames = []string{"person", "actor", "by"}

// TestHostActsOnlyThroughHandle keeps the person whose rights apply out of the methods of contracts/host: no method of
// its interfaces but As, which binds them, takes one by the names in actingNames, host.Services hands no Acting service, and host.PersonServices hands only
// those. A method whose query checks a person's rights therefore lives in an Acting interface, where a provider reaches it
// only through As.
func TestHostActsOnlyThroughHandle(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("contracts", "host", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string][]*ast.Field{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			switch typ := spec.Type.(type) {
			case *ast.InterfaceType:
				for _, method := range typ.Methods.List {
					fn, ok := method.Type.(*ast.FuncType)
					if !ok || method.Names[0].Name == "As" {
						continue
					}
					for _, param := range fn.Params.List {
						for _, named := range param.Names {
							if slices.Contains(actingNames, named.Name) {
								t.Errorf("%s: host.%s.%s takes %s; the acting person is bound by Services.As", file, spec.Name.Name, method.Names[0].Name, named.Name)
							}
						}
					}
				}
			case *ast.StructType:
				fields[spec.Name.Name] = typ.Fields.List
			}
			return true
		})
	}
	if len(fields["Services"]) == 0 || len(fields["PersonServices"]) == 0 || len(fields["PersonServicesInTx"]) == 0 {
		t.Fatal("contracts/host declares no Services, PersonServices or PersonServicesInTx")
	}
	for _, field := range fields["Services"] {
		if typ, ok := field.Type.(*ast.Ident); ok && strings.HasPrefix(typ.Name, "Acting") {
			t.Errorf("host.Services hands %s, which only As may give", typ.Name)
		}
	}
	for _, field := range append(slices.Clone(fields["PersonServices"]), fields["PersonServicesInTx"]...) {
		if typ, ok := field.Type.(*ast.Ident); !ok || !strings.HasPrefix(typ.Name, "Acting") {
			t.Errorf("host.PersonServices or host.PersonServicesInTx hands %s, which is not an Acting service", field.Names[0].Name)
		} else if !slices.Contains(actingServices, field.Names[0].Name) {
			t.Errorf("host.PersonServices.%s or host.PersonServicesInTx.%[1]s is not in actingServices", field.Names[0].Name)
		}
	}
	for _, field := range fields["Attachment"] {
		for _, named := range field.Names {
			if slices.Contains(actingNames, strings.ToLower(named.Name)) {
				t.Errorf("host.Attachment names the acting person in %s", named.Name)
			}
		}
	}
}

// TestHostWorkOwnsTheTransaction keeps the transaction out of contracts/host: core begins, commits and rolls back a
// provider's unit of work, so no function or method there takes a pgx.Tx, and only Tx.Tx gives one, for the
// provider's own queries.
func TestHostWorkOwnsTheTransaction(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("contracts", "host", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var given []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		isTx := func(expr ast.Expr) bool {
			sel, ok := expr.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Tx" {
				return false
			}
			pkg, ok := sel.X.(*ast.Ident)
			return ok && pkg.Name == "pgx"
		}
		check := func(where string, fn *ast.FuncType) {
			for _, param := range fn.Params.List {
				if isTx(param.Type) {
					t.Errorf("%s: %s takes a pgx.Tx; core owns the unit of work's transaction", file, where)
				}
			}
			if fn.Results == nil {
				return
			}
			for _, result := range fn.Results.List {
				if isTx(result.Type) {
					given = append(given, where)
				}
			}
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.TypeSpec:
				if iface, ok := node.Type.(*ast.InterfaceType); ok {
					for _, method := range iface.Methods.List {
						if fn, ok := method.Type.(*ast.FuncType); ok {
							check(node.Name.Name+"."+method.Names[0].Name, fn)
						}
					}
					return false
				}
			case *ast.FuncDecl:
				check(node.Name.Name, node.Type)
				return false
			case *ast.Field:
				if fn, ok := node.Type.(*ast.FuncType); ok && len(node.Names) > 0 {
					check(node.Names[0].Name, fn)
				}
			}
			return true
		})
	}
	if !slices.Equal(given, []string{"Tx.Tx"}) {
		t.Errorf("contracts/host gives a pgx.Tx from %v; only Tx.Tx gives one", given)
	}
}

// httpRequests are what in net/http sends a request.
var httpRequests = []string{"NewRequest", "NewRequestWithContext", "DefaultClient", "Get", "Head", "Post", "PostForm"}

// TestUnitOfWorkCallsNoService keeps the network out of a provider's unit of work: a function literal that takes a
// host.Tx, as InTx runs, makes no request of net/http and names no Client or Call of a library in internal/libs, which
// every call to an outside service goes through, so a unit's transaction is not held open while one answers. The rule reads only the
// literal itself: it does not see a call made by a function or method that the literal calls (such as a bot's reading
// a person's name from Slack), a client kept in a variable or a field before the literal, a unit run by a named
// function instead of a literal, or a library outside internal/libs.
func TestUnitOfWorkCallsNoService(t *testing.T) {
	err := walkGo(func(name, file string) error {
		if _, _, _, ok := providerOf(path.Dir(name)); !ok || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		hostName, network := "", map[string]bool{}
		for _, one := range parsed.Imports {
			used, _ := strconv.Unquote(one.Path.Value)
			local := path.Base(used)
			if one.Name != nil {
				local = one.Name.Name
			}
			switch {
			case used == "kam/internal/contracts/host":
				hostName = local
			case used == "net/http" || strings.HasPrefix(used, "kam/internal/libs/"):
				network[local] = used == "net/http"
			}
		}
		if hostName == "" {
			return nil
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			lit, ok := n.(*ast.FuncLit)
			if !ok || len(lit.Type.Params.List) != 1 {
				return true
			}
			typ, ok := lit.Type.Params.List[0].Type.(*ast.SelectorExpr)
			if !ok || typ.Sel.Name != "Tx" {
				return true
			}
			if pkg, ok := typ.X.(*ast.Ident); !ok || pkg.Name != hostName {
				return true
			}
			ast.Inspect(lit.Body, func(inner ast.Node) bool {
				sel, ok := inner.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkg, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				isHTTP, found := network[pkg.Name]
				if found && (isHTTP && slices.Contains(httpRequests, sel.Sel.Name) || !isHTTP && (sel.Sel.Name == "Client" || sel.Sel.Name == "Call")) {
					t.Errorf("%s: a unit of work names %s.%s; call the outside service before or after the unit", name, pkg.Name, sel.Sel.Name)
				}
				return true
			})
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

var (
	createdTrigger = regexp.MustCompile(`(?is)\bcreate\s+(?:or\s+replace\s+)?(?:constraint\s+)?trigger\s+"?([a-z0-9_]+)"?\s.*?\bon\s+(?:only\s+)?"?([a-z0-9_]+)"?`)
	droppedTrigger = regexp.MustCompile(`(?i)\bdrop\s+trigger\s+(?:if\s+exists\s+)?"?([a-z0-9_]+)"?\s+on\s+"?([a-z0-9_]+)"?`)
)

// TestProviderTriggersOnlyOwnTables keeps an integration's triggers on its own tables: what must happen when core's
// rows change, core does itself and asks the provider for (such as provider.PersonRemover, or the posts of
// externalconversations). The migrations applied before this rule may have made one, as long as a later one of the same
// integration drops it.
func TestProviderTriggersOnlyOwnTables(t *testing.T) {
	owners, err := os.ReadDir("integrations")
	if err != nil {
		t.Fatal(err)
	}
	for _, owner := range owners {
		files, _ := filepath.Glob(filepath.Join("integrations", owner.Name(), "migrations", "*.sql"))
		slices.Sort(files)
		prefix := rules.Prefix(owner.Name())
		left := map[string]string{}
		for _, file := range files {
			text, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			up, _, err := rules.Split(filepath.Base(file), string(text))
			if err != nil {
				t.Fatal(err)
			}
			for _, m := range createdTrigger.FindAllStringSubmatch(up, -1) {
				if !strings.HasPrefix(strings.ToLower(m[2]), prefix) {
					left[strings.ToLower(m[1]+" on "+m[2])] = file
				}
			}
			for _, m := range droppedTrigger.FindAllStringSubmatch(up, -1) {
				delete(left, strings.ToLower(m[1]+" on "+m[2]))
			}
		}
		for trigger, file := range left {
			t.Errorf("%s: makes the trigger %s, on a table that is not %s's own: let core do it and ask the provider", filepath.ToSlash(file), trigger, owner.Name())
		}
	}
}

// TestCoreKnowsNoAIProvider keeps core's own tests to the ai contract: they may not register the providers
// or reach into an AI provider. A test of what a provider sends goes in test/contracts/ai.
func TestCoreKnowsNoAIProvider(t *testing.T) {
	speaks := map[string]bool{}
	readsInference := func(dir string) bool {
		if known, seen := speaks[dir]; seen {
			return known
		}
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
			if err != nil {
				continue
			}
			for _, one := range parsed.Imports {
				if used, _ := strconv.Unquote(one.Path.Value); used == "kam/internal/contracts/points/ai" {
					speaks[dir] = true
					return true
				}
			}
		}
		speaks[dir] = false
		return false
	}
	err := filepath.WalkDir("core", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(file, "_test.go") {
			return err
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, one := range parsed.Imports {
			used, _ := strconv.Unquote(one.Path.Value)
			inner, ours := strings.CutPrefix(used, "kam/internal/")
			if !ours || !strings.HasPrefix(inner, "integrations/") {
				continue
			}
			if inner == "integrations/all" || readsInference(inner) {
				t.Errorf("%s: a test of core uses %s; test an AI provider in test/contracts/inference", filepath.ToSlash(file), used)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestCoreTestsNoVendor keeps the end-to-end tests of core apart from any vendor: they may register all
// providers, as the server does, but not reach into one.
func TestCoreTestsNoVendor(t *testing.T) {
	err := filepath.WalkDir("../test/core", func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(file, ".go") {
			return err
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, one := range parsed.Imports {
			used, _ := strconv.Unquote(one.Path.Value)
			if strings.HasPrefix(used, "kam/internal/integrations/") && used != "kam/internal/integrations/all" {
				t.Errorf("%s: a test of core uses %s; test an integration in test/integrations", filepath.ToSlash(file), used)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestProductNameInOnePlace keeps the product's name in platform/product: a string that people see says product.Name, so the
// name changes in one place. Tests, tags and generated code may write it.
func TestProductNameInOnePlace(t *testing.T) {
	err := walkGo(func(name, file string) error {
		dir := path.Dir(name)
		if strings.HasSuffix(name, "_test.go") || dir == "platform/product" || strings.HasSuffix(name, ".gen.go") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		skip := map[*ast.BasicLit]bool{}
		for _, one := range parsed.Imports {
			skip[one.Path] = true
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			if field, ok := n.(*ast.Field); ok && field.Tag != nil {
				skip[field.Tag] = true
			}
			if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING && !skip[lit] && strings.Contains(lit.Value, product.Name) {
				t.Errorf("%s: %s names the product; write product.Name instead", name, lit.Value)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestOwnQueries keeps each area's queries its own: core/<area>/queries is used only inside that area, and an
// integration's queries only inside its folder. Another area's data comes through that area's service_shared.go, and
// app's queries, on what the whole instance shares, serve all of core and the schedule. Tests and core's router, which
// names row types for the answer check, may read any.
func TestOwnQueries(t *testing.T) {
	err := walkGo(func(name, file string) error {
		if strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "integration/") || path.Dir(name) == "core" {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, one := range parsed.Imports {
			used, _ := strconv.Unquote(one.Path.Value)
			owner, ok := strings.CutSuffix(strings.TrimPrefix(used, "kam/internal/"), "/queries")
			if !ok || owner == used {
				continue
			}
			inside := name == owner || strings.HasPrefix(name, owner+"/")
			shared := owner == "core/app" && (strings.HasPrefix(name, "core/") || strings.HasPrefix(name, "app/"))
			if !inside && !shared {
				t.Errorf("%s: uses the queries of %s; call what %s offers in its service_shared.go instead", name, owner, owner)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestGeneratedNames keeps generated Go recognisable and out of git: a generated file is named *.gen.go, which the one
// rule in .gitignore covers, and git tracks none. The API description and the web app's client are generated too.
func TestGeneratedNames(t *testing.T) {
	err := walkGo(func(name, file string) error {
		head := make([]byte, 64)
		f, err := os.Open(file)
		if err != nil {
			return err
		}
		n, _ := f.Read(head)
		f.Close()
		if strings.HasPrefix(string(head[:n]), "// Code generated") && !strings.HasSuffix(name, ".gen.go") {
			t.Errorf("%s is generated, so name it *.gen.go", name)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	tracked, err := exec.Command("git", "ls-files", "--", "*.gen.go", ":(top)docs/openapi.json", ":(top)ui/packages/api/src/generated").Output()
	if err != nil {
		t.Skip("git cannot list the tracked files here")
	}
	if list := strings.TrimSpace(string(tracked)); list != "" {
		t.Errorf("generated files are in git; remove them with git rm --cached:\n%s", list)
	}
}

// vendorsInCore are the places in core that name a code-host vendor for something else than its code host: kam's own
// releases, the sign-in providers and the shapes of tokens to scrub.
var vendorsInCore = []string{
	"core/settings/handlers_releases.go",
	"core/settings/service_releases.go",
	"core/settings/routes.go",
	"core/settings/handlers_providers.go",
	"core/pilot/engine/source.go",
}

// TestCoreNamesNoCodeHost keeps the vendors of code hosts out of core: no string or name there says the kind of a
// registered code host. Core asks the registry of codehost.Families instead.
func TestCoreNamesNoCodeHost(t *testing.T) {
	all.MustRegister()
	kinds := codehost.Kinds()
	if len(kinds) == 0 {
		t.Fatal("no code host is registered")
	}
	named := func(text string) string {
		text = strings.ToLower(text)
		for _, kind := range kinds {
			if strings.Contains(text, kind) {
				return kind
			}
		}
		return ""
	}
	err := walkGo(func(name, file string) error {
		if !strings.HasPrefix(name, "core/") || strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, ".gen.go") ||
			slices.ContainsFunc(vendorsInCore, func(allowed string) bool { return strings.HasPrefix(name, allowed) }) {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		skip := map[*ast.BasicLit]bool{}
		for _, one := range parsed.Imports {
			skip[one.Path] = true
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			var text string
			switch one := n.(type) {
			case *ast.BasicLit:
				if one.Kind == token.STRING && !skip[one] {
					text = one.Value
				}
			case *ast.Ident:
				text = one.Name
			}
			if kind := named(text); kind != "" {
				t.Errorf("%s: %s names the code host %s; ask the registry of codehost.Families instead", name, text, kind)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestCoreNamesNoChatService keeps the chat services out of core, which knows them only through contracts/points/externalconversation: no
// name there, nor a string outside a test, says the kind of a registered chat service, and no query does outside its
// comments. A test may still write one in a sample message. The migrations keep the history as it was.
func TestCoreNamesNoChatService(t *testing.T) {
	all.MustRegister()
	var kinds []string
	for _, family := range externalconversation.Families.All() {
		kinds = append(kinds, family.Kind)
	}
	coreNamesNone(t, "chat service", "externalconversation.Families", kinds, nil)
}

// importersInCore are the places in core that name an importer's tracker for something else than its import: a vendor
// of code hosts (vendorsInCore), and CSV as the format of backups and a kind of text file.
var importersInCore = append(slices.Clone(vendorsInCore), "core/backups/", "core/pilot/engine/sources.go")

// TestCoreNamesNoImporter keeps the importers out of core, which knows them only through contracts/points/importer, by the
// rules of TestCoreNamesNoChatService: neither their kinds nor the names of their trackers.
func TestCoreNamesNoImporter(t *testing.T) {
	all.MustRegister()
	var words []string
	for _, one := range importer.Importers.All() {
		words = append(words, one.Kind, strings.ToLower(one.Impl.Name))
	}
	coreNamesNone(t, "importer", "importer.Importers", words, importersInCore)
}

// coreNamesNone fails when a name in core, a string outside a test or a query outside its comments says one of the
// kinds of a point, outside the files and folders allowed. The migrations keep the history as it was.
func coreNamesNone(t *testing.T, what, registry string, kinds, allowed []string) {
	t.Helper()
	if len(kinds) == 0 {
		t.Fatalf("no %s is registered", what)
	}
	named := func(text string) string {
		text = strings.ToLower(text)
		for _, kind := range kinds {
			if strings.Contains(text, kind) {
				return kind
			}
		}
		return ""
	}
	err := filepath.WalkDir("core", func(file string, entry fs.DirEntry, err error) error {
		name := filepath.ToSlash(file)
		if err != nil || entry.IsDir() || strings.HasPrefix(name, "core/migrations/") || strings.HasSuffix(name, ".gen.go") ||
			slices.ContainsFunc(allowed, func(place string) bool { return strings.HasPrefix(name, place) }) {
			return err
		}
		switch {
		case strings.HasSuffix(name, ".sql"):
			text, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			for i, line := range strings.Split(string(text), "\n") {
				code, _, _ := strings.Cut(line, "--")
				if kind := named(code); kind != "" {
					t.Errorf("%s:%d names the %s %s", name, i+1, what, kind)
				}
			}
		case strings.HasSuffix(name, ".go"):
			parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			test := strings.HasSuffix(name, "_test.go")
			skip := map[*ast.BasicLit]bool{}
			for _, one := range parsed.Imports {
				skip[one.Path] = true
			}
			ast.Inspect(parsed, func(n ast.Node) bool {
				var text string
				switch one := n.(type) {
				case *ast.BasicLit:
					if one.Kind == token.STRING && !test && !skip[one] {
						text = one.Value
					}
				case *ast.Ident:
					text = one.Name
				}
				if kind := named(text); kind != "" {
					t.Errorf("%s: %s names the %s %s; ask the registry of %s instead", name, text, what, kind, registry)
				}
				return true
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// aiBlockNames are names of the message formats of AI providers. Core and the contracts speak kam's own blocks, which
// each provider maps to its API.
var aiBlockNames = []string{"tool_use", "tool_result", "tool_use_id", "is_error", "server_tool_use", "web_search_tool_result",
	"web_fetch_tool_result", "web_fetch_result", "redacted_thinking", "function_call", "function_call_output", "web_search_call", "srvtoolu_"}

// TestCoreNamesNoAIBlock keeps the formats of AI providers out of core and the contracts, tests included: a string there
// may not name one of their blocks or fields.
func TestCoreNamesNoAIBlock(t *testing.T) {
	err := walkGo(func(name, file string) error {
		if !strings.HasPrefix(name, "core/") && !strings.HasPrefix(name, "contracts/") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(parsed, func(n ast.Node) bool {
			if one, ok := n.(*ast.BasicLit); ok && one.Kind == token.STRING {
				for _, block := range aiBlockNames {
					if strings.Contains(one.Value, block) {
						t.Errorf("%s: %s names the block %s of an AI provider; use kam's blocks of contracts/points/ai", name, one.Value, block)
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
