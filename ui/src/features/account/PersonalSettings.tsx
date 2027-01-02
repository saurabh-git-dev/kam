import { Calendar } from "./Calendar"
import { CodeHosts } from "../integrations/CodeHosts"
import { ConnectedApps } from "./ConnectedApps"
import { ConnectGuide } from "./ConnectGuide"
import { GitHubAccount } from "../integrations/GitHubAccount"
import type { Me } from "../../shared/lib/me"
import { KeyboardShortcuts } from "./KeyboardShortcuts"
import { MyProviders } from "./MyProviders"
import { Notifications } from "./Notifications"
import { OwnApps, useOwnApps } from "./OwnApps"
import { OwnServices } from "../settings/PilotConnections"
import { Section, Tabbed } from "../settings/SettingsParts"
import {
    AppearancePage,
    DatesPage,
    LayoutPage,
    ProfilePage,
    WritingPage,
} from "./components/Preferences/Pages"
import { PilotPage } from "./components/Preferences/PilotPage"
import type { PersonalSection } from "../settings/settingsSections"
import { Sessions } from "./Sessions"
import { SlackPersonalAccount } from "../integrations/SlackPersonalAccount"
import { TwoStepSettings } from "./TwoStep"
import { productName } from "../../shared/lib/product"

export function PersonalSettings({
    section,
    workspace,
    me,
}: {
    section: PersonalSection
    workspace: string
    me: Me
}) {
    if (section === "profile") return <ProfilePage me={me} />
    if (section === "dates") return <DatesPage />
    if (section === "appearance") return <AppearancePage />
    if (section === "layout") return <LayoutPage />
    if (section === "writing") return <WritingPage />
    if (section === "notifications") return <Notifications workspace={workspace} email={me.email} />
    if (section === "memory") return <PilotPage workspace={workspace} me={me} />
    if (section === "security")
        return (
            <Section title="Sign-in and security" about={"You are signed in as " + me.email + "."}>
                <div className="grid gap-8">
                    <MyProviders />
                    <TwoStepSettings />
                    <Sessions />
                </div>
            </Section>
        )
    if (section === "keyboard")
        return (
            <Section
                title="Keyboard"
                about="The shortcuts and their keys, saved on your account. Press ? on any page to see them."
            >
                <KeyboardShortcuts />
            </Section>
        )
    return (
        <Section
            title="Connections"
            about={`Your accounts in other tools, and the programs and AI tools that work in ${productName} as you.`}
        >
            <Tabbed
                label="Kinds of connection"
                tabs={[
                    {
                        id: "accounts",
                        label: "Accounts",
                        content: <LinkedAccounts workspace={workspace} />,
                    },
                    { id: "apps", label: "Apps and AI tools", content: <LinkedApps /> },
                ]}
            />
        </Section>
    )
}

function LinkedAccounts({ workspace }: { workspace: string }) {
    return (
        <div className="grid gap-8">
            <SlackPersonalAccount workspace={workspace} />
            <GitHubAccount workspace={workspace} />
            <CodeHosts admin={false} />
            <OwnServices />
        </div>
    )
}

function LinkedApps() {
    const own = useOwnApps()
    return (
        <div className="grid gap-8">
            <ConnectedApps />
            <Calendar />
            {own.error && <p role="alert">{own.error.message}</p>}
            {own.data && (
                <>
                    <ConnectGuide problem={own.data.mcpProblem} />
                    <OwnApps own={own.data} />
                </>
            )}
        </div>
    )
}
