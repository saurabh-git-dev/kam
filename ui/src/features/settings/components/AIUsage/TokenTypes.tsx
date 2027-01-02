import { cn } from "@kam/ui"
import type { AIUsageTotalsRow } from "@kam/api"
import { count as amount, dollars } from "../PilotSettings/providers"

/** Where the tokens and the money went: fresh input, the cache, the output and the tools the provider ran. */
export function TokenTypes({ totals: t }: { totals: AIUsageTotalsRow }) {
    const rows: [string, number, number, string][] = [
        ["Input", t.freshTokens, t.freshCost, "bg-primary"],
        ["Read from the cache", t.cacheReadTokens, t.cacheReadCost, "bg-emerald-500"],
        ["Written to the cache", t.cacheWriteTokens, t.cacheWriteCost, "bg-amber-500"],
        ["Output", t.outputTokens, t.outputCost, "bg-sky-500"],
    ]
    const all = rows.reduce((sum, [, count]) => sum + count, 0)
    return (
        <section aria-labelledby="token-types" className="grid gap-2">
            <h3 id="token-types" className="font-semibold">
                Token types
            </h3>
            <div aria-hidden className="flex h-3 overflow-hidden rounded-full bg-hover">
                {rows.map(([name, count, , colour]) => (
                    <span key={name} className={colour} style={{ flexGrow: count / (all || 1) }} />
                ))}
            </div>
            <table className="w-full table-fixed">
                <colgroup>
                    <col />
                    <col className="w-32" />
                    <col className="w-32" />
                </colgroup>
                <thead>
                    <tr className="border-b text-left text-ink-faint">
                        <th className="py-1 font-normal">Type</th>
                        <th className="py-1 text-right font-normal">Tokens</th>
                        <th className="py-1 text-right font-normal">Cost</th>
                    </tr>
                </thead>
                <tbody>
                    {rows.map(([name, count, cost, colour]) => (
                        <tr key={name} className="border-b border-line">
                            <td className="flex items-center gap-2 py-1">
                                <span aria-hidden className={cn("size-2 rounded-full", colour)} />
                                {name}
                            </td>
                            <td className="py-1 text-right tabular-nums">{amount(count)}</td>
                            <td className="py-1 text-right tabular-nums">{dollars(cost)}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
            <ToolCalls totals={t} />
        </section>
    )
}

/** The tools the provider ran, such as web search, which are counted by the call and priced on top of the tokens. */
function ToolCalls({ totals: t }: { totals: AIUsageTotalsRow }) {
    const rows: [string, number][] = [
        ["Web searches", t.webSearches],
        ["Web pages read", t.webFetches],
    ]
    if (!t.webSearches && !t.webFetches && !t.toolCost) return null
    return (
        <table aria-label="Tool calls" className="mt-2 w-full table-fixed">
            <colgroup>
                <col />
                <col className="w-32" />
                <col className="w-32" />
            </colgroup>
            <thead>
                <tr className="border-b text-left text-ink-faint">
                    <th className="py-1 font-normal">Tool</th>
                    <th className="py-1 text-right font-normal">Calls</th>
                    <th className="py-1 text-right font-normal">Cost</th>
                </tr>
            </thead>
            <tbody>
                {rows.map(([name, calls], at) => (
                    <tr key={name} className="border-b border-line">
                        <td className="py-1">{name}</td>
                        <td className="py-1 text-right tabular-nums">{amount(calls)}</td>
                        {at === 0 && (
                            <td
                                rowSpan={rows.length}
                                className="py-1 text-right align-middle tabular-nums"
                            >
                                {dollars(t.toolCost)}
                            </td>
                        )}
                    </tr>
                ))}
            </tbody>
        </table>
    )
}
