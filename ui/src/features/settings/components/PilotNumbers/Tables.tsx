import type { AIRequestsBy } from "@kam/api"
import { dollars, tokens } from "../PilotSettings/providers"

// The numbers as tiles and as tables, with the words for what kam counts.

/** Requests by feature, provider, model or project, and by person, which has its id. */
type Group = Omit<AIRequestsBy, "kind"> & {
    kind: AIRequestsBy["kind"] | "person"
    id?: string
}

export const names: Record<string, string> = {
    chat: "Private chats",
    research: "Causes and plans",
    comment: "Answers in comments",
    slack: "Questions from Slack",
    item_summary: "Summaries of work items",
    project_summary: "Summaries of projects",
    help: "Asked for help",
    secret: "Contained a password",
    show: "Show a work item",
    find: "Search",
    comment_request: "Add a comment",
    change: "Change a work item",
    create: "Create work",
    report: "Report a problem",
    link: "Link a thread",
    unlink: "Unlink a thread",
    unsure: "Not understood",
}

export const share = (part: number, all: number) =>
    all ? Math.round((part / all) * 100) + "%" : "–"

export function Tiles({ rows }: { rows: [string, string][] }) {
    return (
        <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            {rows.map(([name, value]) => (
                <div key={name} className="rounded-lg border bg-panel px-4 py-3">
                    <dt className="text-muted">{name}</dt>
                    <dd className="text-2xl font-semibold">{value}</dd>
                </div>
            ))}
        </dl>
    )
}

/** Two columns: what, and how many. */
export function Counts({
    title,
    unit,
    rows,
}: {
    title: string
    unit: string
    rows: [string, number][]
}) {
    return (
        <table className="w-full max-w-lg">
            <thead>
                <tr className="border-b text-left text-muted">
                    <th className="py-1 font-normal">{title}</th>
                    <th className="py-1 text-right font-normal">{unit}</th>
                </tr>
            </thead>
            <tbody>
                {rows.map(([name, count]) => (
                    <tr key={name} className="border-b border-line">
                        <td className="py-1">{name}</td>
                        <td className="py-1 text-right tabular-nums">{count}</td>
                    </tr>
                ))}
            </tbody>
        </table>
    )
}

/** What the provider reported a group cost: for some of its requests, or none. */
function Cost({ group }: { group: Group }) {
    if (!group.priced) return <span className="text-muted">–</span>
    if (group.priced === group.requests) return <>{dollars(group.cost)}</>
    return (
        <span title={`Reported for ${group.priced} of ${group.requests} requests`}>
            {dollars(group.cost)}*
        </span>
    )
}

export function Groups({ title, rows }: { title: string; rows: Group[] }) {
    if (!rows.length) return null
    const priced = rows.some((one) => one.priced > 0)
    return (
        <table className="w-full">
            <thead>
                <tr className="border-b text-left text-muted">
                    <th className="py-1 font-normal">{title}</th>
                    <th className="py-1 text-right font-normal">Requests</th>
                    <th className="py-1 text-right font-normal">Failed</th>
                    <th className="py-1 text-right font-normal">Tokens</th>
                    {priced && <th className="py-1 text-right font-normal">Reported cost</th>}
                </tr>
            </thead>
            <tbody>
                {rows.map((one) => (
                    <tr key={one.id ?? one.name} className="border-b border-line">
                        <td className="py-1 break-all">
                            {(one.kind === "feature" && names[one.name]) || one.name}
                        </td>
                        <td className="py-1 text-right tabular-nums">{one.requests}</td>
                        <td className="py-1 text-right tabular-nums">{one.failed}</td>
                        <td
                            className="py-1 text-right tabular-nums"
                            title={`${one.inputTokens.toLocaleString()} in, ${one.outputTokens.toLocaleString()} out`}
                        >
                            {tokens(one.inputTokens + one.outputTokens)}
                        </td>
                        {priced && (
                            <td className="py-1 text-right tabular-nums">
                                <Cost group={one} />
                            </td>
                        )}
                    </tr>
                ))}
            </tbody>
        </table>
    )
}
