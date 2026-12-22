import type { AISettingsAnswer, SaveAISettingsInput } from "@kam/api"
import { useQuery, type UseMutationResult } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { aISettingsOptions, saveAISettingsOptions } from "../../../../shared/api/hooks/pilot"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Advanced, Listed, SwitchRow } from "../../SettingsParts"
import { usePilotSettingsSave } from "../../hooks/usePilotSettingsSave"
import { BasicsSummary } from "./BasicsSummary"
import { ProviderOrder } from "./ProviderOrder"
import { Websites } from "./Websites"
import { tokens } from "./providers"
import { productName } from "../../../../shared/lib/product"

export function Basics() {
    const settings = useQuery(aISettingsOptions())
    const save = usePilotSettingsSave(saveAISettingsOptions())
    return (
        <Listed list={settings}>
            {(d) => (
                <div className="grid gap-8">
                    <BasicsSummary settings={d} />
                    <div className="overflow-hidden rounded-xl border border-line bg-panel">
                        <SwitchRow
                            name={`Use AI in this ${productName}`}
                            about={
                                d.hasProvider
                                    ? "Summaries, private chats, answers in comments and /pilot ask in Slack."
                                    : "Set up an AI provider first."
                            }
                            checked={d.enabled && d.hasProvider}
                            disabled={save.isPending || !d.hasProvider}
                            onChange={(enabled) =>
                                save.mutate({
                                    enabled,
                                    personDailyTokens: d.personDailyTokens,
                                    monthlyTokens: d.monthlyTokens,
                                })
                            }
                        />
                    </div>
                    <ProviderOrder />
                    <Limits settings={d} save={save} />
                    <p className="text-muted">
                        {productName} sends the work items and wiki pages that an answer needs to
                        the AI provider. Likely passwords and keys are left out first. Each project
                        decides about itself under Project settings → AI access.
                    </p>
                </div>
            )}
        </Listed>
    )
}

function Limits({
    settings: d,
    save,
}: {
    settings: AISettingsAnswer
    save: UseMutationResult<void, Error, SaveAISettingsInput>
}) {
    return (
        <form
            className="grid gap-4"
            key={[
                d.personDailyTokens,
                d.monthlyTokens,
                d.webMode,
                d.webSites,
                d.archivedDays,
            ].join()}
            onSubmit={(event) => {
                event.preventDefault()
                const form = new FormData(event.currentTarget)
                const count = (name: string) => Math.round(Number(form.get(name)))
                save.mutate({
                    enabled: d.enabled,
                    personDailyTokens: count("person"),
                    monthlyTokens: count("month"),
                    webMode: form.get("webMode") as SaveAISettingsInput["webMode"],
                    webSites: String(form.get("webSites") ?? d.webSites.join("\n")).split(/[\s,]+/),
                    archivedDays: count("archivedDays") || d.archivedDays,
                })
            }}
        >
            <h3 className="font-semibold">Limits</h3>
            <div className="flex flex-wrap gap-4">
                <Count
                    name="person"
                    label="Per person, per day (tokens)"
                    value={d.personDailyTokens}
                />
                <Count
                    name="month"
                    label={`For this ${productName}, per month (tokens)`}
                    value={d.monthlyTokens}
                />
            </div>
            <p className="text-muted">
                {tokens(d.usage.reduce((sum, row) => sum + row.tokens, 0))} used this month. The
                limits count input and output tokens, cached input included. What they cost is on
                your provider's bill.
            </p>
            <Advanced className="" title="Websites" keepMounted>
                <Websites mode={d.webMode} sites={d.webSites} />
            </Advanced>
            <Advanced className="" title="Archived chats" keepMounted>
                <div className="grid gap-2">
                    <Count
                        name="archivedDays"
                        label="Delete after this many days unopened"
                        value={d.archivedDays}
                        min={1}
                        max={3650}
                    />
                    <p className="text-muted">
                        Summaries and answers given elsewhere, such as in Slack, are kept as each
                        person's archived chats. Those that someone continued are kept like any
                        other chat.
                    </p>
                </div>
            </Advanced>
            <Button type="submit" className="justify-self-start" disabled={save.isPending}>
                {save.isPending ? "Saving…" : "Save changes"}
            </Button>
            <ErrorText error={save.error} />
            {save.isSuccess && <p role="status">Saved</p>}
        </form>
    )
}

function Count({
    name,
    label,
    value,
    min = 0,
    max = 100000000000,
}: {
    name: string
    label: string
    value: number
    min?: number
    max?: number
}) {
    return (
        <label>
            {label}
            <input
                name={name}
                type="number"
                required
                min={min}
                max={max}
                step="1"
                defaultValue={value}
            />
        </label>
    )
}
