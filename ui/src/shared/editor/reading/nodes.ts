import type { JSONContent, MarkdownParseHelpers, MarkdownToken } from "@tiptap/core"
import { formulaBlockSyntax, calloutSyntax, foldSyntax } from "../syntax/blocks"
import { formulaSyntax, itemReferenceSyntax, mentionSyntax, textFileSyntax } from "../syntax/inline"

// What each token of the editor's schema becomes, as its extensions read it.

export type Mark = ReturnType<MarkdownParseHelpers["applyMark"]>
export type Parsed = JSONContent | JSONContent[] | Mark | null | undefined
type Handler = (token: MarkdownToken, helpers: Required<MarkdownParseHelpers>) => Parsed

const empty = "&nbsp;"
const nbsp = "\u00A0"
const blank = (text?: string) => text === empty || text === nbsp
const listItemTypes = new Set(["paragraph", "list", "blockquote", "code"])

function paragraph(token: MarkdownToken, h: Required<MarkdownParseHelpers>) {
    const tokens = token.tokens ?? []
    if (tokens.length === 1 && tokens[0].type === "image") return h.parseChildren([tokens[0]])
    const content = h.parseInline(tokens)
    if (
        tokens.length === 1 &&
        tokens[0].type === "text" &&
        (blank(tokens[0].raw) || blank(tokens[0].text)) &&
        content.length === 1 &&
        content[0].type === "text" &&
        blank(content[0].text)
    )
        return h.createNode("paragraph", undefined, [])
    return h.createNode("paragraph", undefined, content)
}

/** The editor's list item: text first, then blocks. */
function listItem(token: MarkdownToken, h: Required<MarkdownParseHelpers>): Parsed {
    if (token.type !== "list_item") return []
    let content: JSONContent[] = []
    const tokens = token.tokens ?? []
    if (tokens.length) {
        const [first, ...rest] = tokens
        const sameLine =
            token.text &&
            tokens.length === 1 &&
            first.type === "list" &&
            first.ordered &&
            first.raw === token.text
        if (sameLine)
            return {
                type: "listItem",
                content: [
                    { type: "paragraph", content: h.parseInline(h.tokenizeInline(token.text!)) },
                ],
            }
        if (first.type === "heading")
            return {
                type: "listItem",
                content: [
                    { type: "paragraph", content: h.parseInline(first.tokens ?? []) },
                    ...(rest.length ? h.parseBlockChildren(rest) : []),
                ],
            }
        if (tokens.some((one) => one.type === "paragraph")) content = h.parseBlockChildren(tokens)
        else if (first.type === "text" && first.tokens?.length) {
            content = [{ type: "paragraph", content: h.parseInline(first.tokens) }]
            if (tokens.length > 1) content.push(...h.parseBlockChildren(tokens.slice(1)))
        } else content = h.parseBlockChildren(tokens)
    }
    if (!content.length) content = [{ type: "paragraph", content: [] }]
    if (content[0].type !== "paragraph") content = [{ type: "paragraph", content: [] }, ...content]
    return { type: "listItem", content }
}

function orderedItems(items: MarkdownToken[], h: Required<MarkdownParseHelpers>) {
    return items.map((item) => {
        if (item.type !== "list_item") return h.parseChildren([item])[0]
        const content: JSONContent[] = []
        for (const one of item.tokens ?? []) {
            if (listItemTypes.has(one.type ?? "")) content.push(...h.parseChildren([one]))
            else if (one.type === "text" && one.tokens)
                content.push({ type: "paragraph", content: h.parseChildren([one]) })
            else content.push(...h.parseChildren([one]))
        }
        return { type: "listItem", content }
    })
}

const align = (value: unknown) =>
    value === "left" || value === "right" || value === "center" ? value : null

