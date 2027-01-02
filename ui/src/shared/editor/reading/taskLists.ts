import type { MarkdownToken, MarkdownTokenizer } from "@tiptap/core"

// Read as the editor's checklists and tables read them, so a text shows the same with and without the editor.

export type TokenizerLexer = {
    inlineTokens(src: string): MarkdownToken[]
    blockTokens(src: string): MarkdownToken[]
    isParagraphContinuation?(line: string): boolean
}

function dedent(line: string, size: number) {
    return line.replace(/^[ \t]*/, (space) => {
        let columns = 0
        for (const sign of space) columns += sign === "\t" ? 4 - (columns % 4) : 1
        return " ".repeat(Math.max(0, columns - size))
    })
}

const indentOf = (line: string) => /^(\s*)/.exec(line)?.[1].length ?? 0
const task = /^(\s*)([-+*])\s+\[([ xX])\]\s+(.*)$/

/** The items of a checklist at the start of `src`, each with what is indented below it. */
function readItems(src: string, lexer: TokenizerLexer) {
    const lines = src.split("\n")
    const items: MarkdownToken[] = []
    let raw = ""
    let at = 0
    while (at < lines.length) {
        const match = task.exec(lines[at])
        if (!match) {
            if (items.length) break
            if (lines[at].trim() !== "") return
            raw += lines[at++] + "\n"
            continue
        }
        const indent = match[1].length
        let main = match[4]
        raw += lines[at++] + "\n"
        const below: string[] = []
        while (at < lines.length) {
            const next = lines[at]
            if (next.trim() === "") {
                const filled = lines.slice(at + 1).find((line) => line.trim() !== "")
                if (filled === undefined || indentOf(filled) <= indent) break
            } else if (indentOf(next) <= indent) break
            below.push(next)
            raw += next + "\n"
            at += 1
        }
        let nested: MarkdownToken[] | undefined
        if (below.length) {
            const rest = below.map((line) => dedent(line, indent + 2))
            const continues =
                lexer.isParagraphContinuation ??
                ((line: string) => {
                    const source = "text\n" + line + "\n"
                    const first = lexer.blockTokens(source)[0]
                    return (
                        (first?.type === "paragraph" || first?.type === "text") &&
                        first.raw === source
                    )
                })
            let count = 0
            for (const line of rest) {
                if (!line.trim() || !continues(line)) break
                count += 1
            }
            main = [main, ...rest.slice(0, count).map((line) => line.trimStart())].join("\n")
            const inner = rest.slice(count).join("\n")
            if (inner.trim()) nested = nestedTasks(inner, lexer)
        }
        items.push({
            type: "taskItem",
            raw: "",
            mainContent: main,
            indentLevel: indent,
            checked: match[3].toLowerCase() === "x",
            text: main,
            tokens: lexer.inlineTokens(main),
            nestedTokens: nested,
        })
    }
    if (items.length) return { items, raw: raw.slice(0, src.length) }
}

function nestedTasks(content: string, lexer: TokenizerLexer): MarkdownToken[] {
    const found = readItems(content, lexer)
    if (!found) return lexer.blockTokens(content)
    const list = { type: "taskList", raw: found.raw, items: found.items }
    const rest = content.slice(found.raw.length)
    return rest.trim() ? [list, ...lexer.blockTokens(rest)] : [list]
}

export const taskListTokenizer: MarkdownTokenizer = {
    name: "taskList",
    level: "block",
    start: (src) => /^\s*[-+*]\s+\[([ xX])\]\s+/.exec(src)?.index ?? -1,
    tokenize: (src, _, lexer) => {
        const found = readItems(src, lexer)
        return found && { type: "taskList", raw: found.raw, items: found.items }
    },
}

/** Pipes inside code in a table row belong to the code. */
function escapeCodePipes(line: string) {
    let out = ""
    let at = 0
    while (at < line.length) {
        if (line[at] === "\\" && at + 1 < line.length) {
            out += line[at] + line[at + 1]
            at += 2
            continue
        }
        if (line[at] !== "`") {
            out += line[at++]
            continue
        }
        let run = 0
        while (line[at + run] === "`") run += 1
        let end = at + run
        let closed = false
        while (end < line.length) {
            if (line[end] !== "`") {
                end += 1
                continue
            }
            let close = 0
            while (line[end + close] === "`") close += 1
            if (close === run) {
                const code = line
                    .slice(at + run, end)
                    .replace(/\\\||\|/g, (sign) => (sign === "|" ? "\\|" : sign))
                out += line.slice(at, at + run) + code + line.slice(end, end + run)
                at = end + run
                closed = true
                break
            }
            end += close
        }
        if (!closed) {
            out += line.slice(at, at + run)
            at += run
        }
    }
    return out
}

const separator = /^[ \t|:]*-[ \t|:-]*$/
export const tableTokenizer: MarkdownTokenizer = {
    name: "table",
    level: "block",
    start: (src) => {
        const lines = src.split("\n")
        if (lines.length < 2 || !separator.test(lines[1]) || !lines[1].includes("|")) return -1
        return lines[0].includes("|") ? 0 : -1
    },
    tokenize: (src, _, lexer) => {
        const blank = src.indexOf("\n\n")
        const candidate = blank >= 0 ? src.slice(0, blank) : src
        const lines = candidate.split("\n")
        if (lines.length < 2 || !separator.test(lines[1]) || !lines[1].includes("|")) return
        const escaped = lines
            .map((line) =>
                line.includes("|") && line.includes("`") ? escapeCodePipes(line) : line,
            )
            .join("\n")
        if (escaped === candidate) return
        const table = lexer.blockTokens(escaped)[0]
        if (table?.type !== "table" || !table.raw) return
        const count = table.raw.split("\n").length
        return { ...table, raw: src.split("\n").slice(0, count).join("\n") }
    },
}
