import type { ItemPlace } from "@kam/api"
import { Badge, Button, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { showDiscussionThreadOptions } from "../../../../shared/api/hooks/discussions"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { ThreadMessages } from "../../../discussions/components/Discussions/Thread"

/** Says that a linked thread is no longer kept up to date, with the reason for whoever points at it or focuses it. */
function SyncOff() {
    return (
        <Tooltip>
            <TooltipTrigger render={<Badge variant="outline" tabIndex={0} />}>
                Sync off
            </TooltipTrigger>
            <TooltipContent>
                This channel's sync is turned off, so new messages of this thread are not kept.
            </TooltipContent>
        </Tooltip>
    )
}

/** The messages kam keeps of a linked thread, read on demand and never written here. */
export function KeptMessages({ place }: { place: ItemPlace }) {
    const [open, setOpen] = useState(false)
    const thread = useQuery({
        ...showDiscussionThreadOptions(place.channelId ?? "", place.thread),
        enabled: open && !!place.channelId,
    })
    if (!place.channelId || !place.thread) return null
    const syncOff = place.sync === "off" && !!place.linkId && !place.archived
    if (!place.messages) {
        if (syncOff) return <SyncOff />
        return place.importing ? (
            <p className="text-xs text-ink-faint">Its messages are being brought in.</p>
        ) : null
    }
    return (
        <div className="grid gap-2.5">
            <p className="flex flex-wrap items-center gap-x-2 text-xs text-ink-faint">
                {place.synced && "Messages synced."}
                <Button
                    variant="link"
                    className="h-auto p-0 text-xs"
                    aria-expanded={open}
                    onClick={() => setOpen(!open)}
                >
                    {open ? "Hide" : "Show"} {place.messages}{" "}
                    {place.messages === 1 ? "message" : "messages"}
                </Button>
                {syncOff && <SyncOff />}
            </p>
            {open && thread.data && (
                <div className="rounded-md border border-line p-3">
                    <ThreadMessages
                        channel={place.channelId}
                        thread={thread.data}
                        source={place.source}
                    />
                </div>
            )}
            {open && <ErrorText error={thread.error} className="text-xs text-bad" />}
        </div>
    )
}
