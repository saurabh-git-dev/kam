import { Suspense, type ComponentType } from "react"
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@kam/ui"
import { AppLink } from "../../shared/components/AppLink"
import { LoadingRows } from "../../shared/components/Loading"
import { useMe } from "../../shared/lib/me"
import { BackgroundWork } from "./BackgroundWork"
import { Backups } from "./components/Backups"
import { SignInMethods } from "./components/SignInMethods"
import { Defaults } from "./components/Defaults"
import { Features } from "./Features"
import { General } from "./General"
import { History } from "./History"
import { PilotSettings } from "./PilotSettings"
import { People } from "./components/People"
import { Roles } from "./components/Roles"
import { AppsAndApi, Delivery, Usage } from "./TabbedPages"
import { openSections, type SettingsSection } from "./settingsSections"
import { Webhooks } from "./components/Webhooks"

const pages: Partial<Record<SettingsSection, ComponentType>> = {
    general: General,
    features: Features,
    defaults: Defaults,
    people: People,
    roles: Roles,
    "sign-in": SignInMethods,
    pilot: PilotSettings,
    usage: Usage,
    delivery: Delivery,
    webhooks: Webhooks,
    apps: AppsAndApi,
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
            <AppLink className="text-sm text-primary-text" href="/settings/profile">
                Go to your own settings
            </AppLink>
        </Empty>
    )
}
