import type { ItemPlace } from "@kam/api"
import {
    Badge,
    Button,
    Dialog,
    DialogBody,
    DialogContent,
    DialogDescription,
    DialogHeader,
    DialogTitle,
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { showDiscussionThreadOptions } from "../../../../shared/api/hooks/discussions"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { dayOnly } from "../../../../shared/lib/dates"
import { ThreadMessages } from "../../../discussions/components/Discussions/Thread"
import { placeTitle } from "./discussionPlace"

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
    const replies = place.messages - 1
    return (
        <>
            <p className="flex flex-wrap items-center gap-x-2 text-xs text-ink-faint">
                {place.synced && "Messages synced."}
                <Button variant="link" className="h-auto p-0 text-xs" onClick={() => setOpen(true)}>
                    View {place.messages} {place.messages === 1 ? "message" : "messages"}
                </Button>
                {syncOff && <SyncOff />}
            </p>
            <Dialog open={open} onOpenChange={setOpen}>
                <DialogContent size="lg">
                    <DialogHeader className="border-b border-line">
                        <DialogTitle>{placeTitle(place)}</DialogTitle>
                        <DialogDescription>
                            {place.startedAt && "Thread of " + dayOnly(place.startedAt) + " · "}
                            {replies === 1 ? "1 reply" : replies + " replies"}
                        </DialogDescription>
                    </DialogHeader>
                    <DialogBody className="pt-4">
                        {thread.data && (
                            <ThreadMessages
                                channel={place.channelId}
                                thread={thread.data}
                                source={place.source}
                            />
                        )}
                        {thread.isPending && <p className="text-sm text-ink-faint">Loading…</p>}
                        <ErrorText error={thread.error} />
                    </DialogBody>
                </DialogContent>
            </Dialog>
        </>
    )
}
