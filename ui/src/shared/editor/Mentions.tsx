import { useLayoutEffect, useRef, type ReactNode } from "react"
import { Node, type Editor } from "@tiptap/core"
import { Faces } from "../components/People"
import { cn } from "@kam/ui"

export type Mentionable = {
    id: string
    name: string
    email: string
    assignable: boolean
    bot?: boolean
}

// Saved as [@Name](person:id). The server finds the same form to decide who is told.
const saved = /^\[@([^\]\n]+)\]\(person:([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})\)/
export const Mention = Node.create({
    name: "mention",
    group: "inline",
    inline: true,
    atom: true,
    addAttributes: () => ({
        person: { default: "", parseHTML: (el) => el.getAttribute("data-person") },
        name: { default: "", parseHTML: (el) => el.textContent?.replace(/^@/, "") },
    }),
    parseHTML: () => [{ tag: "span[data-person]" }],
    renderHTML: ({ node }) => [
        "span",
        { "data-person": node.attrs.person, class: "mention" },
        "@" + node.attrs.name,
    ],
    renderText: ({ node }) => "@" + node.attrs.name,
    markdownTokenizer: {
        name: "mention",
        level: "inline",
        start: (src) => src.indexOf("[@"),
        tokenize: (src) => {
            const match = saved.exec(src)
            return match
                ? { type: "mention", raw: match[0], name: match[1], person: match[2] }
                : undefined
        },
    },
    parseMarkdown: (token) => ({
        type: "mention",
        attrs: { person: token.person, name: token.name },
    }),
    renderMarkdown: (node) => "[@" + node.attrs?.name + "](person:" + node.attrs?.person + ")",
})

// What was typed after an @ that starts a word. Names can have one space, as in "@Alex Ri".
export function mentionQuery(editor: Editor) {
    const { $from, empty } = editor.state.selection
    if (!empty || $from.parent.type.spec.code || editor.isActive("code")) return
    const before = $from.parent.textBetween(0, $from.parentOffset, undefined, "￼")
    return /(?:^|[\s(￼])@((?:[^\s@￼]+ ?)?[^\s@￼]*)$/.exec(before)?.[1]
}
export function findPeople(people: Mentionable[], query: string) {
    const words = query.toLowerCase()
    return people
        .filter(
            (p) =>
                (p.assignable || p.bot) &&
                ((" " + p.name.toLowerCase()).includes(" " + words) ||
                    p.email.toLowerCase().startsWith(words)),
        )
        .slice(0, 6)
}
export function insertMention(editor: Editor, person: Mentionable) {
    const to = editor.state.selection.from
    const name = (person.name || person.email).replace(/[[\]\\\s]+/g, " ").trim()
    editor
        .chain()
        .focus()
        .insertContentAt({ from: to - (mentionQuery(editor)?.length ?? -1) - 1, to }, [
            { type: "mention", attrs: { person: person.id, name } },
            { type: "text", text: " " },
        ])
        .run()
}

/** A list beside the text, in the top layer: people, work items, files, blocks. */
const optionList = cn(
    "fixed inset-auto m-0 max-h-[45dvh] w-62.5 max-w-[calc(100vw-12px)] overflow-y-auto rounded-[8px] border border-line bg-popover p-1 text-foreground shadow-[0_8px_24px_#0003]",
)
/** One choice in such a list. Selected is the one Enter takes. */
export const option = cn(
    "flex w-full items-center gap-2 rounded-[5px] px-2 py-1.5 text-left text-[13px] hover:bg-primary/16 aria-selected:bg-primary/16",
)
/** The line below a choice's name. */
export const optionNote = cn("block truncate text-muted-foreground")

/** A list that follows the cursor in a text editor. */
export function EditorOptions({
    editor,
    label,
    children,
}: {
    editor: Editor
    label: string
    children: ReactNode
}) {
    const at = editor.view.coordsAtPos(editor.state.selection.from)
    const list = useRef<HTMLDivElement>(null)
    // The top layer keeps the list whole. The comment box and the item panel both cut off what leaves them.
    useLayoutEffect(() => list.current?.showPopover(), [])
    const above = innerHeight - at.bottom < 300
    return (
        <div
            ref={list}
            popover="manual"
            className={optionList}
            role="listbox"
            aria-label={label}
            style={{
                left: Math.max(
                    6,
                    Math.min(at.left - 12, document.documentElement.clientWidth - 256),
                ),
                ...(above ? { bottom: innerHeight - at.top + 6 } : { top: at.bottom + 6 }),
            }}
        >
            {children}
        </div>
    )
}

export function MentionOptions({
    editor,
    people,
    active,
    choose,
}: {
    editor: Editor
    people: Mentionable[]
    active: number
    choose: (person: Mentionable) => void
}) {
    return (
        <EditorOptions editor={editor} label="Mention someone">
            {people.map((person, i) => (
                <button
                    type="button"
                    role="option"
                    className={option}
                    key={person.id}
                    aria-selected={active === i}
                    onMouseDown={(e) => e.preventDefault()}
                    onClick={() => choose(person)}
                >
                    <Faces people={[person]} />
                    <span className="min-w-0">
                        {person.name || person.email}
                        {person.name && (
                            <small className={optionNote}>
                                {person.bot ? "Bot" : person.email}
                            </small>
                        )}
                    </span>
                </button>
            ))}
        </EditorOptions>
    )
}
