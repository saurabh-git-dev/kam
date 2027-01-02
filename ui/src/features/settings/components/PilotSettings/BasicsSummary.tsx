import type { SettingsAnswer } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { taskModelsOptions } from "../../../../shared/api/hooks/pilot"
import { AppLink } from "../../../../shared/components/AppLink"
import { aiProviders, dollars } from "./providers"
import { optional } from "./TaskModels"
import { Step, Steps, Summary } from "../../SettingsParts"
import { productName } from "../../../../shared/lib/product"

const websites = { off: "none", list: "only the listed ones", any: "any" }

export function BasicsSummary({ settings: d }: { settings: SettingsAnswer }) {
    const tasks = useQuery(taskModelsOptions())
    const spent = d.usage.reduce((sum, row) => sum + row.cost, 0)
    if (!d.hasProvider)
        return (
            <Steps label="Set up Pilot">
                <Step number={1} title="Add an account of an AI provider">
                    <p className="text-ink-faint">
                        Create a key at one of them and add it on its page:{" "}
                        {aiProviders.map((one, i) => (
                            <span key={one.id}>
                                {i > 0 && (i === aiProviders.length - 1 ? " or " : ", ")}
                                <AppLink
                                    className="text-primary-text hover:underline"
                                    href={"/settings/integrations/" + one.id}
                                >
                                    {one.label}
                                </AppLink>
                            </span>
                        ))}
                        .
                    </p>
                </Step>
                <Step number={2} title="Choose the models">
                    <p className="text-ink-faint">
                        Under Models: one for chats, and those for summaries and other questions.
                    </p>
                </Step>
                <Step number={3} title={`Turn on Pilot in this ${productName}`}>
                    <p className="text-ink-faint">With the switch below.</p>
                </Step>
            </Steps>
        )
    const team = d.teamMonthlyAllowance == null ? "" : " of " + dollars(d.teamMonthlyAllowance)
    const person =
        d.personDailyAllowance == null
            ? "no daily limit per person"
            : dollars(d.personDailyAllowance) + " per person a day"
    const facts = (
        <>
            <span>
                {dollars(spent)}
                {team} spent this month · {person}
            </span>
            <span>Websites Pilot may read: {websites[d.webMode]}</span>
        </>
    )
    if (!d.enabled)
        return (
            <Summary tone="off" title={`Pilot is off in this ${productName}`}>
                {facts}
            </Summary>
        )
    const unset =
        tasks.data?.tasks.filter((one) => one.uses.length === 0 && !optional.includes(one.task)) ??
        []
    if (unset.length > 0)
        return (
            <Summary tone="failed" title="Some questions have no model">
                <span>
                    No model can answer for {unset.map((one) => names[one.task]).join(" and ")}.
                    Choose one under Models.
                </span>
                {facts}
            </Summary>
        )
    return (
        <Summary tone="ok" title="Pilot is on">
            {facts}
        </Summary>
    )
}

export const names = {
    chat: "chats",
    main: "other questions",
    collector: "collectors",
    advisor: "the advisor",
}
