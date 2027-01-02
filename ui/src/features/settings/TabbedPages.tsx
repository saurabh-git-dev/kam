import { WebPush } from "../integrations/Integrations"
import { useMe } from "../../shared/lib/me"
import { Channels } from "./Channels"
import { AIUsage } from "./components/AIUsage"
import { Bots } from "./components/Apps/Bots"
import { ExternalApps } from "./components/Apps/ExternalApps"
import { Machines } from "./components/Apps/Machines"
import { Email } from "./Email"
import { PilotUsage } from "./PilotUsage"
import { opens } from "./settingsSections"
import { Section, Tabbed } from "./SettingsParts"
import { productName } from "../../shared/lib/product"

// Pages that were several thin ones, now a tab each: the page's title above the tabs, and each tab's heading under them.

/** Who used Pilot and where, and what AI cost; each tab behind its own permission. */
export function Usage() {
    const me = useMe().data
    return (
        <Section title="Usage" about="Who used Pilot and where, and what AI cost.">
            <Tabbed
                label="Kinds of usage"
                tabs={[
                    { id: "pilot", label: "Pilot", content: <PilotUsage />, needs: "pilot.manage" },
                    { id: "ai", label: "AI", content: <AIUsage />, needs: "ai.manage" },
                ].filter((one) => opens(me, one.needs))}
            />
        </Section>
    )
}

/** The places notifications can go, which people then choose from in their own Notifications. */
export const Delivery = () => (
    <Section
        title="Delivery"
        about="The places notifications can go. Each person chooses from them in their own Notifications."
    >
        <Tabbed
            label="Places notifications go"
            tabs={[
                { id: "channels", label: "Channels", content: <Channels /> },
                { id: "email", label: "Email", content: <Email /> },
                { id: "push", label: "Web push", content: <WebPush /> },
            ]}
        />
    </Section>
)

/** Programs that use the API: external apps, machine accounts and bots. */
export const AppsAndApi = () => (
    <Section
        title="Apps and API"
        about={`Programs that use the ${productName} API: external apps, machine accounts and bots.`}
    >
        <Tabbed
            label="Kinds of app"
            tabs={[
                { id: "external", label: "External apps", content: <ExternalApps /> },
                { id: "machines", label: "Machine accounts", content: <Machines /> },
                { id: "bots", label: "Bots", content: <Bots /> },
            ]}
        />
    </Section>
)
