import type { ItemPlace } from "@kam/api"
import { Button } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { showDiscussionThreadOptions } from "../../../../shared/api/hooks/discussions"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { ThreadMessages } from "../../../discussions/components/Discussions/Thread"

/** The messages kam keeps of a linked thread, read on demand and never written here. */
export function KeptMessages({ place }: { place: ItemPlace }) {
    const [open, setOpen] = useState(false)
    const thread = useQuery({
        ...showDiscussionThreadOptions(place.channelId ?? "", place.thread),
        enabled: open && !!place.channelId,
    })
    if (!place.channelId || !place.thread) return null
    if (!place.messages)
        return place.importing ? (
            <p className="text-xs text-muted">Its messages are being brought in.</p>
        ) : null
    return (
        <div className="grid basis-full gap-2.5">
            <p className="flex flex-wrap items-center gap-x-2 text-xs text-muted">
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
            {open && <ErrorText error={thread.error} className="text-xs text-destructive" />}
        </div>
    )
}
