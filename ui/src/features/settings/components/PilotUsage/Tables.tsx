import type { RequestsBy } from "@kam/api"
import { count as tokens, dollars } from "../PilotSettings/providers"

type Group = Omit<RequestsBy, "kind"> & {
    kind: RequestsBy["kind"] | "person"
    id?: string
}

/** The names of the groups of requests: by mode and by the surface they were asked on. */
export const groupNames: Partial<Record<RequestsBy["kind"], Record<string, string>>> = {
    mode: { normal: "Normal", research: "Research" },
    role: {
        chat: "Chat model",
        main: "Main",
        collector: "Collectors",
        advisor: "Advisor",
    },
    question: {
        "": "Not said",
        greeting: "Greeting",
        lookup: "Lookup",
        list: "List",
        change: "Change",
        reminder: "Reminder or memory",
        earlier: "Earlier talk",
        investigation: "Investigation",
        planning: "Planning",
    },
    surface: {
        chat: "Chats",
        summary: "Summaries",
        cause: "Causes",
        plan: "Plans",
        slack: "Slack",
        comment: "Comments",
        reminder: "Reminders",
    },
}

/** The name of a group, or its own when kam has none for it. */
export const groupName = (kind: Group["kind"], name: string) =>
    (kind !== "person" && groupNames[kind]?.[name]) || name

/** What people asked Pilot for in Slack. */
export const slackRequestNames: Record<string, string> = {
    help: "Asked for help",
    secret: "Contained a password",
    show: "Show a work item",
    find: "Search",
    comment_request: "Add a comment",
    change: "Change a work item",
    create: "Create work",
    report: "Report a problem",
    link: "Sync a thread",
    unlink: "Stop syncing a thread",
    unsure: "Not understood",
}

export const share = (part: number, all: number) =>
    all ? Math.round((part / all) * 100) + "%" : "–"

export function Tiles({ rows }: { rows: [string, string][] }) {
    return (
        <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            {rows.map(([name, value]) => (
                <div key={name} className="rounded-lg border bg-panel px-4 py-3">
                    <dt className="text-ink-faint">{name}</dt>
                    <dd className="text-2xl font-semibold">{value}</dd>
                </div>
            ))}
        </dl>
    )
}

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
                <tr className="border-b text-left text-ink-faint">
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

function Cost({ group }: { group: Group }) {
    // A model without a price has no cost.
    if (!group.priced) return <span className="text-ink-faint">–</span>
    return <>{dollars(group.cost)}</>
}

export function Groups({ title, rows }: { title: string; rows: Group[] }) {
    if (!rows.length) return null
    const priced = rows.some((one) => one.priced > 0)
    return (
        <table className="w-full">
            <thead>
                <tr className="border-b text-left text-ink-faint">
                    <th className="py-1 font-normal">{title}</th>
                    <th className="py-1 text-right font-normal">Requests</th>
                    <th className="py-1 text-right font-normal">Failed</th>
                    <th className="py-1 text-right font-normal">Tokens</th>
                    {priced && <th className="py-1 text-right font-normal">Cost</th>}
                </tr>
            </thead>
            <tbody>
                {rows.map((one) => (
                    <tr key={one.id ?? one.name} className="border-b border-line">
                        <td className="py-1 break-all">{groupName(one.kind, one.name)}</td>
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
