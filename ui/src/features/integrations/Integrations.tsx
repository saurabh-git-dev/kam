import { useQuery } from "@tanstack/react-query"
import { listAppInstallsOptions } from "../../shared/api/hooks/codehosts"
import { channelsOptions } from "../../shared/api/hooks/inbox"
import { AppLink } from "../../shared/components/AppLink"
import { ErrorText } from "../../shared/components/ErrorText"
import { LoadingRows } from "../../shared/components/Loading"
import { SlackMark } from "../../shared/components/PlatformMarks"
import { can, type Me } from "../../shared/lib/me"
import { productName } from "../../shared/lib/product"
import { LastError } from "../settings/LastError"
import { aiProviders, useAIProvidersOn } from "../settings/components/PilotSettings/providers"
import { AIProvider } from "./components/AIProvider"
import { codeHostFamilies, codeHostFamily, familyOf } from "../../providers/registry"
import { CodeHosts, useCodeHostAccounts } from "./CodeHosts"
import { GitHub } from "./GitHub"
import { IntegrationList, type Integration } from "./components/IntegrationList"
import { SlackPersonalAccount } from "./SlackPersonalAccount"
import { SlackWorkspaceIntegration } from "./SlackWorkspaceIntegration"

export { PushDevice } from "./components/PushDevice"
export { WebPush } from "./components/WebPush"
export { useDelivery } from "./hooks/usePushDevice"

const base = "/settings/"

function Page({ id, workspace, admin }: { id: string; workspace: string; admin: boolean }) {
    const family = codeHostFamily(id)
    if (family?.app) return <GitHub workspace={workspace} />
    if (family) return <CodeHosts key={id} family={id} admin={admin} />
    if (id === "slack")
        return admin ? (
            <SlackWorkspaceIntegration workspace={workspace} />
        ) : (
            <SlackPersonalAccount workspace={workspace} />
        )
    return <AIProvider key={id} kind={id} />
}

export function Integrations({
    workspace,
    me,
    provider,
}: {
    workspace: string
    me: Me
    provider?: string
}) {
    const admin = can(me, "integrations.manage")
    const aiAllowed = can(me, "ai.manage")
    const channels = useQuery(channelsOptions(workspace))
    const aiOn = useAIProvidersOn(aiAllowed)
    const hosts = useCodeHostAccounts()
    const apps = useQuery(listAppInstallsOptions())
    if (!channels.data || !apps.data)
        return channels.error || apps.error ? (
            <ErrorText error={channels.error ?? apps.error} />
        ) : (
            <LoadingRows label="Loading integrations" />
        )
    const hostsOf = (family: string) =>
        (hosts.data ?? []).filter((one) => familyOf(one.kind)?.id === family)
    const installed = (family: string) =>
        apps.data.some((one) => one.installed && familyOf(one.kind)?.id === family)
    // A family connected with an app has its errors; one connected with tokens has those of each host.
    const options = [
        ...codeHostFamilies.map((one) => ({
            id: one.id,
            label: one.name,
            Icon: one.Mark,
            active: one.app ? installed(one.id) : hostsOf(one.id).length > 0,
            text: one.about,
            errors: one.app ? [one.id] : hostsOf(one.id).map((host) => "host:" + host.id),
        })),
        {
            id: "slack",
            label: "Slack",
            Icon: SlackMark,
            active: channels.data.some((one) => one.key === "slack" && one.ready),
            text: "Configure the " + productName + " app in Slack and its direct messages.",
            errors: ["slack"],
        },
    ]
    const aiPage = aiAllowed ? aiProviders.find((one) => one.id === provider) : undefined
    const current = aiPage?.id ?? options.find((one) => one.id === provider)?.id
    if (!current) {
        const rows: Integration[] = options.map((one) => ({
            ...one,
            href: base + "integrations/" + one.id,
        }))
        // Each AI provider is an integration of its own, with its accounts and models.
        if (aiAllowed)
            for (const one of aiProviders)
                rows.push({
                    id: one.id,
                    label: one.label,
                    Icon: one.Icon,
                    active: aiOn[one.id],
                    text: one.text,
                    errors: [],
                    href: base + "integrations/" + one.id,
                })
        return <IntegrationList rows={rows} />
    }
    return (
        <>
            <AppLink
                className="mb-4 inline-block text-sm text-primary-text"
                href={base + "integrations"}
            >
                ← Integrations
            </AppLink>
            {!codeHostFamily(current)?.token && <LastError of={current} />}
            <Page id={current} workspace={workspace} admin={admin} />
        </>
    )
}
