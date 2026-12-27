import { Tabs, TabsContent, TabsList, TabsTrigger } from "@kam/ui"
import { LoadingRows } from "../../../../shared/components/Loading"
import { useNotifications, type Tab } from "../../hooks/useNotifications"
import { LiveChangeSettings } from "../../LiveChangeSettings"
import { QuietHours } from "../../QuietHours"
import { TimeZone } from "../../TimeZone"
import { PlacePanel } from "./PlacePanel"
import { TabDot } from "./TabDot"
import { placeSummary, quietSummary } from "../../notificationRules"
import { productName } from "../../../../shared/lib/product"

export function Notifications({ workspace, email }: { workspace: string; email: string }) {
    const state = useNotifications(workspace)
    const { settings, save, tab, setTab } = state
    const data = settings.data
    if (settings.error || state.channelsError)
        return (
            <p role="alert">Could not load notification settings. Reload the page to try again.</p>
        )
    if (!data || !state.channels.length)
        return <LoadingRows label="Loading notification settings" />
    const quiet = quietSummary(data.quiet)
    let saving = ""
    if (save.isSuccess) saving = "Saved"
    if (save.isPending) saving = "Saving…"
    return (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-4 text-sm">
            <div>
                <div className="flex items-center justify-between gap-2">
                    <h2 className="text-lg font-semibold">Notifications</h2>
                    <span role="status" className="text-xs text-muted">
                        {saving}
                    </span>
                </div>
                <p className="mt-1 text-muted">
                    Choose where {productName} tells you about work, what counts, and how often.
                    Each place is set up on its own. Anything you've already seen in {productName}{" "}
                    isn't sent again.
                </p>
            </div>
            <TimeZone />
            <Tabs value={tab} onValueChange={(value) => setTab(value as Tab)}>
                <TabsList
                    variant="line"
                    className="w-full justify-start overflow-x-auto border-b border-line"
                >
                    {state.channels.map((one) => {
                        const place = data.places.find((p) => p.provider === one.key)
                        const summary = place ? placeSummary(one.key, place) : "off"
                        const problem = state.setup[one.key]
                        return (
                            <TabsTrigger key={one.key} value={one.key} className="flex-none px-3">
                                <TabDot
                                    name={one.name}
                                    tone={summary !== "off" && !problem ? "live" : "off"}
                                    title={problem && summary !== "off" ? "not set up" : summary}
                                />
                            </TabsTrigger>
                        )
                    })}
                    <TabsTrigger value="open" className="flex-none px-3">
                        <TabDot
                            name="Quiet hours and sound"
                            tone={quiet === "off" ? "off" : "quiet"}
                            title={"Quiet hours " + quiet}
                        />
                    </TabsTrigger>
                </TabsList>
                {state.channels.map((channel) => {
                    const place = data.places.find((one) => one.provider === channel.key)
                    return (
                        place && (
                            <TabsContent
                                key={channel.key}
                                value={channel.key}
                                className="grid gap-4 pt-2"
                            >
                                <PlacePanel
                                    place={place}
                                    channel={channel}
                                    workspace={workspace}
                                    email={email}
                                    state={state}
                                />
                            </TabsContent>
                        )
                    )
                })}
                <TabsContent value="open" className="grid gap-4 pt-2">
                    <QuietHours workspace={workspace} quiet={data.quiet} />
                    <LiveChangeSettings workspace={workspace} />
                </TabsContent>
            </Tabs>
        </div>
    )
}
