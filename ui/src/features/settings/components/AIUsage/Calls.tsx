import type { AIUsageCallsRow } from "@kam/api"
import { fullText } from "../../../../shared/lib/dates"
import { dollars, failures, nameOf, tokens } from "../PilotSettings/providers"

const seconds = (ms: number | null) => (ms == null ? "–" : (ms / 1000).toFixed(1) + " s")

function outcome(call: AIUsageCallsRow) {
    if (call.status === "stopped") return "Stopped"
    if (call.status === "failed") return failures[call.failure as keyof typeof failures] || "Failed"
    return "Done"
}

/** The newest calls, one row each. */
export function Calls({ calls }: { calls: AIUsageCallsRow[] }) {
    return (
        <section aria-labelledby="usage-calls" className="grid gap-2">
            <h3 id="usage-calls" className="font-semibold">
                Newest calls
            </h3>
            <div className="overflow-x-auto">
                <table className="w-full min-w-160">
                    <thead>
                        <tr className="border-b text-left text-muted">
                            <th className="py-1 font-normal">When</th>
                            <th className="py-1 font-normal">Model</th>
                            <th className="py-1 font-normal">Account</th>
                            <th className="py-1 font-normal">Outcome</th>
                            <th className="py-1 text-right font-normal">In</th>
                            <th className="py-1 text-right font-normal">Out</th>
                            <th className="py-1 text-right font-normal">Cost</th>
                            <th className="py-1 text-right font-normal">Took</th>
                        </tr>
                    </thead>
                    <tbody>
                        {calls.map((one) => (
                            <tr key={one.id} className="border-b border-line">
                                <td className="py-1 whitespace-nowrap">
                                    {one.createdAt && fullText(one.createdAt)}
                                </td>
                                <td className="py-1">
                                    {one.model}
                                    <small className="block text-xs text-muted">
                                        {nameOf(one.provider)}
                                        {one.effort && " · " + one.effort}
                                    </small>
                                </td>
                                <td className="py-1">{one.account || "Removed"}</td>
                                <td className="py-1">{outcome(one)}</td>
                                <td className="py-1 text-right tabular-nums">
                                    {one.inputTokens == null ? "–" : tokens(one.inputTokens)}
                                </td>
                                <td className="py-1 text-right tabular-nums">
                                    {one.outputTokens == null ? "–" : tokens(one.outputTokens)}
                                </td>
                                <td className="py-1 text-right tabular-nums">
                                    {one.cost == null ? "–" : dollars(one.cost)}
                                </td>
                                <td className="py-1 text-right tabular-nums">
                                    {seconds(one.durationMs)}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </section>
    )
}
