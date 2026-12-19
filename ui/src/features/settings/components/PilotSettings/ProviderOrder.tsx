import { ArrowDown, ArrowUp } from "@kam/ui/icons"
import { fullText } from "../../../../shared/lib/dates"
import { orderAIProvidersOptions } from "../../../../shared/api/hooks/pilot"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { IconAction, Listed, StatusIcon } from "../../SettingsParts"
import { usePilotSettingsSave } from "../../hooks/usePilotSettingsSave"
import { aiProviders, failures, nameOf, useAIProviders } from "./providers"

const page = "/settings/integrations/"

/** The providers in the order Pilot asks them, each with its state, and the ones not set up yet. */
export function ProviderOrder() {
    const providers = useAIProviders()
    const order = usePilotSettingsSave(orderAIProvidersOptions())
    return (
        <section aria-labelledby="ai-providers">
            <h3 id="ai-providers" className="font-semibold">
                AI providers
            </h3>
            <p className="mb-3 text-muted">
                Pilot asks the first one. It goes on to the next when one is down, has no balance
                left or rejects its key.
            </p>
            <Listed list={providers}>
                {(list) => {
                    const move = (from: number, to: number) => {
                        const kinds = list.map((one) => one.kind)
                        kinds.splice(to, 0, ...kinds.splice(from, 1))
                        order.mutate({ kinds })
                    }
                    const missing = aiProviders.filter(
                        (one) => !list.some((has) => has.kind === one.id),
                    )
                    return (
                        <>
                            {list.length > 0 && (
                                <ol className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel">
                                    {list.map((one, i) => {
                                        const about = aiProviders.find((p) => p.id === one.kind)
                                        return (
                                            <li
                                                key={one.kind}
                                                className="flex flex-wrap items-center gap-3 px-4 py-3"
                                            >
                                                <span className="w-4 text-muted">{i + 1}</span>
                                                {about && <about.Icon size={18} />}
                                                <span className="min-w-40 flex-1">
                                                    <AppLink
                                                        className="font-medium hover:underline"
                                                        href={page + one.kind}
                                                    >
                                                        {nameOf(one.kind)}
                                                    </AppLink>
                                                    <small className="block text-xs text-muted">
                                                        {one.model}
                                                    </small>
                                                    {one.failure && (
                                                        <small
                                                            role="status"
                                                            className="block text-xs text-muted"
                                                        >
                                                            {failures[one.failure]}{" "}
                                                            {one.failedAt &&
                                                                "Last tried " +
                                                                    fullText(one.failedAt) +
                                                                    "."}
                                                        </small>
                                                    )}
                                                </span>
                                                <ProviderState
                                                    enabled={one.enabled}
                                                    failed={!!one.failure}
                                                />
                                                <IconAction
                                                    variant="outline"
                                                    label={"Move " + nameOf(one.kind) + " up"}
                                                    disabled={i === 0 || order.isPending}
                                                    onClick={() => move(i, i - 1)}
                                                >
                                                    <ArrowUp />
                                                </IconAction>
                                                <IconAction
                                                    variant="outline"
                                                    label={"Move " + nameOf(one.kind) + " down"}
                                                    disabled={
                                                        i === list.length - 1 || order.isPending
                                                    }
                                                    onClick={() => move(i, i + 1)}
                                                >
                                                    <ArrowDown />
                                                </IconAction>
                                            </li>
                                        )
                                    })}
                                </ol>
                            )}
                            {missing.length > 0 && (
                                <p className="mt-3">
                                    Set up{" "}
                                    {missing.map((one, i) => (
                                        <span key={one.id}>
                                            {i > 0 && (i === missing.length - 1 ? " or " : ", ")}
                                            <AppLink
                                                className="text-accent hover:underline"
                                                href={page + one.id}
                                            >
                                                {one.label}
                                            </AppLink>
                                        </span>
                                    ))}
                                </p>
                            )}
                            <ErrorText error={order.error} />
                        </>
                    )
                }}
            </Listed>
        </section>
    )
}

function ProviderState({ enabled, failed }: { enabled: boolean; failed: boolean }) {
    if (!enabled) return <StatusIcon tone="off" label="Off" />
    if (failed) return <StatusIcon tone="failed" label="Has a problem" />
    return <StatusIcon tone="ok" label="On" />
}
