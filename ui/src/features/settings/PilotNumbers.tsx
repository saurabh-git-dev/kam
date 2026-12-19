import type { NumbersAnswer } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { numbersOptions } from "../../shared/api/hooks/pilot"
import { Listed } from "./SettingsParts"
import { dollars, tokens } from "./components/PilotSettings/providers"
import { Bars } from "./components/PilotNumbers/Bars"
import { People } from "./components/PilotNumbers/People"
import { Ratings } from "./components/PilotNumbers/Ratings"
import { Counts, Groups, names, share, Tiles } from "./components/PilotNumbers/Tables"
import { Unclear } from "./components/PilotNumbers/Unclear"
import { productName } from "../../shared/lib/product"

// What Pilot is used for and how well it works.

export function PilotNumbers() {
    const [days, setDays] = useState(30)
    const numbers = useQuery(numbersOptions(days))
    return (
        <div className="space-y-8">
            <label className="flex items-center gap-2">
                <span className="shrink-0">Show the last</span>
                <select
                    className="w-auto!"
                    value={days}
                    onChange={(event) => setDays(Number(event.target.value))}
                >
                    <option value={7}>7 days</option>
                    <option value={30}>30 days</option>
                    <option value={90}>90 days</option>
                    <option value={365}>year</option>
                </select>
            </label>
            <Listed list={numbers}>{(data) => <Parts data={data} days={days} />}</Listed>
        </div>
    )
}

function Parts({ data, days }: { data: NumbersAnswer; days: number }) {
    const sum = (key: "requests" | "failed" | "tokens") =>
        data.daily.reduce((all, day) => all + day[key], 0)
    const count = (topic: string, name: string) =>
        data.counts.find((one) => one.topic === topic && one.name === name)?.count ?? 0
    const requests = sum("requests")
    const understood = count("slack", "understood")
    const messages = understood + count("slack", "unsure")
    const made = count("suggestion", "made")
    // Only some providers report what a call cost.
    const providers = data.by.filter((one) => one.kind === "provider")
    const priced = providers.reduce((all, one) => all + one.priced, 0)
    const cost = providers.reduce((all, one) => all + one.cost, 0)
    return (
        <>
            <section className="space-y-4">
                <h3 className="font-semibold">AI</h3>
                <Tiles
                    rows={[
                        ["Requests", requests.toLocaleString()],
                        ["Tokens", tokens(sum("tokens"))],
                        ["Failed", share(sum("failed"), requests)],
                        ...(priced > 0
                            ? [["Reported cost", dollars(cost)] as [string, string]]
                            : []),
                    ]}
                />
                {requests > 0 && <Bars days={data.daily} />}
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
                <People days={days} />
                <Groups
                    title="By provider"
                    // Calls from before kam recorded the provider have none.
                    rows={providers.map((one) => ({ ...one, name: one.name || "Not recorded" }))}
                />
                <Groups
                    title="By model"
                    rows={data.by
                        .filter((one) => one.kind === "model")
                        .map((one) => ({ ...one, name: one.name || "No answer" }))}
                />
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
