import { useRef, useState, type KeyboardEvent, type ReactNode } from "react"
import { flushSync } from "react-dom"
import { useQuery } from "@tanstack/react-query"
import { BookOpen, UserRound } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useFoundItems } from "../../shared/editor/ItemReferences"
import { currentWorkspace } from "../../shared/lib/batch"
import { peopleOptions } from "../../shared/api/hooks/pilot"
import { wikiIndexOptions } from "../../shared/api/hooks/wiki"
import { TipButton } from "./TipButton"

/** A work item, page or person that a question names. The text shows `name`, and Pilot finds it by its key or ID. */
export type Source = { kind: "item" | "page" | "person"; id: string; name: string }

/** Those that are still in the text, each once. */
const sourcesIn = (text: string, sources: Source[]) =>
    sources.filter(
        (one, i) =>
            text.includes(one.name) && sources.findIndex((other) => other.id === one.id) === i,
    )

// What was typed after a # or @ that starts a word, with up to two spaces in it.
const typed = /(?:^|[\s(])([#@])((?:[^\s#@]+ ){0,2}[^\s#@]*)$/

/** Lets a text field point to work items and pages with # and to people with @. Nobody is told about it. */
export function usePointing(value: string, change: (text: string) => void) {
    const workspace = currentWorkspace()
    const box = useRef<HTMLTextAreaElement | null>(null)
    const [sources, setSources] = useState<Source[]>([])
    const [asked, setAsked] = useState<{ sign: string; words: string }>()
    const [active, setActive] = useState(0)
    const query = asked?.sign === "#" ? asked.words : undefined
    const words = asked?.words.trim().toLowerCase() ?? ""
    const items = useFoundItems(query)
    const wiki = useQuery({
        ...wikiIndexOptions(),
        enabled: query !== undefined,
        staleTime: 30_000,
    })
    const people = useQuery({
        ...peopleOptions(workspace),
        enabled: asked?.sign === "@",
        staleTime: 60_000,
    })
    const found: (Source & { icon: ReactNode; title: string })[] =
        asked?.sign === "@"
            ? (people.data ?? [])
                  .filter((one) => (" " + one.name.toLowerCase()).includes(" " + words))
                  .slice(0, 8)
                  .map(({ id, name, email }) => {
                      // Two people with the same name are told apart by their address.
                      const title =
                          people.data!.filter((one) => one.name === name).length > 1 ? email : ""
                      return { kind: "person", id, name, title, icon: <UserRound size={14} /> }
                  })
            : query === undefined
              ? []
              : [
                    ...items.slice(0, 5).map((item) => {
                        const key = item.projectKey + "-" + item.number
                        const icon = <WorkflowIcon icon={item.icon} color={item.color} />
                        return {
                            kind: "item" as const,
                            id: key,
                            name: key,
                            title: item.title,
                            icon,
                        }
                    }),
                    ...(wiki.data?.pages ?? [])
                        .filter((page) => page.title.toLowerCase().includes(words))
                        .slice(0, 5)
                        .map((page) => {
                            const name = "“" + page.title + "”"
                            return {
                                kind: "page" as const,
                                id: page.id,
                                name,
                                title: "",
                                icon: <BookOpen size={14} />,
                            }
                        }),
                ]
    const listed = !!asked && found.length > 0
    const close = () => setAsked(undefined)
    // At once, so that what is typed next lands after it.
    const put = (text: string, caret: number) => {
        flushSync(() => change(text))
        box.current?.focus()
        box.current?.setSelectionRange(caret, caret)
    }
    const choose = ({ kind, id, name }: Source) => {
        if (!box.current || !asked) return
        const to = box.current.selectionStart
        const from = to - asked.words.length - 1
        const after = value.slice(to)
        const text = name + (/^\s/.test(after) ? "" : " ")
        setSources((all) => [...all.filter((one) => one.name !== name), { kind, id, name }])
        put(value.slice(0, from) + text + after, from + text.length)
        close()
    }
    return {
        box,
        /** What the text points to. */
        sources: sourcesIn(value, sources).map(({ kind, id, name }) => ({ kind, id, name })),
        /** Closes the list. There is nothing to close when it is undefined. */
        close: listed ? close : undefined,
        /** Looks at what stands before the cursor. */
        look: (node: HTMLTextAreaElement) => {
            const { selectionStart: at, selectionEnd: end } = node
            const match = at === end ? typed.exec(node.value.slice(0, at)) : null
            setAsked(match ? { sign: match[1], words: match[2] } : undefined)
            setActive(0)
        },
        /** True when the key was for the list. */
        key: (event: KeyboardEvent) => {
            if (!listed || event.nativeEvent.isComposing) return false
            if (event.key === "ArrowDown" || event.key === "ArrowUp")
                setActive(
                    (active + (event.key === "ArrowDown" ? 1 : -1) + found.length) % found.length,
                )
            else if (event.key === "Enter" || event.key === "Tab") choose(found[active] ?? found[0])
            else if (event.key === "Escape") close()
            else return false
            event.preventDefault()
            return true
        },
        start: (sign: "#" | "@") => {
            const at = box.current?.selectionStart ?? value.length
            const text = (at && !/\s/.test(value[at - 1]) ? " " : "") + sign
            put(value.slice(0, at) + text + value.slice(at), at + text.length)
            setAsked({ sign, words: "" })
            setActive(0)
        },
        aria: {
            "aria-autocomplete": "list",
            "aria-controls": listed ? "pilot-sources" : undefined,
            "aria-activedescendant": listed ? "pilot-source-" + active : undefined,
        } as const,
        list: listed && (
            <div
                id="pilot-sources"
                role="listbox"
                aria-label={asked.sign === "@" ? "People" : "Work items and pages"}
                className="max-h-52 overflow-y-auto rounded-lg border bg-popover p-1 shadow-md"
            >
                {found.map((one, i) => (
                    <button
                        type="button"
                        role="option"
                        id={"pilot-source-" + i}
                        key={one.id}
                        tabIndex={-1}
                        aria-selected={active === i}
                        className="flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-sm hover:bg-accent aria-selected:bg-accent"
                        onMouseDown={(event) => event.preventDefault()}
                        onClick={() => choose(one)}
                    >
                        {one.icon}
                        <span
                            className={one.kind === "item" ? "shrink-0 font-semibold" : "truncate"}
                        >
                            {one.kind === "page" ? one.name.slice(1, -1) : one.name}
                        </span>
                        {one.title && <span className="truncate">{one.title}</span>}
                    </button>
                ))}
            </div>
        ),
    }
}

/** For touch screens, and for people who don't know the signs. */
export function PointButtons({
    start,
    disabled,
}: {
    start: (sign: "#" | "@") => void
    disabled?: boolean
}) {
    return (["#", "@"] as const).map((sign) => {
        const label =
            sign === "#" ? "Point to a work item or page" : "Point to a person, who is not told"
        return (
            <TipButton
                key={sign}
                label={label}
                tip={label + " (" + sign + ")"}
                className="text-sm"
                disabled={disabled}
                onClick={() => start(sign)}
            >
                {sign}
            </TipButton>
        )
    })
}
