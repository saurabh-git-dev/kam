import type { JSONContent, MarkdownToken, MarkdownTokenizer } from "@tiptap/core"
import { safeLink } from "../../lib/safeLink"
import { firstMatch } from "../blocks/find"

/** How kam's own inline Markdown is read: by the editor and by the reader that shows text without it. */
export type InlineSyntax = {
    tokenizer: MarkdownTokenizer
    parse: (token: MarkdownToken) => JSONContent
}

const hex = (count: number) => "[0-9a-f]{" + count + "}"
const uuid = `${hex(8)}(?:-${hex(4)}){3}-${hex(12)}`

// Saved as [@Name](person:id). The server finds the same form to decide who is told.
const person = new RegExp(String.raw`^\[@([^\]\n]+)\]\(person:(${uuid})\)`)
export const mentionSyntax: InlineSyntax = {
    tokenizer: {
        name: "mention",
        level: "inline",
        start: (src) => src.indexOf("[@"),
        tokenize: (src) => {
            const match = person.exec(src)
            return match
                ? { type: "mention", raw: match[0], name: match[1], person: match[2] }
                : undefined
        },
    },
    parse: (token) => ({ type: "mention", attrs: { person: token.person, name: token.name } }),
}

// Saved as [#ATL-1](item:id). Titles are not saved, because some readers may not be allowed to see them.
const item = new RegExp(String.raw`^\[#([A-Z][A-Z0-9]*-\d+)\]\(item:(${uuid})\)`)
export const itemReferenceSyntax: InlineSyntax = {
    tokenizer: {
        name: "itemReference",
        level: "inline",
        start: (src) => src.indexOf("[#"),
        tokenize: (src) => {
            const match = item.exec(src)
            return match
                ? { type: "itemReference", raw: match[0], label: match[1], item: match[2] }
                : undefined
        },
    },
    parse: (token) => ({ type: "itemReference", attrs: { item: token.item, label: token.label } }),
}

// Saved as ![name](file:id). An image from another website becomes a link: loading it would tell that website who reads.
const file = new RegExp(
    String.raw`^!\[([^\]\n]*)\]\((?:file:(${uuid})|(https?:\/\/[^\s)]+)[^)\n]*)\)`,
)
export const textFileSyntax: InlineSyntax = {
    tokenizer: {
        name: "textFile",
        level: "inline",
        start: (src) => src.indexOf("!["),
        tokenize: (src) => {
            const match = file.exec(src)
            return match
                ? {
                      type: "textFile",
                      raw: match[0],
                      label: match[1],
                      file: match[2],
                      href: match[3],
                  }
                : undefined
        },
    },
    parse: (token) =>
        token.file
            ? { type: "textFile", attrs: { file: token.file, name: token.label } }
            : {
                  type: "text",
                  text: token.label || token.href,
                  ...(safeLink(token.href) && {
                      marks: [{ type: "link", attrs: { href: token.href } }],
                  }),
              },
}

// Prices and shell variables use the same sign: "$5 and $10" and "$HOME/$USER" must stay text.
export const plainFormula =
    /^\$(?![\s$])((?:\\[^\n]|[^$\\\n])*?(?:\\[^\n]|[^\s\\$\-–—/+=(,:;&|]))\$(?![\w$])/
// The form GitHub also reads, for a formula that touches a word.
const ticked = /^\$`([^`\n]+)`\$/
export const blockFormula =
    /^ {0,3}\$\$[ \t]*\n?((?:(?!\$\$|\n[ \t]*\n)[\s\S])*?\S)[ \t]*\n?[ \t]*\$\$[ \t]*(?:\n|$)/
const sign = /(?<![\w$\\])\$(?=[^\s$])/g

/** Text that would turn into a formula when it is read again. */
export const looksLikeFormula = (text: string) =>
    firstMatch(text, sign, plainFormula) >= 0 ||
    firstMatch(text, /(?<=^|\n) {0,3}\$\$/g, blockFormula) >= 0
/** Between letters, or with an unusual end, the plain form would not be read as a formula. */
export const needsTicks = (tex: string, before: string, after: string) =>
    !tex.includes("`") &&
    (/[\w$\\]$/.test(before) || /^[\w$]/.test(after) || !plainFormula.test("$" + tex + "$"))

export const formulaSyntax: InlineSyntax = {
    tokenizer: {
        name: "formula",
        level: "inline",
        start: (src) => {
            const found = [
                firstMatch(src, sign, plainFormula),
                firstMatch(src, /\$`/g, ticked),
            ].filter((at) => at >= 0)
            return found.length ? Math.min(...found) : -1
        },
        tokenize: (src) => {
            const match = ticked.exec(src) ?? plainFormula.exec(src)
            return match ? { type: "formula", raw: match[0], tex: match[1] } : undefined
        },
    },
    parse: (token) => ({ type: "formula", attrs: { tex: token.tex } }),
}
