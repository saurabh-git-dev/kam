import type { ReactNode } from "react"
import { Badge } from "../../../../../shared/components/People"
import { More } from "../../../../settings/SettingsParts"

export type Match = { id: string; name: ReactNode; count?: string; byPilot: boolean }

/** Names of the other tracker, each with what it becomes here. Those the rules are sure of are folded away. */
export function Matches({
    title,
    about,
    open,
    matched,
    matchedTitle,
    children,
}: {
    title: string
    about: string
    open: Match[]
    matched: Match[]
    matchedTitle: string
    children: (match: Match) => ReactNode
}) {
    if (!open.length && !matched.length) return null
    const rows = (list: Match[]) => (
        <ul className="divide-y divide-line rounded-xl border bg-panel">
            {list.map((one) => (
                <li
                    key={one.id}
                    className="grid gap-x-4 gap-y-1.5 px-4 py-2.5 text-sm sm:grid-cols-2 sm:items-center"
                >
                    <span className="min-w-0 wrap-anywhere">
                        {one.name}
                        {one.count && <span className="text-ink-faint"> · {one.count}</span>}
                    </span>
                    <span className="flex min-w-0 items-center gap-2">
                        {children(one)}
                        {one.byPilot && <Badge>Pilot</Badge>}
                    </span>
                </li>
            ))}
        </ul>
    )
    return (
        <section aria-label={title} className="grid gap-2">
            <h4 className="font-semibold">{title}</h4>
            {open.length > 0 && (
                <>
                    <p className="text-sm text-ink-faint">{about}</p>
                    {rows(open)}
                </>
            )}
            {matched.length > 0 && <More title={matchedTitle}>{rows(matched)}</More>}
        </section>
    )
}
