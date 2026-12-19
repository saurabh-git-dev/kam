import type { AIProvider } from "@kam/api"
import { fullText } from "../../../../shared/lib/dates"
import { AppLink } from "../../../../shared/components/AppLink"
import { Listed, Step, Steps, Summary } from "../../SettingsParts"
import { ProviderForm } from "./ProviderForm"
import { aiProviders, failures, useAIProviders, type AIProviderPage } from "./providers"

// The page of one provider under Integrations.
export function ProviderSettings({ kind }: { kind: string }) {
    const about = aiProviders.find((one) => one.id === kind)!
    const providers = useAIProviders()
    return (
        <section className="grid gap-4 text-sm">
            <h2 className="flex items-center gap-2 text-lg font-semibold">
                <about.Icon size={20} />
                {about.label}
            </h2>
            <p className="text-muted">{about.text}</p>
            <Listed list={providers}>
                {(list) => {
                    const saved = list.find((one) => one.kind === kind)
                    const form = (
                        <ProviderForm
                            key={saved?.keyHint + "/" + saved?.model}
                            about={about}
                            saved={saved}
                        />
                    )
                    if (!saved)
                        return (
                            <>
                                <Summary tone="off" title={"Not set up"}>
                                    Pilot does not use {about.label} yet.
                                </Summary>
                                <Steps label={"Set up " + about.label}>
                                    <Step number={1} title="Create a key">
                                        <p className="text-muted">{about.keys}</p>
                                    </Step>
                                    <Step number={2} title="Enter it here">
                                        {form}
                                    </Step>
                                </Steps>
                            </>
                        )
                    return (
                        <>
                            <Now saved={saved} about={about} />
                            <div className="rounded-xl border border-line bg-panel p-4">{form}</div>
                        </>
                    )
                }}
            </Listed>
            <AppLink className="block text-accent" href={"/settings/pilot"}>
                Order and limits are in Pilot AI →
            </AppLink>
        </section>
    )
}

/** Whether Pilot uses the provider, with which key and model, and what failed last. */
function Now({ saved, about }: { saved: AIProvider; about: AIProviderPage }) {
    const facts = (
        <span>
            Key ends in {saved.keyHint}
            {saved.model && " · Model " + saved.model}
        </span>
    )
    if (!saved.enabled)
        return (
            <Summary tone="off" title={about.label + " is off"}>
                {facts}
            </Summary>
        )
    if (saved.failure)
        return (
            <Summary tone="failed" title={about.label + " has a problem"}>
                <span>
                    {failures[saved.failure]}{" "}
                    {saved.failedAt && "Last tried " + fullText(saved.failedAt) + "."}
                </span>
                {facts}
            </Summary>
        )
    return (
        <Summary tone="ok" title={"Pilot uses " + about.label}>
            {facts}
        </Summary>
    )
}
