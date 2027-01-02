import {
    Button,
    Empty,
    EmptyContent,
    EmptyDescription,
    EmptyHeader,
    EmptyMedia,
    EmptyTitle,
} from "@kam/ui"
import { Inbox as InboxIcon } from "@kam/ui/icons"
import { LivelyMark } from "../../../../shared/lively/LivelyMark"
import type { Inbox } from "../../hooks/useInbox"

function words(inbox: Inbox) {
    // The Unread tab reads only unread entries, so an empty one means none are left.
    if (inbox.filter === "Unread" && !inbox.query)
        return {
            title: "You’re all caught up",
            about: "You’ll see mentions, assignments and replies here.",
        }
    if (!inbox.rows.length)
        return { title: "Nothing new", about: "You’ll see mentions, assignments and replies here." }
    return {
        title: "No matching notifications",
        about: "Change the filter or the search words to see more.",
    }
}

/** `cleared` when the last entry went while the inbox was open: the mark hops once before it dozes. */
export function InboxEmpty({ inbox, cleared }: { inbox: Inbox; cleared: boolean }) {
    const { title, about } = words(inbox)
    const caughtUp = inbox.filter === "Unread" && !inbox.query
    return (
        <Empty className="mt-6">
            <EmptyHeader>
                {caughtUp ? (
                    <EmptyMedia className="size-8">
                        <LivelyMark
                            size={24}
                            loop="doze"
                            onShow={{ kind: "inbox-empty", mood: cleared ? "hop" : "wake" }}
                        />
                    </EmptyMedia>
                ) : (
                    <EmptyMedia variant="icon">
                        <InboxIcon />
                    </EmptyMedia>
                )}
                <EmptyTitle>{title}</EmptyTitle>
                <EmptyDescription>{about}</EmptyDescription>
            </EmptyHeader>
            {(inbox.filter !== "All" || !!inbox.rows.length) && (
                <EmptyContent>
                    <Button variant="outline" size="sm" onClick={inbox.reset}>
                        Show all
                    </Button>
                </EmptyContent>
            )}
        </Empty>
    )
}
