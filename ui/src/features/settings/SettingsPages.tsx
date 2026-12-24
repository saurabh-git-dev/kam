import { Suspense, type ComponentType } from "react"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@kam/ui"
import { AppLink } from "../../shared/components/AppLink"
import { LoadingRows } from "../../shared/components/Loading"
import { useMe } from "../../shared/lib/me"
import { WebPush } from "../integrations/Integrations"
import { BackgroundWork } from "./BackgroundWork"
import { Channels } from "./Channels"
import { Backups } from "./components/Backups"
import { SignInMethods } from "./components/SignInMethods"
import { Email } from "./Email"
import { General } from "./General"
import { History } from "./History"
import { PilotSettings } from "./PilotSettings"
import { PilotUsage } from "./PilotUsage"
import { AIUsage } from "./components/AIUsage"
import { Bots } from "./components/Apps/Bots"
import { ExternalApps } from "./components/Apps/ExternalApps"
import { Machines } from "./components/Apps/Machines"
import { People } from "./components/People"
import { Roles } from "./components/Roles"
import { openSections, type SettingsSection } from "./settingsSections"
import { Webhooks } from "./components/Webhooks"

const pages: Partial<Record<SettingsSection, ComponentType>> = {
    general: General,
    people: People,
    roles: Roles,
    "sign-in": SignInMethods,
    apps: ExternalApps,
    machines: Machines,
    bots: Bots,
    pilot: PilotSettings,
    "pilot-usage": PilotUsage,
    "ai-usage": AIUsage,
    webhooks: Webhooks,
    channels: Channels,
    email: Email,
    push: WebPush,
    history: History,
    backups: Backups,
    background: BackgroundWork,
}

export function SettingsPage({ section }: { section: SettingsSection }) {
    const me = useMe().data
    const Page = pages[section]
    if (me && !openSections(me).some(([id]) => id === section)) return <NotOpen />
    return Page ? (
        <Suspense fallback={<LoadingRows label="Loading" />}>
            <Page />
        </Suspense>
    ) : null
}

function NotOpen() {
    return (
        <Empty className="border border-line">
            <EmptyHeader>
                <EmptyTitle>You can't open this part of Settings.</EmptyTitle>
                <EmptyDescription>Ask an admin.</EmptyDescription>
            </EmptyHeader>
            <AppLink className="text-sm text-accent" href="/settings/notifications">
                Go to your notifications
            </AppLink>
        </Empty>
    )
}
