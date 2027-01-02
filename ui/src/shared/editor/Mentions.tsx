import { useLayoutEffect, useRef, type ReactNode } from "react"
import { Node, type Editor } from "@tiptap/core"
import { Faces } from "../components/People"
import { cn } from "@kam/ui"
import { mentionSyntax } from "./syntax/inline"

export type Mentionable = {
    id: string
    name: string
    assignable: boolean
    bot?: boolean
}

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
    markdownTokenizer: mentionSyntax.tokenizer,
    parseMarkdown: mentionSyntax.parse,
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
            (p) => (p.assignable || p.bot) && (" " + p.name.toLowerCase()).includes(" " + words),
        )
        .slice(0, 6)
}
export function insertMention(editor: Editor, person: Mentionable) {
    const to = editor.state.selection.from
    const name = person.name.replace(/[[\]\\\s]+/g, " ").trim()
    editor
        .chain()
        .focus()
        .insertContentAt({ from: to - (mentionQuery(editor)?.length ?? -1) - 1, to }, [
            { type: "mention", attrs: { person: person.id, name } },
            { type: "text", text: " " },
        ])
        .run()
}

const optionBox = cn(
    "fixed inset-auto m-0 flex max-h-[45dvh] w-64 max-w-full flex-col rounded-lg border border-line bg-panel text-ink shadow-float",
)
export const option = cn(
    "flex min-h-row w-full items-center gap-2 rounded-md px-2 py-1 text-left text-sm text-ink not-last:mb-0.5 hover:bg-hover aria-selected:bg-hover [&_svg]:text-ink-faint",
)
/** The heading of a group of options, such as Blocks or Lists. */
export const optionGroup = cn("px-2 pt-2 pb-1 text-xs font-medium text-ink-faint")
export const optionNote = cn("block truncate text-ink-faint")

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
            className={optionBox}
            style={{
                left: Math.max(
                    6,
                    Math.min(at.left - 12, document.documentElement.clientWidth - 256),
                ),
                ...(above ? { bottom: innerHeight - at.top + 6 } : { top: at.bottom + 6 }),
            }}
        >
            {/* The edges fade while there is more to scroll to. */}
            <div
                role="listbox"
                aria-label={label}
                className="min-h-0 scroll-fade-y overflow-y-auto p-1"
            >
                {children}
            </div>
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
                        {person.name}
                        {person.bot && <small className={optionNote}>Bot</small>}
                    </span>
                </button>
            ))}
        </EditorOptions>
    )
}
