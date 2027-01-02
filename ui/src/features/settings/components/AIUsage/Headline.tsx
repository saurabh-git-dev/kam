import type { AIUsageTotalsRow } from "@kam/api"
import { count, dollars } from "../PilotSettings/providers"

/** How much more or less than the same time before, or nothing when there was nothing to compare with. */
function change(now: number, before: number) {
    if (!before) return undefined
    const part = Math.round(((now - before) / before) * 100)
    return (part > 0 ? "+" : "") + part + "%"
}

const all = (t: AIUsageTotalsRow) =>
    t.freshTokens + t.cacheReadTokens + t.cacheWriteTokens + t.outputTokens

export function Headline({
    now,
    before,
    days,
}: {
    now: AIUsageTotalsRow
    before: AIUsageTotalsRow
    days: number
}) {
    const speed = now.timedMs
        ? count(Math.round(now.timedOutput / (now.timedMs / 1000))) + "/s"
        : "–"
    const tiles: [string, string, string | undefined][] = [
        ["Cost", dollars(now.cost), change(now.cost, before.cost)],
        ["Calls", now.calls.toLocaleString(), change(now.calls, before.calls)],
        ["Tokens", count(all(now)), change(all(now), all(before))],
        ["Failed", now.calls ? Math.round((now.failed / now.calls) * 100) + "%" : "–", undefined],
        ["Saved by the cache", dollars(now.cacheSavings), undefined],
        ["Output speed", speed, undefined],
    ]
    const span = days === 1 ? "yesterday" : "the " + days + " days before"
    return (
        <section aria-label="Totals" className="grid gap-2">
            <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                {tiles.map(([name, value, delta]) => (
                    <div key={name} className="rounded-lg border bg-panel px-4 py-3">
                        <dt className="text-ink-faint">{name}</dt>
                        <dd className="text-2xl font-semibold">{value}</dd>
                        {delta && (
                            <dd className="text-xs text-ink-faint">{delta + " on " + span}</dd>
                        )}
                    </div>
                ))}
            </dl>
            {(now.unpriced > 0 || now.unreported > 0) && (
                <p className="text-ink-faint">
                    {now.unpriced > 0 &&
                        now.unpriced + " calls had a model without a price, so they have no cost. "}
                    {now.unreported > 0 &&
                        now.unreported + " calls got no token counts from the provider."}
                </p>
            )}
        </section>
    )
}
