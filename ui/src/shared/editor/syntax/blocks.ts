import type {
    JSONContent,
    MarkdownParseHelpers,
    MarkdownToken,
    MarkdownTokenizer,
} from "@tiptap/core"
import { firstMatch } from "../blocks/find"
import { blockFormula } from "./inline"

/** How kam's own blocks are read: by the editor and by the reader that shows text without it. */
export type BlockSyntax = {
    tokenizer: MarkdownTokenizer
    parse: (token: MarkdownToken, helpers: MarkdownParseHelpers) => JSONContent
}

const children = (token: MarkdownToken, helpers: MarkdownParseHelpers) => {
    const content = (helpers.parseBlockChildren ?? helpers.parseChildren)(token.tokens ?? [])
    return content.length ? content : [{ type: "paragraph" }]
}

export const formulaBlockSyntax: BlockSyntax = {
    tokenizer: {
        name: "formulaBlock",
        level: "block",
        start: (src) => firstMatch(src, /(?<=^|\n) {0,3}\$\$/g, blockFormula, true),
        tokenize: (src) => {
            const match = blockFormula.exec(src)
            return match ? { type: "formulaBlock", raw: match[0], tex: match[1] } : undefined
        },
    },
    parse: (token) => ({ type: "formulaBlock", attrs: { tex: token.tex } }),
}

export const calloutNames: Record<string, string> = {
    note: "Note",
    tip: "Tip",
    important: "Important",
    warning: "Warning",
    caution: "Caution",
}
const first = /^ {0,3}> ?\[!(note|tip|important|warning|caution)\][ \t]*(?=\n|$)/i
/** A highlighted note, written the way GitHub does: > [!NOTE] */
export const calloutSyntax: BlockSyntax = {
    tokenizer: {
        name: "callout",
        level: "block",
        start: (src) => firstMatch(src, /(?<=^|\n) {0,3}> ?\[!/g, first, true),
        tokenize: (src, _, lexer) => {
            const head = first.exec(src)
            if (!head) return
            const rest = /^(?:\n {0,3}>[^\n]*)*/.exec(src.slice(head[0].length))![0]
            const end = src[head[0].length + rest.length] === "\n" ? "\n" : ""
            return {
                type: "callout",
                raw: head[0] + rest + end,
                kind: head[1].toLowerCase(),
                tokens: lexer.blockTokens(rest.slice(1).replace(/^ {0,3}> ?/gm, "")),
            }
        },
    },
    parse: (token, helpers) => ({
        type: "callout",
        attrs: { kind: token.kind },
        content: children(token, helpers),
    }),
}

const signs: Record<string, string> = { amp: "&", lt: "<", gt: ">", quot: '"', "#39": "'" }
const head =
    /^ {0,3}<details( open)?>[ \t]*\n?(?:[ \t]*<summary>([^\n]*?)<\/summary>)?[ \t]*(?=\n|$)/i

/** Reads one section up to its own end, past sections and code inside it. */
function readFold(src: string) {
    const found = head.exec(src)
    if (!found || !src.includes("</details>")) return
    let depth = 1
    let fence = ""
    let at = found[0].length + 1
    while (at < src.length) {
        const next = src.indexOf("\n", at)
        const stop = next < 0 ? src.length : next
        const line = src.slice(at, stop)
        const mark = /^ {0,3}(`{3,}|~{3,})/.exec(line)?.[1]
        if (fence) {
            if (mark?.startsWith(fence) && line.trim() === mark) fence = ""
        } else if (mark) fence = mark
        else if (/^ {0,3}<details( open)?>/i.test(line)) {
            // Many sections that never end would otherwise be read to the end of the page, each of them.
            if (++depth > 20) return
        } else if (/^ {0,3}<\/details>[ \t]*$/.test(line) && !--depth)
            return {
                raw: src.slice(0, next < 0 ? stop : stop + 1),
                open: !!found[1],
                title: (found[2] ?? "")
                    .replace(/&(amp|lt|gt|quot|#39);/g, (_, name) => signs[name])
                    .trim(),
                // Empty lines at both ends would become empty paragraphs.
                body: src.slice(found[0].length + 1, at).replace(/^(?:[ \t]*\n)+|\s+$/g, ""),
            }
        at = stop + 1
    }
}

/** A section that opens and closes, written as HTML's <details>. */
export const foldSyntax: BlockSyntax = {
    tokenizer: {
        name: "fold",
        level: "block",
        start: (src) => firstMatch(src, /(?<=^|\n) {0,3}<details/gi, readFold, true),
        tokenize: (src, _, lexer) => {
            const found = readFold(src)
            if (!found) return
            const { raw, open, title, body } = found
            return { type: "fold", raw, open, title, tokens: lexer.blockTokens(body) }
        },
    },
    parse: (token, helpers) => ({
        type: "fold",
        attrs: { open: token.open },
        content: [
            {
                type: "foldTitle",
                content: token.title ? [{ type: "text", text: token.title }] : [],
            },
            ...children(token, helpers),
        ],
    }),
}