function table(token: MarkdownToken, h: Required<MarkdownParseHelpers>) {
    const aligns: unknown[] = Array.isArray(token.align) ? token.align : []
    const row = (cells: MarkdownToken[], type: string) =>
        h.createNode(
            "tableRow",
            {},
            cells.map((cell, i) => {
                const side = align(aligns[i] ?? cell.align)
                return h.createNode(type, side ? { align: side } : {}, [
                    { type: "paragraph", content: h.parseInline(cell.tokens ?? []) },
                ])
            }),
        )
    const rows = []
    if (token.header) rows.push(row(token.header, "tableHeader"))
    for (const one of token.rows ?? []) rows.push(row(one, "tableCell"))
    return h.createNode("table", undefined, rows)
}

const levels = [1, 2, 3, 4, 5, 6]
/** By token type, in the order the editor's extensions are registered. */
export const handlers: Record<string, Handler[]> = {
    blockquote: [
        (token, h) =>
            h.createNode("blockquote", undefined, h.parseBlockChildren(token.tokens ?? [])),
    ],
    list: [
        (token, h) =>
            token.type !== "list" || token.ordered
                ? []
                : { type: "bulletList", content: token.items ? h.parseChildren(token.items) : [] },
        (token, h) => {
            if (token.type !== "list" || !token.ordered) return []
            const attrs: Record<string, unknown> = {}
            if ((token.start || 1) !== 1) attrs.start = token.start || 1
            if (token.typeMarker) attrs.type = token.typeMarker
            const content = token.items ? orderedItems(token.items, h) : []
            return Object.keys(attrs).length
                ? { type: "orderedList", attrs, content }
                : { type: "orderedList", content }
        },
    ],
    codespan: [(token, h) => h.applyMark("code", [{ type: "text", text: token.text || "" }])],
    code: [
        (token, h) =>
            token.raw?.startsWith("```") === false &&
            token.raw?.startsWith("~~~") === false &&
            token.codeBlockStyle !== "indented"
                ? []
                : h.createNode(
                      "codeBlock",
                      { language: token.lang || null },
                      token.text ? [h.createTextNode(token.text)] : [],
                  ),
    ],
    br: [() => ({ type: "hardBreak" })],
    heading: [
        (token, h) =>
            levels.includes(token.depth || 1)
                ? h.createNode(
                      "heading",
                      { level: token.depth || 1 },
                      h.parseInline(token.tokens ?? []),
                  )
                : h.createNode("paragraph", undefined, h.parseInline(token.tokens ?? [])),
    ],
    hr: [(_, h) => h.createNode("horizontalRule")],
    em: [(token, h) => h.applyMark("italic", h.parseInline(token.tokens ?? []))],
    list_item: [listItem],
    link: [
        (token, h) =>
            h.applyMark("link", h.parseInline(token.tokens ?? []), {
                href: token.href,
                title: token.title || null,
            }),
    ],
    paragraph: [paragraph],
    del: [(token, h) => h.applyMark("strike", h.parseInline(token.tokens ?? []))],
    text: [(token) => ({ type: "text", text: token.text || "" })],
    strong: [(token, h) => h.applyMark("bold", h.parseInline(token.tokens ?? []))],
    taskList: [(token, h) => h.createNode("taskList", {}, h.parseChildren(token.items ?? []))],
    taskItem: [
        (token, h) => {
            const content: JSONContent[] = []
            if (token.tokens?.length)
                content.push(h.createNode("paragraph", {}, h.parseInline(token.tokens)))
            else if (token.text)
                content.push(
                    h.createNode("paragraph", {}, [h.createNode("text", { text: token.text })]),
                )
            else content.push(h.createNode("paragraph", {}, []))
            if (token.nestedTokens?.length) content.push(...h.parseChildren(token.nestedTokens))
            return h.createNode("taskItem", { checked: token.checked || false }, content)
        },
    ],
    table: [table],
    mention: [mentionSyntax.parse],
    itemReference: [itemReferenceSyntax.parse],
    textFile: [textFileSyntax.parse],
    formula: [formulaSyntax.parse],
    formulaBlock: [formulaBlockSyntax.parse],
    callout: [calloutSyntax.parse],
    fold: [foldSyntax.parse],
}
