import { Marked, type Token, type Tokens } from "marked"
import { Fragment, type ReactNode } from "react"
import { safeLink } from "../lib/safeLink"

// Text from outside kam, such as a message of a chat service: only the marks below format it. Headings, rules,
// tables, HTML and indented code are not read at all, so they stay as they were typed.
const none = () => undefined
const plain = new Marked({ gfm: true, breaks: true }).use({
    tokenizer: {
        code: none,
        heading: none,
        lheading: none,
        hr: none,
        html: none,
        def: none,
        table: none,
        tag: none,
    },
})

/** A name after an @, as a chat service writes a mention: one word, or up to three that start with a capital. */
const mentioned =
    /(?<![\p{L}\p{N}@])@(?:\p{Lu}[\p{L}\p{N}'.-]*(?: \p{Lu}[\p{L}\p{N}'.-]*){0,2}|[\p{L}\p{N}_.-]+)/gu

function tinted(text: string) {
    const parts: ReactNode[] = []
    let at = 0
    for (const found of text.matchAll(mentioned)) {
        parts.push(
            text.slice(at, found.index),
            <span key={found.index} className="font-medium text-primary-text">
                {found[0]}
            </span>,
        )
        at = found.index + found[0].length
    }
    return parts.length ? [...parts, text.slice(at)] : text
}

const all = (tokens: Token[] | undefined) =>
    tokens?.map((token, i) => <Fragment key={i}>{shown(token)}</Fragment>)

function shown(token: Token): ReactNode {
    switch (token.type) {
        case "paragraph":
            return <p>{all(token.tokens)}</p>
        case "blockquote":
            return <blockquote>{all(token.tokens)}</blockquote>
        case "code":
            return (
                <pre>
                    <code>{token.text}</code>
                </pre>
            )
        case "list": {
            const list = token as Tokens.List
            const items = list.items.map((item, i) => (
                <li key={i}>
                    {/* A checklist of a chat service is only read here. */}
                    {item.task && (item.checked ? "☑ " : "☐ ")}
                    {all(item.tokens)}
                </li>
            ))
            return list.ordered ? <ol start={list.start || 1}>{items}</ol> : <ul>{items}</ul>
        }
        case "strong":
            return <strong>{all(token.tokens)}</strong>
        case "em":
            return <em>{all(token.tokens)}</em>
        case "del":
            return <s>{all(token.tokens)}</s>
        case "codespan":
            return <code>{token.text}</code>
        case "br":
            return <br />
        case "link":
            // A link to a person, a work item or a file of kam leads nowhere from outside: it stays as typed.
            return safeLink(token.href) ? (
                <a href={token.href} rel="noopener noreferrer nofollow" target="_blank">
                    {all(token.tokens)}
                </a>
            ) : (
                token.raw
            )
        case "escape":
            return token.text
        case "text":
            return token.tokens ? all(token.tokens) : tinted(token.text)
        case "space":
        case "checkbox":
            return null
        default:
            return token.raw
    }
}

/**
 * Markdown in a safe subset: bold, italic, strike, code, lists, quotes, links and line breaks. Everything else of
 * kam's own Markdown, such as mentions of people and items, files, diagrams, formulas, callouts, folds and tables,
 * shows as the text it is.
 */
export function PlainMarkdown({ text }: { text: string }) {
    return <div className="kam-prose">{all(plain.lexer(text))}</div>
}
