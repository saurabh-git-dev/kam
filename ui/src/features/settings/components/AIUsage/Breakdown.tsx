import type { UsageGroup } from "@kam/api"
import { useState } from "react"
import { Picker } from "../PilotSettings/Picker"
import { ProviderMark } from "../../../../shared/components/ModelSelect"
import { count, dollars, nameOf } from "../PilotSettings/providers"

const kinds = [
    { value: "model", label: "By model" },
    { value: "provider", label: "By provider" },
    { value: "account", label: "By account" },
    { value: "effort", label: "By effort" },
]

const label = (one: UsageGroup) => {
    if (one.kind === "provider") return nameOf(one.label)
    if (one.kind === "account") return one.label || "A removed account"
    if (one.kind === "effort") return one.label || "Default"
    return one.label
}

export function Breakdown({ groups, total }: { groups: UsageGroup[]; total: number }) {
    const [kind, setKind] = useState("model")
    const rows = groups.filter((one) => one.kind === kind)
    return (
        <section aria-labelledby="usage-breakdown" className="grid gap-2">
            <div className="flex items-center justify-between gap-3">
                <h3 id="usage-breakdown" className="font-semibold">
                    Breakdown
                </h3>
                <Picker label="Break down" value={kind} items={kinds} onChange={setKind} />
            </div>
            <table className="w-full">
                <thead>
                    <tr className="border-b text-left text-ink-faint">
                        <th className="py-1 font-normal">
                            {kinds
                                .find((one) => one.value === kind)!
                                .label.slice(3)
                                .replace(/^./, (c) => c.toUpperCase())}
                        </th>
                        <th className="py-1 text-right font-normal">Calls</th>
                        <th className="py-1 text-right font-normal">Failed</th>
                        <th className="py-1 text-right font-normal">Tokens</th>
                        <th className="py-1 text-right font-normal">Cost</th>
                        <th className="py-1 text-right font-normal">Share</th>
                    </tr>
                </thead>
                <tbody>
                    {rows.map((one) => (
                        <tr key={one.key} className="border-b border-line">
                            <td className="py-1">
                                <span className="flex items-center gap-2">
                                    {one.provider && <ProviderMark provider={one.provider} />}
                                    <span className="break-all">{label(one)}</span>
                                </span>
                            </td>
                            <td className="py-1 text-right tabular-nums">{one.calls}</td>
                            <td className="py-1 text-right tabular-nums">{one.failed}</td>
                            <td className="py-1 text-right tabular-nums">
                                {count(one.inputTokens + one.outputTokens)}
                            </td>
                            <td className="py-1 text-right tabular-nums">{dollars(one.cost)}</td>
                            <td className="py-1 text-right tabular-nums">
                                {total ? Math.round((one.cost / total) * 100) + "%" : "–"}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </section>
    )
}
