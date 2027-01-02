import type { Entry } from "@kam/api"
import { useState } from "react"
import { Markdown } from "../../../../shared/editor/Markdown"
import { chatTitle } from "../../chatTitle"
import { useSubsContext } from "./context"
import { SubState } from "./SubState"
import { states } from "./states"

/** A long result shows its start until the person asks for all of it. */
const foldFrom = 900

/** What a sub session handed its parent when it ended, tied to the sub session it came from. */
export function SubResult({ entry }: { entry: Entry }) {
    const context = useSubsContext()
    const sub = context?.subs?.find((one) => one.id === entry.sub)
    const text = entry.parts[0]?.text ?? ""
    const [all, setAll] = useState(false)
    const long = text.length > foldFrom
    return (
        <article
            className="grid grid-cols-[minmax(0,1fr)] gap-1.5 rounded-lg border border-line px-3 py-2.5 text-sm"
            aria-label="Result of a sub session"
        >
            <header className="flex items-center gap-2 text-[13px]">
                {sub && <SubState state={sub.state} />}
                <span className="truncate font-medium">
                    {sub ? `Result of “${chatTitle(sub.title)}”` : "Result of a sub session"}
                </span>
                {sub && sub.state !== "done" && (
                    <span className="shrink-0 text-ink-faint">{states[sub.state].label}</span>
                )}
                {sub && (
                    <button
                        type="button"
                        className="ml-auto shrink-0 text-primary-text underline"
                        onClick={() => context?.open(sub.id)}
                    >
                        Open
                    </button>
                )}
            </header>
            <div className={long && !all ? "max-h-56 overflow-hidden mask-b-from-70%" : undefined}>
                <Markdown text={text} pilot />
            </div>
            {long && (
                <button
                    type="button"
                    className="justify-self-start text-[13px] text-primary-text underline"
                    aria-expanded={all}
                    onClick={() => setAll(!all)}
                >
                    {all ? "Show less" : "Show all"}
                </button>
            )}
        </article>
    )
}
