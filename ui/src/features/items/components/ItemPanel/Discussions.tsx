import { Button, buttonVariants } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { useState } from "react"
import { conversationServices } from "../../../../providers/registry"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { can, useMe } from "../../../../shared/lib/me"
import { productName } from "../../../../shared/lib/product"
import { List, Listed } from "../../../settings/SettingsParts"
import { useItemDiscussions } from "../../hooks/useItemDiscussions"
import { AddPlace } from "./AddPlace"
import { usePanel } from "./context"
import { DiscussionRow } from "./DiscussionRow"

const note = "rounded-xl border border-dashed px-4 py-6 text-center text-sm text-ink-faint"

/** No chat service is connected: nothing can be linked, and only who may set one up can change that. */
function NotConnected() {
    const me = useMe().data
    return (
        <div className={note + " grid justify-items-center gap-3"}>
            <p>No chat service is connected, so no channel or thread can be linked to this item.</p>
            {can(me, "integrations.manage") &&
                conversationServices.map((service) => (
                    <AppLink
                        key={service.kind}
                        className={buttonVariants({ variant: "outline", size: "sm" })}
                        href={"/settings/integrations/" + service.kind}
                    >
                        Set up {service.name}
                    </AppLink>
                ))}
        </div>
    )
}

/**
 * The tab of an open item for everything about the chat services: the channels and threads linked to it, one row
 * each, with whether its changes are posted there.
 */
export function Discussions() {
    const { url, canEdit, projectKey, detail } = usePanel()
    const itemKey = projectKey + "-" + detail?.number
    const actions = useItemDiscussions(url)
    const [adding, setAdding] = useState(false)
    return (
        <Listed list={actions.list}>
            {({ connected, places }) => (
                <section aria-label="Discussions" className="grid gap-3">
                    <header className="flex flex-wrap items-center gap-2">
                        <h3 className="font-semibold">Discussions</h3>
                        <span className="flex-1 text-xs text-ink-faint">{places.length || ""}</span>
                        {canEdit && connected.length > 0 && (
                            <Button size="sm" onClick={() => setAdding(true)}>
                                <Plus />
                                Link a channel
                            </Button>
                        )}
                    </header>
                    {!connected.length && <NotConnected />}
                    {connected.length > 0 && !places.length && (
                        <p className={note}>
                            Nothing is linked. Link a channel to post this item's status, assignee
                            and comments there as they change. A thread is linked in its chat
                            service: mention {productName} in the thread.
                        </p>
                    )}
                    {places.length > 0 && (
                        <>
                            <List label="Linked channels and threads">
                                {places.map((place) => (
                                    <DiscussionRow
                                        key={place.kind + (place.linkId ?? place.subscriptionId)}
                                        place={place}
                                        itemKey={itemKey}
                                        canEdit={canEdit}
                                        actions={actions}
                                    />
                                ))}
                            </List>
                            <p className="text-xs text-ink-faint">
                                Where updates are on, everyone in the channel sees {itemKey}'s key,
                                title, status and assignee, also people who may not open this
                                project.
                            </p>
                        </>
                    )}
                    {/* While the dialog is open, it says itself why a place was refused. */}
                    <ErrorText error={adding ? null : actions.error} />
                    <AddPlace
                        open={adding}
                        itemKey={itemKey}
                        add={actions.add}
                        onClose={() => setAdding(false)}
                    />
                </section>
            )}
        </Listed>
    )
}
