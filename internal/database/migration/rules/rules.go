// Package rules says what a migration file of kam must look like and which names it may use. The combine step
// (go generate ./internal/database/migrations), the runner and the tests all check with it.
package rules

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"kam/internal/platform/product"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const Core = "core"

var fileName = regexp.MustCompile(`^(\d{4})_([a-z0-9]+(?:_[a-z0-9]+)*)\.sql$`)

func Number(name string) (int, error) {
	m := fileName.FindStringSubmatch(name)
	if m == nil {
		return 0, fmt.Errorf("%s: a migration is named NNNN_<words>.sql, in lowercase", name)
	}
	return strconv.Atoi(m[1])
}

func Numbered(names []string) error {
	for i, name := range names {
		n, err := Number(name)
		if err != nil {
			return err
		}
		if n != i+1 {
			return fmt.Errorf("%s: expected number %04d; the numbers of one owner have no gaps", name, i+1)
		}
	}
	return nil
}

var (
	needsLine = regexp.MustCompile(`(?m)^-- needs: (.*)$`)
	withNeeds = regexp.MustCompile(`(?m)^-- needs: .*\n`)
)

// Needs reads which migration of core an integration's migration runs after, from its line -- needs:
// core/NNNN_<words>, before -- migrate: up. It answers the core file's name, such as 0001_core_tables.sql. The full name
// is written, so that a number that came to mean another file fails instead of pointing at it.
func Needs(name, text string) (string, error) {
	head, _, _ := strings.Cut(strings.ReplaceAll(text, "\r\n", "\n"), "\n-- migrate: up\n")
	all := needsLine.FindAllStringSubmatch(head, -1)
	if len(all) != 1 {
		return "", fmt.Errorf("%s: says once, before -- migrate: up, which migration of core it runs after: -- needs: core/NNNN_<words>", name)
	}
	owner, file, ok := strings.Cut(strings.TrimSpace(all[0][1]), "/")
	if !ok || owner != Core {
		return "", fmt.Errorf("%s: -- needs: names a migration of core, as core/NNNN_<words>", name)
	}
	if _, err := Number(file + ".sql"); err != nil {
		return "", fmt.Errorf("%s: -- needs: core/%s is not the name of a migration", name, file)
	}
	return file + ".sql", nil
}

// Checksum is what a migration is known by once it ran: its text, CRLF made LF, without its line -- needs:, which
// may be written after the fact.
func Checksum(text string) string {
	sum := sha256.Sum256([]byte(withNeeds.ReplaceAllString(strings.ReplaceAll(text, "\r\n", "\n"), "")))
	return hex.EncodeToString(sum[:])
}

func Split(name, text string) (up, down string, err error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(text, "-- description: ") {
		return "", "", fmt.Errorf("%s: starts with -- description: what changes, in a few words", name)
	}
	_, after, ok := strings.Cut(text, "\n-- migrate: up\n")
	up, down, complete := strings.Cut(after, "\n-- migrate: down\n")
	if !ok || !complete || strings.TrimSpace(up) == "" || strings.TrimSpace(down) == "" {
		return "", "", fmt.Errorf("%s: needs a way up after -- migrate: up and a way down after -- migrate: down", name)
	}
	return up, down, nil
}

// Prefix is what every name an integration makes starts with: its kind, which is its folder's name, and _, such as
// slack_ for internal/integrations/slack.
func Prefix(owner string) string { return owner + "_" }

var (
	// bodies are the bodies of functions and DO blocks, which may name anything at run time.
	bodies = regexp.MustCompile(`(?s)\$([a-z_]*)\$.*?\$([a-z_]*)\$`)
	// named finds the names a statement makes, changes or removes, with the table a trigger or an index is on.
	named      = regexp.MustCompile(`(?i)\b(create(?:\s+or\s+replace)?(?:\s+unique)?|alter|drop)\s+(table|index|view|materialized\s+view|sequence|type|function|trigger|domain)\s+(?:if\s+(?:not\s+)?exists\s+)?(?:only\s+)?"?([a-z0-9_]+)"?`)
	constraint = regexp.MustCompile(`(?i)\bconstraint\s+"?([a-z0-9_]+)"?`)
	written    = regexp.MustCompile(`(?i)\b(?:insert\s+into|delete\s+from|truncate(?:\s+table)?|update)\s+(?:only\s+)?"?([a-z0-9_]+)"?(?:\s+set\b|\s|\(|;|$)`)
	comments   = regexp.MustCompile(`--[^\n]*`)
)

