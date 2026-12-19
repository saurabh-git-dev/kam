import { Fragment, memo, useState, type ReactNode } from "react"
import { type JSONContent } from "@tiptap/core"
import { StarterKit } from "@tiptap/starter-kit"
import { TaskList, TaskItem } from "@tiptap/extension-list"
import { TableKit } from "@tiptap/extension-table"
import { MarkdownManager } from "@tiptap/markdown"
import { highlighted } from "./highlight"
import { marked } from "marked"
import { Copy, Check } from "@kam/ui/icons"

import { ItemKeyLink, ItemMention, ItemReferenceLink } from "./ItemReferences"
import { ownPage, safeLink } from "../lib/safeLink"
import { TextFile } from "../files/TextFiles"
import { Mention } from "./Mentions"
import { AppLink } from "../components/AppLink"
import { Copied, useCopied } from "../components/Loading"
import { Callout, calloutNames } from "./blocks/Callout"
import { CodeOrDiagram, Diagram, isDiagram } from "./blocks/Diagram"
import { FileOrDrawing } from "./blocks/Drawing"
import { Fold, FoldTitle } from "./blocks/Fold"
import {
    BlockFormula,
    Formula,
    InlineFormula,
    looksLikeFormula,
    needsTicks,
} from "./blocks/Formula"
import { copy } from "../lib/copy"
import { CodeLinesPreview, mayBeCodeLines } from "./CodePreview"
import { filledItems } from "./filledItems"
export const extensions = [
    StarterKit.configure({
        underline: false,
        codeBlock: false,
        link: { openOnClick: false, defaultProtocol: "https", isAllowedUri: safeLink },
    }),
    TaskList,
    TaskItem.configure({ nested: true }),
    TableKit,
    Mention,
    ItemMention,
    FileOrDrawing,
    CodeOrDiagram,
    InlineFormula,
    BlockFormula,
    Callout,
    Fold,
    FoldTitle,
]
// Keep authored HTML literal. Only render nodes and attributes from our schema.
marked.use({ tokenizer: { html: () => undefined, tag: () => undefined } })
export const markdown = new MarkdownManager({
    extensions,
    marked,
    markedOptions: { gfm: true, breaks: true },
})
const guard = "\uE001"
const isCode = (node?: JSONContent) => !!node?.marks?.some((mark) => mark.type === "code")
const partText = (part?: JSONContent) =>
    part?.type === "text" ? (part.text ?? "") : part?.type === "hardBreak" ? "\n" : ""
const beside = (part?: JSONContent) => (part?.type === "formula" ? "$" : partText(part))
/** Marks what only looks like a formula, and the formulas that need the longer form. */
function careful(node: JSONContent): JSONContent {
    const parts = node.content
    if (!parts || node.type === "codeBlock" || node.type === "foldTitle") return node
    const literal =
        parts.some((part) => part.text?.includes("$")) &&
        looksLikeFormula(parts.map((part) => (isCode(part) ? "" : partText(part))).join(""))
    return {
        ...node,
        content: parts.map((part, i) => {
            if (part.type === "formula") {
                const tex = (part.attrs?.tex ?? "").trim()
                const ticks = needsTicks(tex, beside(parts[i - 1]), beside(parts[i + 1]))
                return { ...part, attrs: { tex, ticks } }
            }
            if (part.type === "text" && literal && !isCode(part))
                return { ...part, text: part.text?.replaceAll("$", guard + "$") }
            return careful(part)
        }),
    }
}
const serialize = markdown.serialize.bind(markdown)
markdown.serialize = (doc) => serialize(careful(doc)).replaceAll(guard, "\\")
export function parseMarkdown(text: string): JSONContent {
    try {
        return filledItems(markdown.parse(text))
    } catch {
        return {
            type: "doc",
            content: [{ type: "paragraph", content: text ? [{ type: "text", text }] : [] }],
        }
    }
}
function CodeBlock({ body, language }: { body: string; language?: string }) {
    const [copied, setCopied] = useCopied()
    // Not a Tailwind class: the editor's code blocks read the language from it when the block is pasted.
    const languageClass = language ? "language-" + language : undefined
    return (
        <div className="code-block">
            <div>
                <span>{language || "Code"}</span>
                <button
                    type="button"
                    aria-label="Copy code"
                    onClick={async (e) => {
                        const block = e.currentTarget.parentElement?.nextElementSibling
                        try {
                            await copy(body)
                            setCopied()
                        } catch {
                            if (block) window.getSelection()?.selectAllChildren(block)
                        }
                    }}
                >
                    {copied ? <Check size={14} /> : <Copy size={14} />}
                    <Copied show={copied} />
                </button>
            </div>
            <pre>
                <code className={languageClass}>{highlighted(body, language)}</code>
            </pre>
        </div>
    )
}
const wikiLink = /^wiki:([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})$/
function keys(text: string) {
    return text
        .split(/\b([A-Z][A-Z0-9]*-\d+)\b/)
        .map((part, i) =>
            i % 2 ? <ItemKeyLink key={i} label={part} full /> : <Fragment key={i}>{part}</Fragment>,
        )
}
// Text from Pilot can be steered by what it read, so its links show where they lead. Nothing loads by itself but the
// lines of code its links point to, read with the reader's own access at the code host (ATL-227).
/**
 * The host and the repository of a link to a line of code, when its text names that same file. The whole address is long and
 * says no more than that. Any other text gets the whole address.
 */
