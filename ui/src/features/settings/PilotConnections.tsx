import { useState } from "react"
import { Tabs, TabsList, TabsTrigger } from "@kam/ui"
import { Activity } from "./components/PilotConnections/Activity"
import { Services } from "./components/PilotConnections/Services"

// Other services that Pilot may use: what an admin sets up, and each person's own sign-ins (OwnServices).

export { OwnServices } from "./components/PilotConnections/OwnServices"

export function PilotConnections() {
    const [tab, setTab] = useState("services")
    return (
        <>
            <Tabs value={tab} onValueChange={(value) => setTab(String(value))}>
                <TabsList variant="line" className="mb-3 w-full justify-start border-b border-line">
                    <TabsTrigger value="services" className="flex-none px-3">
                        Services
                    </TabsTrigger>
                    <TabsTrigger value="activity" className="flex-none px-3">
                        Activity
                    </TabsTrigger>
                </TabsList>
            </Tabs>
            {tab === "services" ? <Services /> : <Activity />}
        </>
    )
}
