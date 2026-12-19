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
import type { Inbox } from "../../hooks/useInbox"

/** Why nothing shows: nothing came, all is read, or the filter and search hide it. */
function words(inbox: Inbox) {
    if (!inbox.rows.length)
        return { title: "Nothing new", about: "You’ll see mentions, assignments and replies here." }
    if (inbox.filter === "Unread" && !inbox.query)
        return {
            title: "You’re all caught up",
            about: "You’ll see mentions, assignments and replies here.",
        }
    return {
        title: "No matching notifications",
        about: "Change the filter or the search words to see more.",
    }
}

/** The inbox when no notice shows. */
export function InboxEmpty({ inbox }: { inbox: Inbox }) {
    const { title, about } = words(inbox)
    return (
        <Empty className="mt-6 border border-line">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <InboxIcon />
                </EmptyMedia>
                <EmptyTitle>{title}</EmptyTitle>
                <EmptyDescription>{about}</EmptyDescription>
            </EmptyHeader>
            {!!inbox.rows.length && (
                <EmptyContent>
                    <Button variant="outline" size="sm" onClick={inbox.reset}>
                        Show all notifications
                    </Button>
                </EmptyContent>
            )}
        </Empty>
    )
}
