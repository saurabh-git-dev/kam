import { Fragment, useMemo, useState } from "react"
import { diff, linesOf, wordsOf, type Change } from "./textDiff"

const around = 2

/** What changed between two texts, line by line. Parts that stayed the same are folded. */
export function TextChanges({ from, to }: { from: string; to: string }) {
    const changes = useMemo(() => diff(linesOf(from), linesOf(to)), [from, to])
    if (!changes.some((one) => one.kind !== "same"))
        return <p className="text-sm text-muted">The text is the same.</p>
    return (
        <div className="overflow-hidden rounded-lg border text-sm/relaxed">
            {changes.map((change, i) => {
                const next = changes[i + 1]
                if (change.kind === "same")
                    return (
                        <Same
                            key={i}
                            lines={change.items}
                            first={i === 0}
                            last={i === changes.length - 1}
                        />
                    )
                // The removed lines and the lines in their place are shown together.
                if (change.kind === "added" && changes[i - 1]?.kind === "removed") return null
                const added =
                    change.kind === "added"
                        ? change.items
                        : next?.kind === "added"
                          ? next.items
                          : []
                const removed = change.kind === "removed" ? change.items : []
                return <Replaced key={i} removed={removed} added={added} />
            })}
        </div>
    )
}

function Same({ lines, first, last }: { lines: string[]; first: boolean; last: boolean }) {
    const [open, setOpen] = useState(false)
    const top = first ? 0 : around
    const bottom = last ? 0 : around
    if (open || lines.length <= top + bottom + 1)
        return lines.map((line, i) => (
            <Line key={i} sign=" " parts={[{ kind: "same", items: [line] }]} />
        ))
    return (
        <>
            {lines.slice(0, top).map((line, i) => (
                <Line key={i} sign=" " parts={[{ kind: "same", items: [line] }]} />
            ))}
            <button
                type="button"
                className="block w-full bg-sidebar px-3 py-1 text-left text-xs text-muted hover:text-foreground"
                onClick={() => setOpen(true)}
            >
                Show {lines.length - top - bottom} unchanged lines
            </button>
            {lines.slice(lines.length - bottom).map((line, i) => (
                <Line key={"end" + i} sign=" " parts={[{ kind: "same", items: [line] }]} />
            ))}
        </>
    )
}

/** Whether two lines have enough in common to show as one changed line. Others are easier to read on their own. */
function close(pair: Change[] | null | undefined) {
    if (!pair) return false
    const size = (kind?: Change["kind"]) =>
        pair
            .filter((one) => !kind || one.kind === kind)
            .reduce((sum, one) => sum + one.items.join("").length, 0)
    return size("same") * 2.5 > size()
}

function Replaced({ removed, added }: { removed: string[]; added: string[] }) {
    const pairs = removed.map((line, i) =>
        added[i] === undefined || line.length + added[i].length > 20_000
            ? null
            : diff(wordsOf(line), wordsOf(added[i])),
    )
    return (
        <>
            {removed.map((line, i) => (
                <Line
                    key={"-" + i}
                    sign="-"
                    parts={
                        close(pairs[i])
                            ? pairs[i]!.filter((one) => one.kind !== "added")
                            : [{ kind: "same", items: [line] }]
                    }
                />
            ))}
            {added.map((line, i) => (
                <Line
                    key={"+" + i}
                    sign="+"
                    parts={
                        close(pairs[i])
                            ? pairs[i]!.filter((one) => one.kind !== "removed")
                            : [{ kind: "same", items: [line] }]
                    }
                />
            ))}
        </>
    )
}

function Line({ sign, parts }: { sign: " " | "+" | "-"; parts: Change[] }) {
    const tone = { " ": "", "+": "bg-green-500/10", "-": "bg-red-500/10" }[sign]
    return (
        <div className={"flex gap-2 px-3 py-0.5 " + tone}>
            <span className="w-3 shrink-0 text-muted select-none" aria-hidden>
                {sign}
            </span>
            <span className="min-w-0 flex-1 wrap-anywhere whitespace-pre-wrap">
                {sign !== " " && (
                    <span className="sr-only">{sign === "+" ? "Added: " : "Removed: "}</span>
                )}
                {parts.map((part, i) => (
                    <Fragment key={i}>
                        {part.kind === "same" ? (
                            part.items.join("") || "\u00a0"
                        ) : (
                            <mark
                                className={
                                    "rounded-sm px-px text-inherit " +
                                    (part.kind === "added" ? "bg-green-500/30" : "bg-red-500/30")
                                }
                            >
                                {part.items.join("")}
                            </mark>
                        )}
                    </Fragment>
                ))}
            </span>
        </div>
    )
}
