import { useState } from "react"
import { Tabs, TabsList, TabsTrigger } from "@kam/ui"
import { Activity } from "./components/PilotConnections/Activity"
import { Services } from "./components/PilotConnections/Services"

export { OwnServices } from "./components/PilotConnections/OwnServices"

export function PilotConnections() {
    const [tab, setTab] = useState("services")
    return (
        <>
            <Tabs value={tab} onValueChange={(value) => setTab(String(value))}>
                {/* Pills, not a second underline bar under the page's tabs. */}
                <TabsList variant="pill" aria-label="Services or their activity" className="mb-4">
                    <TabsTrigger value="services">Services</TabsTrigger>
                    <TabsTrigger value="activity">Activity</TabsTrigger>
                </TabsList>
            </Tabs>
            {tab === "services" ? <Services /> : <Activity />}
        </>
    )
}
