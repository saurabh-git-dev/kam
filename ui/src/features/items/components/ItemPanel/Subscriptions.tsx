import { Button, buttonVariants } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { useState } from "react"
import { conversationServices } from "../../../../providers/registry"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { can, useMe } from "../../../../shared/lib/me"
import { List, Listed } from "../../../settings/SettingsParts"
import { useItemSubscriptions } from "../../hooks/useItemSubscriptions"
import { AddPlace } from "./AddPlace"
import { usePanel } from "./context"
import { SubscriptionRow } from "./SubscriptionRow"
import { placeCount } from "./subscriptionPlace"

const note = "rounded-xl border border-dashed px-4 py-6 text-center text-sm text-muted"

/** No chat service is connected: nothing can be posted, and only who may set one up can change that. */
function NotConnected() {
    const me = useMe().data
    return (
        <div className={note + " grid justify-items-center gap-3"}>
            <p>No chat service is connected, so there is no place to post this item's changes.</p>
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

/** The tab of an open item that lists where its changes are posted, and adds or removes a place. */
export function Subscriptions() {
    const { url, canEdit, projectKey, detail } = usePanel()
    const itemKey = projectKey + "-" + detail?.number
    const actions = useItemSubscriptions(url)
    const [adding, setAdding] = useState(false)
    return (
        <Listed list={actions.list}>
            {({ connected, items }) => (
                <div className="grid gap-3">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <p className="min-w-0 flex-1 text-sm text-muted">
                            {items.length
                                ? `Changes of ${itemKey} are posted in ${placeCount(items.length)}: its status, its assignee and, where on, its comments.`
                                : "This item's changes are not posted anywhere."}
                        </p>
                        {canEdit && connected && (
                            <Button size="sm" onClick={() => setAdding(true)}>
                                <Plus />
                                Add a place
                            </Button>
                        )}
                    </div>
                    {!connected && <NotConnected />}
                    {connected && !items.length && canEdit && (
                        <p className={note}>
                            Add a channel, and its status, assignee and comments are posted there as
                            they change. The subscribe command in a channel does the same.
                        </p>
                    )}
                    {items.length > 0 && (
                        <>
                            <List label="Places where changes are posted">
                                {items.map((place) => (
                                    <SubscriptionRow
                                        key={place.id}
                                        place={place}
                                        itemKey={itemKey}
                                        canEdit={canEdit}
                                        actions={actions}
                                    />
                                ))}
                            </List>
                            <p className="text-xs text-muted">
                                Everyone in these channels sees {itemKey}'s key, title, status and
                                assignee, also people who may not open this project.
                            </p>
                        </>
                    )}
                    <ErrorText error={actions.error} />
                    <AddPlace
                        open={adding}
                        itemKey={itemKey}
                        add={actions.add}
                        onClose={() => setAdding(false)}
                    />
                </div>
            )}
        </Listed>
    )
}
