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
import { PilotMemory } from "../pilot/components/Memory"
import { Section } from "../settings/SettingsParts"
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
    if (section === "notifications") return <Notifications workspace={workspace} email={me.email} />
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
    if (section === "memory")
        return (
            <Section
                title="Pilot memory"
                about="What Pilot remembers for you. It saves, changes or forgets a memory only when you ask."
            >
                <PilotMemory workspace={workspace} />
            </Section>
        )
    if (section === "keyboard")
        return (
            <Section
                title="Keyboard"
                about="The shortcuts and their keys. Press ? on any page to see them."
            >
                <KeyboardShortcuts />
            </Section>
        )
    if (section === "linked-apps")
        return (
            <Section
                title="Linked apps"
                about={`Programs and AI tools that work in ${productName} as you.`}
            >
                <LinkedApps />
            </Section>
        )
    return (
        <Section
            title="Linked accounts"
            about={`Your accounts in other tools, so ${productName} knows that they are you.`}
        >
            <div className="grid gap-8">
                <SlackPersonalAccount workspace={workspace} />
                <GitHubAccount workspace={workspace} />
                <CodeHosts admin={false} />
                <OwnServices />
            </div>
        </Section>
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
