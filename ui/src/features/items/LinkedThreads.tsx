import type { ItemLink } from "@kam/api"
import { MessageSquare } from "@kam/ui/icons"
import { useState } from "react"
import {
    discussionKeys,
    removeItemDiscussionLinkOptions,
    setDiscussionLinkSyncOptions,
} from "../../shared/api/hooks/discussions"
import { itemKeys } from "../../shared/api/hooks/items"
import { useAction } from "../../shared/api/useAction"
import { ErrorText } from "../../shared/components/ErrorText"
import { productName } from "../../shared/lib/product"
import { AddPlace } from "./components/ItemPanel/AddPlace"
import { usePanel } from "./components/ItemPanel/context"
import { useItemLinks } from "./hooks/useItemLinks"
import { useItemSubscriptions } from "./hooks/useItemSubscriptions"
import { LinkedThread } from "./LinkedThread"

/** The channels, threads and messages linked to an open item: whether their messages are kept, and the way to its updates. */
export function LinkedThreads() {
    const { url, canEdit, projectKey, detail, setTab } = usePanel()
    const links = useItemLinks(url)
    // The item's own keys hold its links and subscriptions; a thread that is kept also changes its channel.
    const refresh = [itemKeys.detail(url), discussionKeys.all]
    const unlink = useAction(removeItemDiscussionLinkOptions(url), refresh)
    const sync = useAction(setDiscussionLinkSyncOptions(url), refresh)
    const subscriptions = useItemSubscriptions(url)
    const [adding, setAdding] = useState<ItemLink>()
    if (!links.length) return null
    return (
        <section
            aria-label="Linked threads"
            className="mb-5.5 grid grid-cols-[minmax(0,1fr)] gap-2.5"
        >
            <header className="flex items-center gap-2.5">
                <MessageSquare size={16} />
                <h3 className="text-sm font-semibold">Linked threads</h3>
                <span className="text-xs text-muted">{links.length}</span>
            </header>
            <ul className="rounded-[9px] border border-line bg-panel">
                {links.map((link) => (
                    <LinkedThread
                        key={link.id}
                        link={link}
                        canEdit={canEdit}
                        actions={{
                            busy: unlink.isPending || sync.isPending,
                            unlink: (one) => unlink.mutate(one.id),
                            setSynced: (one, synced) => sync.mutate({ link: one.id, synced }),
                            showUpdates: (one) =>
                                one.updates ? setTab("Subscriptions") : setAdding(one),
                        }}
                    />
                ))}
            </ul>
            {canEdit && (
                <p className="text-xs text-muted">
                    Everyone in the channel can read what {productName} posts.
                </p>
            )}
            <ErrorText error={unlink.error ?? sync.error} />
            <AddPlace
                open={!!adding}
                linkId={adding?.id}
                itemKey={projectKey + "-" + detail?.number}
                add={subscriptions.add}
                onClose={() => setAdding(undefined)}
            />
        </section>
    )
}