func plain(sql string) string {
	return bodies.ReplaceAllString(comments.ReplaceAllString(sql, ""), "$$$$")
}

// Names lists the names that the SQL makes, changes or removes, outside of function bodies.
func Names(sql string) []string {
	sql = plain(sql)
	var out []string
	for _, m := range named.FindAllStringSubmatch(sql, -1) {
		out = append(out, strings.ToLower(m[3]))
	}
	for _, m := range constraint.FindAllStringSubmatch(sql, -1) {
		out = append(out, strings.ToLower(m[1]))
	}
	return out
}

// Shared are the tables of core that an integration's migration may write in a plain statement, for rows of its own:
// a notification channel with its places and default rules, which its way down removes with what waits in it, and the
// conversations of a conversation service linked to work items with their posts, which a migration moved from the
// integration's own tables. Everything else an integration changes in core's tables goes through core's contracts.
// notification_providers and notification_places are notification_channels and notification_channel_settings since
// core 0064, under the names the applied migrations use.
var Shared = []string{"notification_providers", "notification_places", "notification_rules", "notification_deliveries",
	"external_conversation_objects", "item_external_conversation_links", "external_conversation_posts"}

// Writes lists the tables that the SQL writes outside of function bodies.
func Writes(sql string) []string {
	var out []string
	for _, m := range written.FindAllStringSubmatch(plain(sql), -1) {
		if strings.HasPrefix(strings.ToLower(m[0]), "update") && !strings.HasSuffix(strings.ToLower(m[0]), "set") {
			continue // AFTER UPDATE ON a table: a trigger, not a write
		}
		out = append(out, strings.ToLower(m[1]))
	}
	return out
}

// CheckProvider checks the SQL of an integration's migration: everything it makes, changes, removes or writes carries
// its prefix. A trigger may be on a table of core's, as long as the trigger carries the prefix.
func CheckProvider(owner, name, sql string) error {
	prefix := Prefix(owner)
	text := plain(sql)
	for _, n := range Names(sql) {
		if !strings.HasPrefix(n, prefix) {
			return fmt.Errorf("%s/%s: %s does not start with %s, the prefix of %s", owner, name, n, prefix, owner)
		}
	}
	for _, t := range Writes(text) {
		if !strings.HasPrefix(t, prefix) && !slices.Contains(Shared, t) {
			return fmt.Errorf("%s/%s: writes to %s, which is not its own (%s…)", owner, name, t, prefix)
		}
	}
	return nil
}

var (
	// madeFunction finds a function that SQL makes, with its body.
	madeFunction = regexp.MustCompile(`(?is)\bcreate(?:\s+or\s+replace)?\s+function\s+"?([a-z0-9_]+)"?.*?\$([a-z_]*)\$(.*?)\$([a-z_]*)\$`)
	// droppedFunctions finds the list of functions that a DROP FUNCTION removes, and calledName each name in it.
	droppedFunctions = regexp.MustCompile(`(?is)\bdrop\s+function\s+(?:if\s+exists\s+)?([^;]*)`)
	calledName       = regexp.MustCompile(`(?i)"?([a-z0-9_]+)"?\s*\(`)
)

