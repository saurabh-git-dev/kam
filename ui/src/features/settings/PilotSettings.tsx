import { Tabs, TabsList, TabsTrigger } from "@kam/ui"
import { useState, type ReactNode } from "react"
import { PilotConnections } from "./PilotConnections"
import { PilotInstructions } from "./PilotInstructions"
import { Section } from "./SettingsParts"
import { Basics } from "./components/PilotSettings/Basics"
import { PilotRules } from "./components/PilotRules"
import { TaskModels } from "./components/PilotSettings/TaskModels"
import { productName } from "../../shared/lib/product"

const views = [
    ["", "Settings"],
    ["rules", "Places and limits"],
    ["models", "Models"],
    ["instructions", "Instructions"],
    ["services", "Other services"],
] as const

const parts: Record<string, () => ReactNode> = {
    rules: PilotRules,
    models: TaskModels,
    instructions: PilotInstructions,
    services: PilotConnections,
}

export function PilotSettings() {
    const search = new URLSearchParams(location.search)
    const [view, setView] = useState<string>(
        search.has("connection") ? "services" : (search.get("view") ?? ""),
    )
    const Part = parts[view] ?? Basics
    return (
        <Section
            title="Pilot settings"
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
