import type { JSONContent, MarkdownParseHelpers, MarkdownToken } from "@tiptap/core"
import type { Lexer } from "marked"
import { filledItems } from "../filledItems"
import { marked } from "./marked"
import { handlers, type Mark, type Parsed } from "./nodes"
import { decodeEntities, marksEqual } from "./text"

// Reads stored Markdown into the editor's document without loading the editor, so that showing a text stays light.
// It reads as the editor does: the same tokenizers, in the same order, and the same rules for each token.

const isMark = (result: Parsed): result is Mark =>
    !!result && typeof result === "object" && "mark" in result
const normal = (result: Parsed) => (!result ? null : isMark(result) ? result.content : result)
const list = (result: Parsed): JSONContent[] => {
    const one = normal(result)
    return !one ? [] : Array.isArray(one) ? one : [one]
}

const taskLine = /^(\s*)[-+*]\s+\[([ xX])\]\s+/
const blankLines = /\n[^\S\n]*(?:\n[^\S\n]*)+$/

class Reader {
    constructor(private lexer: Lexer) {}

    helpers: Required<MarkdownParseHelpers> = {
        parseInline: (tokens) => this.inline(tokens),
        tokenizeInline: (src) => this.lexer.inlineTokens(src) as MarkdownToken[],
        parseChildren: (tokens) => this.blocks(tokens),
        parseBlockChildren: (tokens) => this.blocks(tokens, true),
        createTextNode: (text, marks) => ({ type: "text", text, marks: marks || undefined }),
        createNode: (type, attrs, content) => {
            const node: JSONContent = {
                type,
                attrs: attrs || undefined,
                content: content || undefined,
            }
            if (!attrs || !Object.keys(attrs).length) delete node.attrs
            return node
        },
        applyMark: (mark, content, attrs) => ({
            mark,
            content,
            attrs: attrs && Object.keys(attrs).length ? attrs : undefined,
        }),
    }

    blocks(tokens: MarkdownToken[], emptyLines = false): JSONContent[] {
        const all = emptyLines
            ? tokens.flatMap((token, i) => {
                  if (token.type === "space" || tokens[i + 1]?.type === "space") return [token]
                  const trailing = (token.raw || "").match(blankLines)
                  if (!trailing) return [token]
                  const raw = (token.raw || "").slice(0, -trailing[0].length)
                  return [
                      { ...token, raw },
                      { type: "space", raw: trailing[0] },
                  ]
              })
            : tokens
        const filled = all.flatMap((token, i) => (token.type !== "space" ? [i] : []))
        const [first, last] = [filled[0] ?? Infinity, filled.at(-1) ?? -1]
        return all.flatMap((token, i) => {
            if (emptyLines && token.type === "space") {
                const count = ((token.raw || "").replace(/\r\n/g, "\n").match(/\n\n/g) || []).length
                if (!count) return []
                const between = first < i && last > i
                const paragraphs = Math.max(count - (between ? 1 : 0), 0)
                return Array.from({ length: paragraphs }, () => ({
                    type: "paragraph",
                    content: [],
                }))
            }
            return list(this.block(token, emptyLines))
        })
    }

    block(token: MarkdownToken, emptyLines = false): Parsed {
        if (!token.type) return null
        if (token.type === "list") return this.list(token)
        return this.handled(token) ?? this.fallback(token, emptyLines)
    }

    handled(token: MarkdownToken) {
        for (const handler of handlers[token.type!] ?? []) {
            const result = normal(handler(token, this.helpers))
            if (result && (!Array.isArray(result) || result.length)) return result
        }
    }

    /** A list of both checklist items and others becomes one list of each kind after the other. */
    list(token: MarkdownToken): Parsed {
        const items = token.items ?? []
        const tasks = items.map((item) => taskLine.exec(item.raw || item.text || ""))
        if (!items.length || tasks.every(Boolean) || !tasks.some(Boolean))
            return this.handled(token) ?? this.fallback(token)
        const groups: { type: string; items: MarkdownToken[] }[] = []
        items.forEach((item, i) => {
            const task = tasks[i]
            const type = task ? "taskList" : "list"
            if (task) item = this.taskItem(item, task)
            if (groups.at(-1)?.type === type) groups.at(-1)!.items.push(item)
            else groups.push({ type, items: [item] })
        })
        const results = groups.flatMap((group) => list(this.block({ ...token, ...group })))
        return results.length ? results : null
    }