// CheckFunctions checks the ways up of an integration's migrations, in their order: no function that they leave in
// place writes a table without the integration's prefix. The integration asks core through its contracts instead, in
// the same transaction. A function that a later migration drops passes, so earlier migrations stay as they were applied.
func CheckFunctions(owner string, ups []string) error {
	prefix := Prefix(owner)
	live := map[string][]string{}
	for _, up := range ups {
		type change struct {
			at      int
			name    string
			made    bool
			written []string
		}
		var changes []change
		text := comments.ReplaceAllString(up, "")
		for _, m := range madeFunction.FindAllStringSubmatchIndex(text, -1) {
			name, body := strings.ToLower(text[m[2]:m[3]]), text[m[6]:m[7]]
			var core []string
			for _, w := range written.FindAllStringSubmatch(body, -1) {
				if t := strings.ToLower(w[1]); !strings.HasPrefix(t, prefix) && t != "set" {
					core = append(core, t)
				}
			}
			changes = append(changes, change{at: m[0], name: name, made: true, written: core})
		}
		for _, m := range droppedFunctions.FindAllStringSubmatchIndex(plain(text), -1) {
			for _, n := range calledName.FindAllStringSubmatch(plain(text)[m[2]:m[3]], -1) {
				changes = append(changes, change{at: m[0], name: strings.ToLower(n[1])})
			}
		}
		slices.SortStableFunc(changes, func(a, b change) int { return a.at - b.at })
		for _, c := range changes {
			if c.made && len(c.written) > 0 {
				live[c.name] = c.written
			} else {
				delete(live, c.name)
			}
		}
	}
	names := slices.Sorted(maps.Keys(live))
	if len(names) > 0 {
		return fmt.Errorf("%s: function %s writes %s, a table of core's: ask core through its contract in the same transaction instead",
			owner, names[0], strings.Join(live[names[0]], ", "))
	}
	return nil
}

// Product is a prefix no name of core's may have: the product's name may change, so the database never carries it.
const Product = product.Name + "_"

// CheckCore checks a migration of core: it names nothing after the product, nor as if it were an integration's.
func CheckCore(name, sql string, providers []string) error {
	for _, n := range Names(sql) {
		if strings.HasPrefix(n, Product) {
			return fmt.Errorf("core/%s: %s carries the product's name: give it a plain one", name, n)
		}
		for _, owner := range providers {
			if strings.HasPrefix(n, Prefix(owner)) {
				return fmt.Errorf("core/%s: %s starts with %s, the prefix of %s", name, n, Prefix(owner), owner)
			}
		}
	}
	return nil
}

var (
	// tableUse finds a name after a word that takes a table. A name followed by ( is a function, such as unnest.
	tableUse = regexp.MustCompile(`(?i)\b(?:from|join|into|update|using)\s+([a-z_][a-z0-9_]*)\b\s*(\()?`)
	// cteName finds the names that a query gives its own parts: WITH name AS ( or , name AS (.
	cteName = regexp.MustCompile(`(?i)(?:\bwith|,)\s*([a-z_][a-z0-9_]*)\s+as\s*\(`)
	// locking is FOR UPDATE [OF a] and DO UPDATE SET, which name no table.
	locking = regexp.MustCompile(`(?i)\bfor\s+update(\s+of\s+[a-z_]+)?|\bdo\s+update`)
)

// QueryTables lists the tables that the sqlc queries of a file read or write, each as "<query>: <table>". Functions
// and the parts a query names itself are left out.
func QueryTables(sql string) []string {
	var uses []string
	for _, query := range strings.Split(sql, "-- name: ")[1:] {
		name, _, _ := strings.Cut(query, " ")
		var lines []string
		for line := range strings.SplitSeq(query, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "--") {
				lines = append(lines, line)
			}
		}
		body := locking.ReplaceAllString(strings.Join(lines, "\n"), "")
		own := map[string]bool{}
		for _, match := range cteName.FindAllStringSubmatch(body, -1) {
			own[strings.ToLower(match[1])] = true
		}
		for _, match := range tableUse.FindAllStringSubmatch(body, -1) {
			if table := strings.ToLower(match[1]); match[2] == "" && !own[table] {
				uses = append(uses, name+": "+table)
			}
		}
	}
	return uses
}
