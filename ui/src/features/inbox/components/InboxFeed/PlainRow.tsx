import type { InboxEntry } from "@kam/api"
import { Button } from "@kam/ui"
import { Bell, Check } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { fullText, timeText } from "../../../../shared/lib/dates"
import type { Inbox } from "../../hooks/useInbox"

/** What a row of one kind is given: its entries, newest first, and the inbox to mark them in. */
export type RowProps = { group: InboxEntry[]; inbox: Inbox }

export function SeenButton({
    group,
    inbox,
    name,
    className,
}: RowProps & { name: string; className?: string }) {
    const seen = group.every((entry) => entry.seen)
    const label = seen ? "Mark as unread" : "Mark as read"
    return (
        <Button
            variant="ghost"
            size="icon-sm"
            className={className}
            disabled={inbox.update.isPending}
            onClick={() =>
                inbox.update.mutate({ ids: group.map((entry) => entry.id), seen: !seen })
            }
            aria-label={label + " · " + name}
            title={label}
        >
            {seen ? (
                <Check size={15} className="text-muted" />
            ) : (
                <span className="size-2 rounded-full bg-blue-500" />
            )}
        </Button>
    )
}

export function EntryTime({ at, className = "" }: { at: string; className?: string }) {
    return (
        <time
            className={"shrink-0 text-xs text-muted " + className}
            title={fullText(at)}
            dateTime={at}
        >
            {timeText(at)}
        </time>
    )
}

/** An entry of a kind this app does not know yet, by the title, text and link every entry has. */
export function PlainRow({ group, inbox }: RowProps) {
    const entry = group[0]
    return (
        <>
            <div
                className={
                    "flex items-center gap-2 px-2 py-1 hover:bg-soft sm:px-4 " +
                    (group.every((one) => one.seen) ? "" : "bg-blue-500/4.5")
                }
            >
                <AppLink
                    href={entry.link || "/inbox"}
                    className="flex min-w-0 flex-1 items-start gap-3 py-3"
                >
                    <span className="mt-0.5 shrink-0 rounded-full bg-soft p-1.5 text-accent">
                        <Bell size={15} aria-hidden />
                    </span>
                    <span className="min-w-0 flex-1 pl-1">
                        <span className="block truncate text-sm font-semibold">{entry.title}</span>
                        {entry.text && (
                            <span className="mt-1 line-clamp-2 text-[13px] text-muted">
                                {entry.text}
                            </span>
                        )}
                    </span>
                </AppLink>
                <EntryTime at={entry.at} />
                <SeenButton group={group} inbox={inbox} name={entry.title} />
            </div>
            <div className="border-b border-line" />
        </>
    )
}
