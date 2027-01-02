import type { MarkdownToken, MarkdownTokenizer } from "@tiptap/core"

// Read as the editor's ordered lists read them, so a text shows the same with and without the editor: numbers, roman
// numerals and letters as markers, nested by their indent.

const romans: [number, string][] = [
    [1000, "m"],
    [900, "cm"],
    [500, "d"],
    [400, "cd"],
    [100, "c"],
    [90, "xc"],
    [50, "l"],
    [40, "xl"],
    [10, "x"],
    [9, "ix"],
    [5, "v"],
    [4, "iv"],
    [1, "i"],
]
function toRoman(value: number) {
    let out = ""
    for (const [step, numeral] of romans)
        while (value >= step) {
            out += numeral
            value -= step
        }
    return out
}
function fromRoman(roman: string) {
    const lower = roman.toLowerCase()
    let at = 0
    let value = 0
    while (at < lower.length) {
        const found = romans.find(([, numeral]) => lower.startsWith(numeral, at))
        if (!found) return 0
        value += found[0]
        at += found[1].length
    }
    return value
}
function isRoman(marker: string) {
    if (!/^[ivxlcdmIVXLCDM]+$/.test(marker)) return false
    const value = fromRoman(marker)
    if (value <= 0) return false
    const roman = toRoman(value)
    return (marker === marker.toLowerCase() ? roman : roman.toUpperCase()) === marker
}
function fromLetters(marker: string) {
    const lower = marker.toLowerCase()
    const a = "a".charCodeAt(0)
    if (lower.length === 1) return lower.charCodeAt(0) - a + 1
    if (lower.length === 2) return (lower.charCodeAt(0) - a + 1) * 26 + lower.charCodeAt(1) - a + 1
    return 0
}
function markerType(marker: string) {
    if (!marker || /^\d+$/.test(marker)) return
    if (isRoman(marker)) return marker === marker.toLowerCase() ? "i" : "I"
    if (/^[a-z]{1,2}$/.test(marker)) return "a"
    if (/^[A-Z]{1,2}$/.test(marker)) return "A"
}
function markerStart(marker: string) {
    if (/^\d+$/.test(marker)) return parseInt(marker, 10)
    const type = markerType(marker)
    if (type === "i" || type === "I") return fromRoman(marker)
    if (type === "a" || type === "A") return fromLetters(marker) || 1
    return 1
}

const itemLine = /^(\s*)(\d+|[ivxlcdmIVXLCDM]+|[a-zA-Z]{1,2})([.)])\s+(.*)$/
function matchItem(line: string) {
    const match = itemLine.exec(line)
    if (match && (/^\d+$/.test(match[2]) || markerType(match[2]))) return match
}
const interrupters = {
    heading: /^#{1,6}(?:\s|$)/,
    bulletItem: /^[-+*]\s+/,
    codeFence: /^(?:```|~~~)/,
    blockMath: /^\$\$/,
    thematicBreak: /^(?:(?:-[ \t]*){3,}|(?:_[ \t]*){3,}|(?:\*[ \t]*){3,})$/,
}
function startsBlock(line: string) {
    const trimmed = line.trimStart()
    return (
        interrupters.bulletItem.test(trimmed) ||
        matchItem(trimmed.trimStart()) !== undefined ||
        interrupters.heading.test(trimmed) ||
        (interrupters.thematicBreak.test(trimmed) && !trimmed.startsWith("-")) ||
        /^>\s?/.test(trimmed) ||
        interrupters.codeFence.test(trimmed) ||
        interrupters.blockMath.test(trimmed)
    )
}
const interruptsLazy = (line: string) =>
    Object.values(interrupters).some((pattern) => pattern.test(line))

type Item = { indent: number; number: number; type?: string; lines: string[]; raw: string }

function collect(lines: string[]): [Item[], number] {
    const items: Item[] = []
    let at = 0
    while (at < lines.length) {
        const match = matchItem(lines[at])
        if (!match) break
        const [line, indent, marker, , content] = match
        const itemLines = [content]
        const raw = [line]
        let blank = false
        at += 1
        while (at < lines.length) {
            const next = lines[at]
            if (matchItem(next)) break
            if (next.trim() === "") {
                raw.push(next)
                itemLines.push("")
                blank = true
            } else if (/^\s/.test(next)) {
                const leading = next.length - next.trimStart().length
                raw.push(next)
                itemLines.push(next.slice(Math.min(leading, indent.length + marker.length + 1)))
            } else {
                if (blank || interruptsLazy(next)) break
                raw.push(next)
                itemLines.push(next)
            }
            at += 1
        }
        items.push({
            indent: indent.length,
            number: markerStart(marker),
            type: markerType(marker),
            lines: itemLines,
            raw: raw.join("\n"),
        })
    }
    return [items, at]
}

function split(lines: string[]) {
    const paragraph: string[] = []
    const blocks: string[] = []
    let past = false
    for (const line of lines) {
        if (!past && (line.trim() === "" || (paragraph.length > 0 && startsBlock(line))))
            past = true
        ;(past ? blocks : paragraph).push(line)
    }
    return { paragraph, blocks }
}

type Lexer = {
    inlineTokens(src: string): MarkdownToken[]
    blockTokens(src: string): MarkdownToken[]
}

function nest(items: Item[], base: number, lexer: Lexer): MarkdownToken[] {
    const result: MarkdownToken[] = []
    let at = 0
    while (at < items.length) {
        const item = items[at]
        if (item.indent !== base) {
            at += 1
            continue
        }
        const { paragraph, blocks } = split(item.lines)
        const tokens: MarkdownToken[] = []
        const main = paragraph.join("\n").trim()
        if (main) tokens.push({ type: "paragraph", raw: main, tokens: lexer.inlineTokens(main) })
        const more = blocks.join("\n").trim()
        if (more) tokens.push(...lexer.blockTokens(more))
        let next = at + 1
        const inner: Item[] = []
        while (next < items.length && items[next].indent > base) inner.push(items[next++])
        if (inner.length)
            tokens.push({
                type: "list",
                ordered: true,
                start: inner[0].number,
                typeMarker: inner[0].type,
                items: nest(inner, Math.min(...inner.map((one) => one.indent)), lexer),
                raw: inner.map((one) => one.raw).join("\n"),
            })
        result.push({ type: "list_item", raw: item.raw, tokens })
        at = next
    }
    return result
}

function takeLines(source: string, most: number) {
    const lines: string[] = []
    let start = 0
    while (lines.length < most) {
        const end = source.indexOf("\n", start)
        if (end === -1) return [...lines, source.slice(start)]
        lines.push(source.slice(start, end))
        start = end + 1
    }
    return lines
}

export const orderedListTokenizer: MarkdownTokenizer = {
    name: "orderedList",
    level: "block",
    start: () => -1,
    tokenize: (src, _, lexer) => {
        const firstEnd = src.indexOf("\n")
        if (!matchItem(firstEnd === -1 ? src : src.slice(0, firstEnd))) return
        let size = 64
        let lines = takeLines(src, size)
        let [items, used] = collect(lines)
        while (used === lines.length && lines.length === size) {
            size *= 2
            lines = takeLines(src, size)
            ;[items, used] = collect(lines)
        }
        if (!items.length) return
        const listItems = nest(items, items[0].indent, lexer)
        if (!listItems.length) return
        return {
            type: "list",
            ordered: true,
            start: items[0].number || 1,
            typeMarker: items[0].type,
            items: listItems,
            raw: lines.slice(0, used).join("\n"),
        }
    },
}
