import { Tabs, TabsList, TabsTrigger } from "@kam/ui"
import { useState } from "react"
import { aiProviders } from "../../../settings/components/PilotSettings/providers"
import { Accounts } from "./Accounts"
import { Models } from "./Models"

const views = [
    ["", "General"],
    ["models", "Models registry"],
] as const

/** The page of one AI provider: its accounts, and the models kam knows of it. */
export function AIProvider({ kind }: { kind: string }) {
    const about = aiProviders.find((one) => one.id === kind)!
    const [view, setView] = useState(new URLSearchParams(location.search).get("view") ?? "")
    return (
        <section className="grid gap-4 text-sm">
            <h2 className="flex items-center gap-2 text-lg font-semibold">
                <about.Icon size={20} />
                {about.label}
            </h2>
            <p className="text-ink-faint">{about.text}</p>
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
                    aria-label={"Parts of " + about.label}
                    className="w-full justify-start border-b border-line"
                >
                    {views.map(([id, label]) => (
                        <TabsTrigger key={id} value={id} className="flex-none px-3">
                            {label}
                        </TabsTrigger>
                    ))}
                </TabsList>
            </Tabs>
            {view === "models" ? <Models about={about} /> : <Accounts about={about} />}
        </section>
    )
}
