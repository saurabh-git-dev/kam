import type { Advice, SessionFacts } from "@kam/api"
import { Badge, cn, Skeleton } from "@kam/ui"
import { Check } from "@kam/ui/icons"
import { useEffect, useState, type ReactNode } from "react"
import { dollars } from "../../../settings/components/PilotSettings/providers"
import { chatTitle } from "../../chatTitle"
import { SubState } from "./SubState"
import { kinds, lineOf, ranFor } from "./states"

const cardClass = cn(
    "grid w-full grid-cols-[auto_minmax(0,1fr)_auto] items-baseline gap-x-2 gap-y-0.5 rounded-lg border border-line bg-panel px-3 py-2 text-left text-[13px] hover:bg-soft focus-visible:outline-2 focus-visible:outline-(--link)",
)

function Shell({
    mark,
    title,
    kind,
    facts,
    line,
    open,
}: {
    mark: ReactNode
    title: string
    kind: string
    facts?: string
    line?: string
    open: () => void
}) {
    return (
        <button type="button" className={cardClass} onClick={open}>
            <span className="relative top-0.5">{mark}</span>
            <span className="truncate font-medium">{title}</span>
            <span className="flex items-center gap-2 text-xs whitespace-nowrap text-muted">
                <Badge variant="outline">{kind}</Badge>
                {facts}
            </span>
            {line && <span className="col-span-2 col-start-2 truncate text-muted">{line}</span>}
        </button>
    )
}

/** Counts on while a sub session works, so its card shows the time without a new read. */
function useNow(running: boolean) {
    const [now, setNow] = useState(Date.now)
    useEffect(() => {
        if (!running) return
        const timer = setInterval(() => setNow(Date.now()), 1000)
        return () => clearInterval(timer)
    }, [running])
    return now
}

/** One sub session or collector in the answer that started it: how it stands, its task and one line about it. */
export function SubCard({ sub, open }: { sub: SessionFacts; open: () => void }) {
    const now = useNow(sub.state === "working")
    const cost = sub.cost > 0 ? " · " + dollars(sub.cost) : ""
    return (
        <Shell
            mark={<SubState state={sub.state} />}
            title={chatTitle(sub.title)}
            kind={kinds[sub.kind]}
            facts={ranFor(sub, now) + cost}
            line={lineOf(sub)}
            open={open}
        />
    )
}

/** A sub session the list no longer has, or has not read yet. */
export function MissingCard({ loading }: { loading: boolean }) {
    if (loading) return <Skeleton className="h-13 w-full rounded-lg" />
    return (
        <p className="rounded-lg border border-dashed border-line px-3 py-2 text-[13px] text-muted">
            This sub session is no longer there.
        </p>
    )
}

/** One question to the advisor: a question and an answer, not a session. */
export function AdviceCard({
    advice,
    running,
    failed,
    open,
}: {
    advice: Advice
    running?: boolean
    failed?: boolean
    open: () => void
}) {
    const state = running ? "working" : failed ? "failed" : "done"
    return (
        <Shell
            mark={
                state === "done" ? (
                    <Check size={14} aria-label="Answered" className="text-muted" />
                ) : (
                    <SubState state={state} />
                )
            }
            title={advice.question}
            kind="Advisor"
            line={running ? "Thinking it over…" : failed ? "It gave no advice." : advice.answer}
            open={open}
        />
    )
}