function codePlace(href: string, text: string) {
    const url = URL.parse(href)
    const found =
        url &&
        !url.search &&
        !url.username &&
        /^\/(.+?)\/(?:-\/blob|blob|src\/commit)\/[0-9a-f]{7,64}\/(.+)$/.exec(url.pathname)
    if (!found) return
    const line = /^#L(\d+)/.exec(url.hash)?.[1]
    if (url.hash && !line) return
    // A range such as file.js:12–17 starts at the line of the link.
    const named = text
        .trim()
        .replace(/:(\d+)(?:\s*[-–]\s*\d+)?$/, (all, at) => (at === line ? "" : all))
    const file = "/" + found[2]
    return named && file.endsWith("/" + named) ? url.host + "/" + found[1] : undefined
}

function PilotLink({ href, text, children }: { href: string; text: string; children: ReactNode }) {
    const page = wikiLink.exec(href)?.[1]
    if (page) return <AppLink href={"/wiki?page=" + page}>{children}</AppLink>
    if (!safeLink(href)) return children
    return (
        <a href={href} rel="noopener noreferrer nofollow" target="_blank" data-unchecked>
            {children}
            {text !== href && " (" + (codePlace(href, text) ?? href) + ")"}
        </a>
    )
}
/** The links of a paragraph that point to lines of code, each once, at most three. */
function codeLinks(node: JSONContent) {
    const found = new Set<string>()
    for (const part of node.content ?? [])
        for (const mark of part.marks ?? [])
            if (mark.type === "link" && mayBeCodeLines(mark.attrs?.href ?? ""))
                found.add(mark.attrs!.href)
    return [...found].slice(0, 3)
}
/** How many more lines of code a text may show below its paragraphs, and how many it left out. */
type Previews = { left: number; hidden: number }
/** Pilot's answers can link many lines of code; the first few show and the rest wait for a click. */
const pilotPreviews = 5
function render(node: JSONContent, key: number, pilot: boolean, previews: Previews): ReactNode {
    const children = node.content?.map((child, i) => render(child, i, pilot, previews))
    const attrs = node.attrs ?? {}
    switch (node.type) {
        case "text": {
            const plain =
                pilot &&
                !node.marks?.some((mark) => mark.type === "code" || mark.type === "link") &&
                node.text
                    ? keys(node.text)
                    : node.text
            return (
                node.marks?.reduce<ReactNode>((result, mark) => {
                    switch (mark.type) {
                        case "bold":
                            return <strong key={key}>{result}</strong>
                        case "italic":
                            return <em key={key}>{result}</em>
                        case "strike":
                            return <s key={key}>{result}</s>
                        case "code":
                            return <code key={key}>{result}</code>
                        case "link":
                            if (pilot)
                                return (
                                    <PilotLink
                                        key={key}
                                        href={mark.attrs?.href ?? ""}
                                        text={node.text ?? ""}
                                    >
                                        {result}
                                    </PilotLink>
                                )
                            // Links into this kam open in place, so they can go to one comment or part of a page.
                            if (ownPage(mark.attrs?.href ?? ""))
                                return (
                                    <AppLink key={key} href={mark.attrs!.href}>
                                        {result}
                                    </AppLink>
                                )
                            return safeLink(mark.attrs?.href ?? "") ? (
                                <a
                                    key={key}
                                    href={mark.attrs?.href}
                                    rel="noopener noreferrer nofollow"
                                    target="_blank"
                                >
                                    {result}
                                </a>
                            ) : (
                                result
                            )
                        default:
                            return result
                    }
                }, plain) ?? plain
            )
        }
        case "heading": {
            const Tag = (["h1", "h2", "h3", "h4", "h5", "h6"] as const)[attrs.level - 1] ?? "h3"
            return <Tag key={key}>{children}</Tag>
        }
        case "paragraph": {
            // A file can hold blocks, which a <p> may not.
            const paragraph = node.content?.some((part) => part.type === "textFile") ? (
                <div key={key} className="paragraph">
                    {children}
                </div>
            ) : (
                <p key={key}>{children}</p>
            )
            const found = codeLinks(node)
            const lines = found.slice(0, Math.max(0, previews.left))
            previews.left -= lines.length
            previews.hidden += found.length - lines.length
            return lines.length ? (
                <Fragment key={key}>
                    {paragraph}
                    {lines.map((href) => (
                        <CodeLinesPreview key={href} href={href} />
                    ))}
                </Fragment>
            ) : (
                paragraph
            )
        }
        case "mention":
            return (
                <span key={key} className="mention" data-person={node.attrs?.person}>
                    @{attrs.name}
                </span>
            )
        case "itemReference":
            return <ItemReferenceLink key={key} id={attrs.item} label={attrs.label} />
        case "textFile":
            return pilot ? (
                attrs.name
            ) : (
                <span key={key} className="contents" data-file={attrs.file} data-name={attrs.name}>
                    <TextFile id={attrs.file} name={attrs.name} />
                </span>
            )
        case "hardBreak":
            return <br key={key} />
        case "horizontalRule":
            return <hr key={key} />
        case "blockquote":
            return <blockquote key={key}>{children}</blockquote>
        case "bulletList":
            return <ul key={key}>{children}</ul>
        case "orderedList":
            return (
                <ol key={key} start={attrs.start}>
                    {children}
                </ol>
            )
        case "listItem":
            return <li key={key}>{children}</li>
        case "taskList":
            return (
                <ul key={key} data-type="taskList">
                    {children}
                </ul>
            )
        case "taskItem":
            return (
                <li key={key}>
                    <input
                        type="checkbox"
                        disabled
                        checked={!!attrs.checked}
                        aria-label="Checklist item"
                    />
                    <div>{children}</div>
                </li>
            )
        case "codeBlock": {
            const body = node.content?.map((part) => part.text).join("") ?? ""
            const code = <CodeBlock key={key} body={body} language={attrs.language} />
            // What Pilot wrote can be steered, so its diagrams stay text.
            return isDiagram(attrs.language) && !pilot ? (
                <Diagram key={key} source={body}>
                    {code}
                </Diagram>
            ) : (
                code
            )
        }
        case "formula":
            return <Formula key={key} tex={attrs.tex} />
        case "formulaBlock":
            return <Formula key={key} tex={attrs.tex} block />
        case "callout":
            return (
                <aside
                    key={key}
                    className="callout"
                    data-kind={attrs.kind}
                    data-name={calloutNames[attrs.kind]}
                >
                    {children}
                </aside>
            )
        case "fold":
            return (
                <details key={key} className="fold" open={attrs.open || undefined}>
                    {children}
                </details>
            )
        case "foldTitle":
            return <summary key={key}>{node.content?.length ? children : "Details"}</summary>
        case "table":
            return (
                <div className="tableWrapper" key={key}>
                    <table>
                        <tbody>{children}</tbody>
                    </table>
                </div>
            )
        case "tableRow":
            return <tr key={key}>{children}</tr>
        case "tableHeader":
            return <th key={key}>{children}</th>
        case "tableCell":
            return <td key={key}>{children}</td>
        default:
            return children
    }
}
export const Markdown = memo(function Markdown({
    text,
    pilot = false,
}: {
    text: string
    pilot?: boolean
}) {
    const front = /^---\r?\n([\w -]+:[\s\S]*?)\r?\n---(?:\r?\n|$)/.exec(text)
    const doc = parseMarkdown(text.slice(front?.[0].length ?? 0))
    const [all, setAll] = useState(false)
    const previews = { left: pilot && !all ? pilotPreviews : Infinity, hidden: 0 }
    const body = render(doc, 0, pilot, previews)
    return (
        <div className="kam-prose">
            {front && (
                <details>
                    <summary>Page header</summary>
                    <pre>{front[1]}</pre>
                </details>
            )}
            {body}
            {previews.hidden > 0 && (
                <button type="button" className="text-xs text-accent" onClick={() => setAll(true)}>
                    Show {previews.hidden} more code{" "}
                    {previews.hidden === 1 ? "preview" : "previews"}
                </button>
            )}
        </div>
    )
})