    taskItem(item: MarkdownToken, task: RegExpExecArray): MarkdownToken {
        const lines = (item.raw || item.text || "").split("\n")
        const main = /^\s*[-+*]\s+\[([ xX])\]\s+(.*)$/.exec(lines[0])?.[2] ?? ""
        let nestedTokens: MarkdownToken[] = []
        const filled = lines.slice(1).filter((line) => line.trim())
        if (filled.length) {
            const least = Math.min(...filled.map((line) => line.length - line.trimStart().length))
            const nested = lines
                .slice(1)
                .map((line) => (line.trim() ? line.slice(least) : ""))
                .join("\n")
                .trim()
            if (nested) nestedTokens = marked.lexer(nested + "\n") as MarkdownToken[]
        }
        return {
            type: "taskItem",
            raw: "",
            mainContent: main,
            indentLevel: task[1].length,
            checked: task[2].toLowerCase() === "x",
            text: main,
            tokens: this.helpers.tokenizeInline(main),
            nestedTokens,
        }
    }

    fallback(token: MarkdownToken, emptyLines = false): Parsed {
        switch (token.type) {
            case "paragraph":
                return { type: "paragraph", content: this.inline(token.tokens ?? []) }
            case "heading":
                return {
                    type: "heading",
                    attrs: { level: token.depth || 1 },
                    content: this.inline(token.tokens ?? []),
                }
            case "text":
                return { type: "text", text: decodeEntities(token.text || "") }
            case "escape":
                return { type: "text", text: token.text || "" }
            case "space":
                return null
            default:
                return token.tokens ? this.blocks(token.tokens, emptyLines) : null
        }
    }

    inline(tokens: MarkdownToken[]): JSONContent[] {
        const result: JSONContent[] = []
        for (const token of tokens) {
            if (token.type === "text")
                result.push({ type: "text", text: decodeEntities(token.text || "") })
            else if (token.type === "escape") result.push({ type: "text", text: token.text || "" })
            else if (token.type) {
                const handler = handlers[token.type]?.[0]
                if (handler) {
                    const parsed = handler(token, this.helpers)
                    if (isMark(parsed))
                        result.push(...this.marked(parsed.mark, parsed.content, parsed.attrs))
                    else result.push(...list(parsed))
                } else if (token.tokens) result.push(...this.inline(token.tokens))
            }
        }
        for (let i = result.length - 1; i > 0; i -= 1) {
            const [before, here] = [result[i - 1], result[i]]
            if (
                here.type === "text" &&
                before.type === "text" &&
                marksEqual(here.marks ?? [], before.marks ?? [])
            ) {
                before.text = (before.text || "") + (here.text || "")
                result.splice(i, 1)
            }
        }
        return result
    }

    marked(type: string, content: JSONContent[], attrs?: Record<string, unknown>): JSONContent[] {
        return content.map((node) =>
            node.type === "text"
                ? { ...node, marks: [...(node.marks || []), attrs ? { type, attrs } : { type }] }
                : {
                      ...node,
                      content: node.content ? this.marked(type, node.content, attrs) : undefined,
                  },
        )
    }
}

/** The editor's document for a Markdown text. */
export function readMarkdown(text: string): JSONContent {
    const lexer = new marked.Lexer(marked.defaults)
    const tokens = lexer.lex(text) as MarkdownToken[]
    return { type: "doc", content: new Reader(lexer).blocks(tokens, true) }
}

/** What a stored text shows, as a document; a text that cannot be read shows as it is. */
export function parseMarkdown(text: string): JSONContent {
    try {
        return filledItems(readMarkdown(text))
    } catch {
        return {
            type: "doc",
            content: [{ type: "paragraph", content: text ? [{ type: "text", text }] : [] }],
        }
    }
}
