import { Tabs, TabsList, TabsTrigger } from "@kam/ui"
import { useState, type ReactNode } from "react"
import { PilotConnections } from "./PilotConnections"
import { PilotInstructions } from "./PilotInstructions"
import { PilotNumbers } from "./PilotNumbers"
import { Section } from "./SettingsParts"
import { Basics } from "./components/PilotSettings/Basics"
import { productName } from "../../shared/lib/product"

// Pilot's own settings page. Each AI provider's page under Integrations is components/PilotSettings/ProviderSettings.

const views = [
    ["", "Settings"],
    ["instructions", "Instructions"],
    ["services", "Other services"],
    ["numbers", "Analytics"],
] as const

const parts: Record<string, () => ReactNode> = {
    instructions: PilotInstructions,
    services: PilotConnections,
    numbers: PilotNumbers,
}

export function PilotSettings() {
    const search = new URLSearchParams(location.search)
    const [view, setView] = useState<string>(
        search.has("connection") ? "services" : (search.get("view") ?? ""),
    )
    const Part = parts[view] ?? Basics
    return (
        <Section
            title="Pilot AI"
            about={`The assistant of ${productName}. It uses AI only when someone asks.`}
        >
            <Tabs
                value={view}
                onValueChange={(value) => {
                    const id = String(value)
                    setView(id)
                    history.replaceState(
                        history.state,
                        "",
                        location.pathname + (id && "?view=" + id),
                    )
                }}
            >
                <TabsList
                    variant="line"
                    aria-label="Parts of these settings"
                    className="mb-5 w-full justify-start overflow-x-auto border-b border-line"
                >
                    {views.map(([id, label]) => (
                        <TabsTrigger key={id} value={id} className="flex-none px-3">
                            {label}
                        </TabsTrigger>
                    ))}
                </TabsList>
            </Tabs>
            <Part />
        </Section>
    )
}
