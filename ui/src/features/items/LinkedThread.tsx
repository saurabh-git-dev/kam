import type { ItemLink } from "@kam/api"
import { Button, Switch } from "@kam/ui"
import { ArrowUpRight, Link2Off, Lock } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { conversationService } from "../../providers/registry"
import { showDiscussionThreadOptions } from "../../shared/api/hooks/discussions"
import { ConversationMark } from "../../shared/components/ConversationMark"
import { ErrorText } from "../../shared/components/ErrorText"
import { confirm } from "../../shared/lib/confirm"
import { dayOnly } from "../../shared/lib/dates"
import { productName } from "../../shared/lib/product"
import { ThreadMessages } from "../discussions/components/Discussions/Thread"
import { IconAction } from "../settings/SettingsParts"

/** How a link is named. Its channel has no name for someone who is not in it. */
export function linkName(link: ItemLink) {
    const what =
        link.kind === "channel" ? "" : link.kind === "message" ? "A message in " : "A thread in "
    if (!link.member)
        return (what || "A channel ") + (what ? "a channel you are not in" : "you are not in")
    const channel = link.channelName ? "# " + link.channelName : "a channel"
    return what ? what + channel : channel
}

/** The thread's messages that kam keeps, read on demand and never written here. */
function Kept({ link }: { link: ItemLink }) {
    const [open, setOpen] = useState(false)
    const thread = useQuery({
        ...showDiscussionThreadOptions(link.channelId!, link.thread),
        enabled: open,
    })
    if (link.importing && !link.messages)
        return <p className="text-xs text-muted">Its messages are being brought in.</p>
    if (!link.messages) return null
    return (
        <div className="grid gap-2.5">
            <Button
                variant="link"
                className="h-auto justify-self-start p-0 text-xs"
                aria-expanded={open}
                onClick={() => setOpen(!open)}
            >
                {open ? "Hide" : "Show"} {link.messages}{" "}
                {link.messages === 1 ? "message" : "messages"}
            </Button>
            {open && thread.data && (
                <div className="rounded-md border border-line p-3">
                    <ThreadMessages
                        channel={link.channelId!}
                        thread={thread.data}
                        source={link.source}
                    />
                </div>
            )}
            {open && <ErrorText error={thread.error} className="text-xs text-destructive" />}
        </div>
    )
}

export type LinkActions = {
    busy: boolean
    unlink: (link: ItemLink) => void
    setSynced: (link: ItemLink, synced: boolean) => void
    /** Opens where the item's updates are listed, or the dialog that adds this thread to them. */
    showUpdates: (link: ItemLink) => void
}

/** One linked channel, thread or message of an item. Someone who is not in its channel sees that it is there, no more. */
export function LinkedThread({
    link,
    canEdit,
    actions,
}: {
    link: ItemLink
    canEdit: boolean
    actions: LinkActions
}) {
    const service = conversationService(link.source)
    const serviceName = service?.name ?? "the chat service"
    const name = linkName(link)
    const stored = link.synced || link.withChannel
    // The question is for the first thread kept of a channel that keeps nothing: after that, its members know.
    const sync = (synced: boolean) =>
        synced && !link.keepsThread
            ? confirm(
                  {
                      title: `Keep this thread's messages in ${productName}?`,
                      about: `Members of ${link.channelName ? "# " + link.channelName : "the channel"} can then read the thread in ${productName}, its earlier messages too. ${serviceName} posts a notice in the thread that says so.`,
                      action: "Keep its messages",
                  },
                  () => actions.setSynced(link, true),
              )
            : actions.setSynced(link, synced)
    const title = (
        <>
            <strong className="text-sm font-semibold group-hover:text-(--link)">
                {name} {link.url && <ArrowUpRight size={13} className="inline text-muted" />}
            </strong>
            <small className="block text-xs text-muted">
                {link.linkedBy ? "Linked by " + link.linkedBy + ", " : "Linked "}
                <time dateTime={link.linkedAt}>{dayOnly(link.linkedAt)}</time>
                {link.archived && " · archived"}
            </small>
        </>
    )
    return (
        <li className="grid gap-2.5 px-3 py-2.5 not-first:border-t not-first:border-line">
            <div className="flex items-center gap-2">
                {link.member ? (
                    <ConversationMark source={link.source} size={17} />
                ) : (
                    <Lock size={15} className="text-muted" aria-hidden />
                )}
                {link.url ? (
                    <a
                        className="group min-w-0 flex-1 wrap-anywhere"
                        href={link.url}
                        target="_blank"
                        rel="noreferrer"
                    >
                        {title}
                    </a>
                ) : (
                    <span className="min-w-0 flex-1 wrap-anywhere">{title}</span>
                )}
                {link.member && link.thread && (link.updates || canEdit) && !link.archived && (
                    <Button variant="outline" size="xs" onClick={() => actions.showUpdates(link)}>
                        {link.updates ? "Updates on" : "Post updates here…"}
                    </Button>
                )}
                {canEdit && (
                    <IconAction
                        label={"Unlink " + name}
                        disabled={actions.busy}
                        onClick={() => actions.unlink(link)}
                    >
                        <Link2Off />
                    </IconAction>
                )}
            </div>
            {link.member && link.thread && link.withChannel && (
                <p className="text-xs text-muted">Kept with its channel.</p>
            )}
            {link.member && link.thread && !link.withChannel && !link.archived && canEdit && (
                <label className="flex items-center justify-between gap-4 text-sm">
                    <span className="min-w-0">
                        Keep this thread's messages in {productName}
                        <small className="block text-xs text-muted">
                            Members of {link.channelName ? "# " + link.channelName : "the channel"}{" "}
                            can read them here.
                        </small>
                    </span>
                    <Switch
                        size="sm"
                        aria-label={"Keep the messages of " + name}
                        checked={link.synced}
                        disabled={actions.busy}
                        onCheckedChange={sync}
                    />
                </label>
            )}
            {link.member && link.channelId && link.thread && stored && <Kept link={link} />}
        </li>
    )
}
