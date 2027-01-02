import type { UsageAnswer, UsageRequest } from "@kam/api"
import { useState } from "react"
import { keepPreviousData, useQuery } from "@tanstack/react-query"
import { usageOptions } from "../../../../shared/api/hooks/ai"
import { Listed, Section } from "../../SettingsParts"
import { Bars } from "../PilotUsage/Bars"
import { Filter, periods } from "../PilotSettings/Filter"
import { Picker } from "../PilotSettings/Picker"
import { ProviderMark } from "../../../../shared/components/ModelSelect"
import { count as tokens, dollars, nameOf } from "../PilotSettings/providers"
import { Breakdown } from "./Breakdown"
import { Calls } from "./Calls"
import { Headline } from "./Headline"
import { TokenTypes } from "./TokenTypes"

type Measure = "cost" | "tokens" | "calls"

const formats: Record<Measure, (n: number) => string> = {
    cost: dollars,
    tokens,
    calls: (n) => n.toLocaleString(),
}

const measures = [
    { value: "cost", label: "Cost" },
    { value: "tokens", label: "Tokens" },
    { value: "calls", label: "Calls" },
]

/** Every call to every provider, as the AI service wrote it down. Who asked is in Pilot usage. */
export function AIUsage() {
    const [filter, setFilter] = useState<UsageRequest>({ days: 30 })
    const usage = useQuery({ ...usageOptions(filter), placeholderData: keepPreviousData })
    const set = (change: Partial<UsageRequest>) => setFilter({ ...filter, ...change })
    const choices = (kind: string) =>
        (usage.data?.choices ?? [])
            .filter(
                (one) =>
                    one.kind === kind &&
                    (!filter.provider || kind === "provider" || one.provider === filter.provider),
            )
            .map((one) => ({
                value: one.key,
                label: kind === "provider" ? nameOf(one.label) : one.label,
                icon: <ProviderMark provider={kind === "provider" ? one.key : one.provider} />,
            }))
    return (
        <Section
            title="AI usage"
            about="Every call to an AI provider: what it used and what it cost, by the prices in each provider's models registry."
        >
            <div className="grid gap-8 text-sm">
                <div
                    role="group"
                    aria-label="Filters"
                    className="flex flex-wrap items-center gap-2"
                >
                    <Picker
                        label="Period"
                        value={String(filter.days)}
                        items={periods}
                        onChange={(days) => set({ days: Number(days) })}
                    />
                    <Filter
                        label="Provider"
                        every="All providers"
                        value={filter.provider}
                        items={choices("provider")}
                        onChange={(provider) => setFilter({ days: filter.days, provider })}
                    />
                    <Filter
                        label="Account"
                        every="All accounts"
                        value={filter.account}
                        items={choices("account")}
                        onChange={(account) => set({ account })}
                    />
                    <Filter
                        label="Model"
                        every="All models"
                        value={filter.model}
                        items={choices("model")}
                        onChange={(model) => set({ model })}
                    />
                </div>
                <Listed list={usage}>
                    {(data) => <Report data={data} days={filter.days ?? 30} />}
                </Listed>
            </div>
        </Section>
    )
}

function Report({ data, days }: { data: UsageAnswer; days: number }) {
    const [measure, setMeasure] = useState<Measure>("cost")
    if (data.totals.calls === 0) return <p className="text-ink-faint">No calls in this time.</p>
    return (
        <>
            <Headline now={data.totals} before={data.previous} days={days} />
            <section className="grid gap-2">
                <div className="flex justify-end">
                    <Picker
                        label="Measure"
                        value={measure}
                        items={measures}
                        onChange={(value) => setMeasure(value as Measure)}
                    />
                </div>
                <Bars
                    title={measures.find((one) => one.value === measure)!.label}
                    format={formats[measure]}
                    counted={["call", "calls"]}
                    days={data.daily.map((one) => ({
                        day: one.day ?? "",
                        value: one[measure],
                        count: one.calls,
                    }))}
                />
            </section>
            <TokenTypes totals={data.totals} />
            <Breakdown groups={data.groups} total={data.totals.cost} />
            <Calls calls={data.calls} />
        </>
    )
}
