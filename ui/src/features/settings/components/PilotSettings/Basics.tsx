import type { SettingsAnswer, SaveSettingsInput } from "@kam/api"
import { useQuery, type UseMutationResult } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { pilotSettingsOptions, savePilotSettingsOptions } from "../../../../shared/api/hooks/pilot"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Advanced, Listed, SwitchRow } from "../../SettingsParts"
import { usePilotSettingsSave } from "../../hooks/usePilotSettingsSave"
import { BasicsSummary } from "./BasicsSummary"
import { Websites } from "./Websites"
import { dollars } from "./providers"
import { productName } from "../../../../shared/lib/product"

export function Basics() {
    const settings = useQuery(pilotSettingsOptions())
    const save = usePilotSettingsSave(savePilotSettingsOptions())
    return (
        <Listed list={settings}>
            {(d) => (
                <div className="grid gap-8">
                    <BasicsSummary settings={d} />
                    <div className="overflow-hidden rounded-xl border border-line bg-panel">
                        <SwitchRow
                            name={`Use Pilot in this ${productName}`}
                            about={
                                d.hasProvider
                                    ? "Summaries, private chats, answers in comments and /pilot ask in Slack."
                                    : "Set up an AI provider first."
                            }
                            checked={d.enabled && d.hasProvider}
                            disabled={save.isPending || !d.hasProvider}
                            onChange={(enabled) => save.mutate({ ...allowances(d), enabled })}
                        />
                    </div>
                    <Limits settings={d} save={save} />
                    <p className="text-ink-faint">
                        {productName} sends the work items and wiki pages that an answer needs to
                        the AI provider. Likely passwords and keys are left out first. Each project
                        decides about itself under Project settings → Pilot.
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
    settings: SettingsAnswer
    save: UseMutationResult<void, Error, SaveSettingsInput>
}) {
    return (
        <form
            className="grid gap-4"
            key={[
                d.personDailyAllowance,
                d.personMonthlyAllowance,
                d.teamMonthlyAllowance,
                d.webMode,
                d.webSites,
                d.archivedDays,
            ].join()}
            onSubmit={(event) => {
                event.preventDefault()
                const form = new FormData(event.currentTarget)
                const count = (name: string) => Math.round(Number(form.get(name)))
                // An empty allowance is no limit.
                const money = (name: string) => {
                    const text = String(form.get(name)).trim()
                    return text === "" ? undefined : Number(text)
                }
                save.mutate({
                    enabled: d.enabled,
                    personDailyAllowance: money("personDay"),
                    personMonthlyAllowance: money("personMonth"),
                    teamMonthlyAllowance: money("teamMonth"),
                    webMode: form.get("webMode") as SaveSettingsInput["webMode"],
                    webSites: String(form.get("webSites") ?? d.webSites.join("\n")).split(/[\s,]+/),
                    archivedDays: count("archivedDays") || d.archivedDays,
                })
            }}
        >
            <h3 className="font-semibold">Allowances</h3>
            {/* One width for the three, not each its label's. */}
            <div className="flex flex-wrap gap-4 *:w-44">
                <Money
                    name="personDay"
                    label="Per person, per day"
                    value={d.personDailyAllowance}
                />
                <Money
                    name="personMonth"
                    label="Per person, per month"
                    value={d.personMonthlyAllowance}
                />
                <Money
                    name="teamMonth"
                    label={`For this ${productName}, per month`}
                    value={d.teamMonthlyAllowance}
                />
            </div>
            <p className="text-ink-faint">
                {dollars(d.usage.reduce((sum, row) => sum + row.cost, 0))} spent this month. In US
                dollars, by the prices in each provider's models registry. Leave one empty for no
                limit. The call that passes an allowance is still answered.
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
                    <p className="text-ink-faint">
                        Summaries and answers given in other places are kept as each person's Pilot
                        Sessions, and go the same way. A summary that someone continued is kept like
                        any other chat.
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

const allowances = (d: SettingsAnswer) => ({
    personDailyAllowance: d.personDailyAllowance ?? undefined,
    personMonthlyAllowance: d.personMonthlyAllowance ?? undefined,
    teamMonthlyAllowance: d.teamMonthlyAllowance ?? undefined,
})

function Money({ name, label, value }: { name: string; label: string; value: number | null }) {
    return (
        <label>
            {label} ($)
            <input
                name={name}
                type="number"
                min={0}
                max={1000000}
                step="0.01"
                placeholder="No limit"
                defaultValue={value ?? ""}
            />
        </label>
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
