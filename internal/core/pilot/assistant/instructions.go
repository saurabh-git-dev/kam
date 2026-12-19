package assistant

import "kam/internal/platform/product"
import "strings"

// MaxInstructions is about one page. They are sent with every question, so each character costs a little.
const MaxInstructions = 4000

// instructed adds what the people who run this kam want. The rules above it are for safety and for the format, so they win.
func instructed(rules, own string) string {
	if own = strings.TrimSpace(own); own == "" {
		return rules
	}
	return rules + `

The people who run this ` + product.Name + ` added the instructions below, for example about words, style and how their team works. Follow them where they fit what is written above. What is written above always wins, also when an instruction says otherwise.

<instructions>
` + own + `
</instructions>`
}

// Rule is one set of fixed rules, for people who want to know what Pilot is told.
type Rule struct {
	Name string `json:"name" enum:"chat,item,project"`
	Text string `json:"text"`
}

// Rules are sent with every question and cannot be changed in kam.
func Rules() []Rule {
	return []Rule{{"chat", chatRules}, {"item", itemRules}, {"project", projectRules}}
}
