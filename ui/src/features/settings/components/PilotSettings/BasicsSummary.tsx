import type { AISettingsAnswer } from "@kam/api"
import { AppLink } from "../../../../shared/components/AppLink"
import { aiProviders, failures, nameOf, tokens, useAIProviders } from "./providers"
import { Step, Steps, Summary } from "../../SettingsParts"
import { productName } from "../../../../shared/lib/product"

const websites = { off: "none", list: "only the listed ones", any: "any" }

/** What is true now: whether Pilot answers, with which provider, and how many of the tokens are used. */
export function BasicsSummary({ settings: d }: { settings: AISettingsAnswer }) {
    const providers = useAIProviders()
    const first = providers.data?.find((one) => one.enabled)
    const used = d.usage.reduce((sum, row) => sum + row.tokens, 0)
    if (!d.hasProvider)
        return (
            <Steps label="Set up Pilot">
                <Step number={1} title="Set up an AI provider">
                    <p className="text-muted">
                        Create a key at one of them and enter it on its page:{" "}
                        {aiProviders.map((one, i) => (
                            <span key={one.id}>
                                {i > 0 && (i === aiProviders.length - 1 ? " or " : ", ")}
                                <AppLink
                                    className="text-accent hover:underline"
                                    href={"/settings/integrations/" + one.id}
                                >
                                    {one.label}
                                </AppLink>
                            </span>
                        ))}
                        .
                    </p>
                </Step>
                <Step number={2} title={`Turn on AI in this ${productName}`}>
                    <p className="text-muted">With the switch below, once a provider is set up.</p>
                </Step>
                <Step number={3} title="Set the limits">
                    <p className="text-muted">
                        How many tokens Pilot may use per person and per month.
                    </p>
                </Step>
            </Steps>
        )
    const facts = (
        <>
            <span>
                {tokens(used)} of {tokens(d.monthlyTokens)} used this month ·{" "}
                {tokens(d.personDailyTokens)} per person a day
            </span>
            <span>Websites Pilot may read: {websites[d.webMode]}</span>
        </>
    )
    if (!d.enabled)
        return (
            <Summary tone="off" title={`AI is off in this ${productName}`}>
                {facts}
            </Summary>
        )
    if (first?.failure)
        return (
            <Summary tone="failed" title={nameOf(first.kind) + " has a problem"}>
                <span>{failures[first.failure]} Pilot goes on to the next provider.</span>
                {facts}
            </Summary>
        )
    return (
        <Summary
            tone="ok"
            title={first ? "Pilot answers with " + nameOf(first.kind) : "Pilot is on"}
        >
            {first && <span>Model {first.model}</span>}
            {facts}
        </Summary>
    )
}
