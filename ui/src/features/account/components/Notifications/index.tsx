import { Tabs, TabsContent, TabsList, TabsTrigger } from "@kam/ui"
import { LoadingRows } from "../../../../shared/components/Loading"
import { useNotifications, type Tab } from "../../hooks/useNotifications"
import { LiveChangeSettings } from "../../LiveChangeSettings"
import { placeNames, places } from "../../notificationRules"
import { QuietHours } from "../../QuietHours"
import { ReactionNotes } from "../../ReactionNotes"
import { TimeZone } from "../../TimeZone"
import { PlacePanel } from "./PlacePanel"
import { PlaceSummary } from "./PlaceSummary"
import { productName } from "../../../../shared/lib/product"

// Someone's notifications: where each place stands first, then one tab per place with its setup and rules, and quiet
// hours with the sound of live changes.
export function Notifications({ workspace, email }: { workspace: string; email: string }) {
    const state = useNotifications(workspace)
    const { settings, save, tab, setTab } = state
    const data = settings.data
    if (settings.error)
        return (
            <p role="alert">Could not load notification settings. Reload the page to try again.</p>
        )
    if (!data) return <LoadingRows label="Loading notification settings" rows={6} />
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
            <PlaceSummary data={data} setup={state.setup} onOpen={setTab} />
            <TimeZone />
            <Tabs value={tab} onValueChange={(value) => setTab(value as Tab)}>
                <TabsList
                    variant="line"
                    className="w-full justify-start overflow-x-auto border-b border-line"
                >
                    {places.map((p) => (
                        <TabsTrigger key={p} value={p} className="flex-none px-3">
                            {placeNames[p]}
                        </TabsTrigger>
                    ))}
                    <TabsTrigger value="open" className="flex-none px-3">
                        Quiet hours and sound
                    </TabsTrigger>
                </TabsList>
                {data.places.map((place) => (
                    <TabsContent
                        key={place.provider}
                        value={place.provider}
                        className="grid gap-4 pt-2"
                    >
                        <PlacePanel
                            place={place}
                            workspace={workspace}
                            email={email}
                            emailAvailable={data.emailAvailable}
                            state={state}
                        />
                        {place.provider === "inbox" && <ReactionNotes workspace={workspace} />}
                    </TabsContent>
                ))}
                <TabsContent value="open" className="grid gap-4 pt-2">
                    <QuietHours workspace={workspace} quiet={data.quiet} />
                    <LiveChangeSettings workspace={workspace} />
                </TabsContent>
            </Tabs>
        </div>
    )
}
