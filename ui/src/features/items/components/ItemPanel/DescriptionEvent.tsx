import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { descriptionChangeOptions } from "../../../../shared/api/hooks/items"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { usePanel, type Entry } from "./context"
import { EventLine, linkLook } from "./CommentEvent"
import { VersionList, VersionsDialog } from "./TextVersions"

type Line = { text: string; change: "same" | "added" | "removed" }

/** The lines of `after` against `before`: kept, added and removed, in order. */
export function lineChanges(before: string, after: string): Line[] {
    const a = before ? before.split("\n") : []
    const b = after ? after.split("\n") : []
    // The longest common run of lines, from the end, so the walk below goes forward.
    const common = Array.from({ length: a.length + 1 }, () => Array<number>(b.length + 1).fill(0))
    for (let i = a.length - 1; i >= 0; i--)
        for (let j = b.length - 1; j >= 0; j--)
            common[i][j] =
                a[i] === b[j]
                    ? common[i + 1][j + 1] + 1
                    : Math.max(common[i + 1][j], common[i][j + 1])
    const lines: Line[] = []
    let i = 0
    let j = 0
    while (i < a.length || j < b.length) {
        if (i < a.length && j < b.length && a[i] === b[j]) {
            lines.push({ text: a[i], change: "same" })
            i++
            j++
        } else if (j < b.length && (i === a.length || common[i][j + 1] >= common[i + 1][j]))
            lines.push({ text: b[j++], change: "added" })
        else lines.push({ text: a[i++], change: "removed" })
    }
    return lines
}

const lineLooks = {
    same: "text-muted-foreground",
    added: "bg-emerald-500/10 text-emerald-800 dark:text-emerald-300",
    removed: "bg-rose-500/10 text-rose-800 line-through dark:text-rose-300",
}
const marks = { same: " ", added: "+", removed: "−" }

/** A change of the description in the Activities tab: one line, whose word "description" opens what changed. */
export function DescriptionEvent({ entry: h }: { entry: Entry }) {
    const { url } = usePanel()
    const [open, setOpen] = useState(false)
    const word = (
        <button type="button" className={linkLook} onClick={() => setOpen(true)}>
            description
        </button>
    )
    let said = <>edited the {word}</>
    if (h.textChange === "added") said = <>added a {word}</>
    else if (h.textChange === "removed") said = <>removed the {word}</>
    return (
        <EventLine entry={h} said={said}>
            {open && (
                <VersionsDialog title="Change to the description" close={() => setOpen(false)}>
                    <Change url={url} entry={h.id} />
                    <h3 className="text-sm font-semibold">All versions</h3>
                    <VersionList url={url} />
                </VersionsDialog>
            )}
        </EventLine>
    )
}

/** What one change did to the description, line by line, read when it is opened. */
function Change({ url, entry }: { url: string; entry: number }) {
    const change = useQuery(descriptionChangeOptions(url, entry))
    if (change.error) return <ErrorText error={change.error} />
    if (!change.data) return <p className="text-sm text-muted">Loading…</p>
    return (
        <pre className="max-h-80 overflow-auto rounded-lg border border-line p-2 font-sans text-[13px] whitespace-pre-wrap">
            {lineChanges(change.data.oldValue, change.data.newValue).map((line, n) => (
                <div key={n} className={"px-1 " + lineLooks[line.change]}>
                    <span aria-hidden className="mr-2 select-none">
                        {marks[line.change]}
                    </span>
                    {line.change !== "same" && <span className="sr-only">{line.change} </span>}
                    {line.text}
                </div>
            ))}
        </pre>
    )
}
