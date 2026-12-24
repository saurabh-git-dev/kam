import type { NumbersAnswer, NumbersRequest } from "@kam/api"
import { useState } from "react"
import { keepPreviousData, useQuery } from "@tanstack/react-query"
import { numbersOptions, numbersByPersonOptions } from "../../shared/api/hooks/pilot"
import { Listed } from "./SettingsParts"
import { dollars, tokens } from "./components/PilotSettings/providers"
import { Bars } from "./components/PilotNumbers/Bars"
import { People } from "./components/PilotNumbers/People"
import { Ratings } from "./components/PilotNumbers/Ratings"
import { Counts, Groups, names, share, Tiles } from "./components/PilotNumbers/Tables"
import { Unclear } from "./components/PilotNumbers/Unclear"
import { productName } from "../../shared/lib/product"
import { Filter, periods } from "./components/PilotSettings/Filter"
import { Picker } from "./components/PilotSettings/Picker"

const taskNames: Record<string, string> = {
    chat: "Chats",
    summary: "Summaries",
    general: "Other questions",
}

const features = ["chat", "research", "comment", "slack", "item_summary", "project_summary"]

export function PilotNumbers() {
    const [filter, setFilter] = useState<NumbersRequest>({ days: 30 })
    const numbers = useQuery({ ...numbersOptions(filter), placeholderData: keepPreviousData })
    const people = useQuery({
        ...numbersByPersonOptions({ days: filter.days }),
        placeholderData: keepPreviousData,
    })
    const set = (change: Partial<NumbersRequest>) => setFilter({ ...filter, ...change })
    const of = (kind: string) =>
        (numbers.data?.by ?? [])
            .filter((one) => one.kind === kind && one.name)
            .map((one) => ({ value: one.name, label: one.name }))
    return (
        <div className="space-y-8">
            <div role="group" aria-label="Filters" className="flex flex-wrap items-center gap-2">
                <Picker
                    label="Period"
                    value={String(filter.days)}
                    items={periods}
                    onChange={(days) => set({ days: Number(days) })}
                />
                <Filter
                    label="Where it was asked"
                    every="Everywhere"
                    value={filter.feature}
                    items={features.map((one) => ({ value: one, label: names[one] }))}
                    onChange={(feature) => set({ feature })}
                />
                <Filter
                    label="Setting"
                    every="All settings"
                    value={filter.task}
                    items={Object.entries(taskNames).map(([value, label]) => ({ value, label }))}
                    onChange={(task) => set({ task: task as NumbersRequest["task"] })}
                />
                <Filter
                    label="Model"
                    every="All models"
                    value={filter.model}
                    items={of("model")}
                    onChange={(model) => set({ model })}
                />
                <Filter
                    label="Project"
                    every="All projects"
                    value={filter.project}
                    items={of("project")}
                    onChange={(project) => set({ project })}
                />
                <Filter
                    label="Person"
                    every="Everyone"
                    value={filter.person}
                    items={(people.data ?? []).map((one) => ({ value: one.id, label: one.name }))}
                    onChange={(person) => set({ person })}
                />
            </div>
            <Listed list={numbers}>{(data) => <Parts data={data} filter={filter} />}</Listed>
        </div>
    )
}

function Parts({ data, filter }: { data: NumbersAnswer; filter: NumbersRequest }) {
    const sum = (key: "requests" | "failed" | "tokens") =>
        data.daily.reduce((all, day) => all + day[key], 0)
    const count = (topic: string, name: string) =>
        data.counts.find((one) => one.topic === topic && one.name === name)?.count ?? 0
    const requests = sum("requests")
    const understood = count("slack", "understood")
    const messages = understood + count("slack", "unsure")
    const made = count("suggestion", "made")
    // Every call of a request counts once under its model. A model without a price has no cost.
    const models = data.by.filter((one) => one.kind === "model")
    const cost = models.reduce((all, one) => all + one.cost, 0)
    return (
        <>
            <section className="space-y-4">
                <h3 className="font-semibold">AI</h3>
                <Tiles
                    rows={[
                        ["Requests", requests.toLocaleString()],
                        ["Tokens", tokens(sum("tokens"))],
                        ["Failed", share(sum("failed"), requests)],
                        ["Cost", dollars(cost)],
                    ]}
                />
                {requests > 0 && (
                    <Bars
                        title="Tokens"
                        format={tokens}
                        counted={["request", "requests"]}
                        days={data.daily.map((one) => ({
                            day: one.day,
                            value: one.tokens,
                            count: one.requests,
                        }))}
                    />
                )}
                <Groups
                    title="What it was used for"
                    rows={data.by.filter((one) => one.kind === "feature")}
                />
                <Groups
                    title="By project"
                    rows={data.by
                        .filter((one) => one.kind === "project")
                        .map((one) => ({ ...one, name: one.name || "Chats and other projects" }))}
                />
                <People filter={filter} />
                <Groups
                    title="By setting"
                    rows={data.by
                        .filter((one) => one.kind === "task")
                        .map((one) => ({ ...one, name: taskNames[one.name] ?? one.name }))}
                />
                <Groups title="By model" rows={models} />
            </section>
            <Ratings ratings={data.ratings} notes={data.notes} />
            <section className="space-y-4">
                <h3 className="font-semibold">Suggested changes</h3>
                <Tiles
                    rows={[
                        ["Suggested", made.toLocaleString()],
                        ["Applied", share(count("suggestion", "applied"), made)],
                        ["Dismissed", share(count("suggestion", "dismissed"), made)],
                        ["Undone", share(count("suggestion", "undone"), made)],
                    ]}
                />
            </section>
            <section className="space-y-4">
                <div>
                    <h3 className="font-semibold">Messages to Pilot in Slack</h3>
                    <p className="text-muted">
                        {productName} understands these by rules, without AI. Counted since this
                        page exists.
                    </p>
                </div>
                <Tiles
                    rows={[
                        ["Messages", messages.toLocaleString()],
                        ["Understood", share(understood, messages)],
                        ["Not understood", share(count("slack", "unsure"), messages)],
                        ["Undone afterwards", count("slack", "undone").toLocaleString()],
                    ]}
                />
                {messages > 0 && (
                    <Counts
                        title="What people wanted"
                        unit="Messages"
                        rows={data.counts
                            .filter((one) => one.topic === "request")
                            .map((one) => [
                                names[one.name === "comment" ? "comment_request" : one.name] ??
                                    one.name,
                                one.count,
                            ])}
                    />
                )}
                <Unclear messages={data.unclear} />
            </section>
        </>
    )
}
