import type { ReactNode } from "react"
import type { InboxEntry } from "@kam/api"
import { Button, cn } from "@kam/ui"
import { Bell, Check, CircleDot } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { DateText } from "../../../../shared/components/DateText"
import type { Inbox } from "../../hooks/useInbox"

/** What a row of one kind is given: its entries, newest first, and the inbox to mark them in. */
export type RowProps = { group: InboxEntry[]; inbox: Inbox }

export function SeenButton({
    group,
    inbox,
    name,
    className = "",
}: RowProps & { name: string; className?: string }) {
    const seen = group.every((entry) => entry.seen)
    const label = seen ? "Mark as unread" : "Mark as read"
    return (
        <Button
            variant="ghost"
            size="icon-sm"
            // The dot at the row's start says whether it is read; the button shows where the pointer or focus is.
            className={
                "text-ink-faint opacity-0 group-hover/entry:opacity-100 focus-visible:opacity-100 pointer-coarse:opacity-100 " +
                className
            }
            disabled={inbox.update.isPending}
            onClick={() =>
                inbox.update.mutate({ ids: group.map((entry) => entry.id), seen: !seen })
            }
            aria-label={label + " · " + name}
            title={label}
        >
            {seen ? <CircleDot size={14} /> : <Check size={15} />}
        </Button>
    )
}

/** The room of the second row action that only reminders have, so every row's time ends at one edge. */
export function SpareAction({ className }: { className?: string }) {
    return <span aria-hidden className={cn("size-ctl-sm shrink-0", className)} />
}

/**
 * The frame every kind of row shares: one line high where it can be, with the unread dot at its start. On a phone the
 * time goes under the title, which may take two lines.
 */
export const entryLook =
    "group/entry flex items-center gap-2.5 border-b border-line pr-2 pl-3 hover:bg-hover sm:pl-4"

export function UnreadDot({ seen }: { seen: boolean }) {
    return (
        <span
            aria-hidden
            className={"size-2 shrink-0 rounded-full " + (seen ? "" : "bg-primary")}
        />
    )
}

/** The round mark of an entry without a person, the size of a face. */
export function EntryMark({ children }: { children: ReactNode }) {
    return (
        <span className="grid size-5 shrink-0 place-items-center rounded-full bg-hover text-primary-text [&_svg]:size-3">
            {children}
        </span>
    )
}

export function EntryTime({ at, className = "" }: { at: string; className?: string }) {
    return (
        <DateText at={at} form="time" className={"shrink-0 text-xs text-ink-faint " + className} />
    )
}

/** An entry of a kind this app does not know yet, by the title, text and link every entry has. */
export function PlainRow({ group, inbox }: RowProps) {
    const entry = group[0]
    return (
        <div className={entryLook}>
            <UnreadDot seen={group.every((one) => one.seen)} />
            <AppLink
                href={entry.link || "/inbox"}
                className="flex min-h-12 min-w-0 flex-1 items-center gap-2.5 py-1.5"
            >
                <EntryMark>
                    <Bell aria-hidden />
                </EntryMark>
                <span className="min-w-0 flex-1">
                    <span className="block truncate text-sm font-semibold max-md:line-clamp-2 max-md:whitespace-normal">
                        {entry.title}
                    </span>
                    {entry.text && (
                        <span className="block truncate text-xs text-ink-faint">{entry.text}</span>
                    )}
                    <EntryTime at={entry.at} className="block md:hidden" />
                </span>
            </AppLink>
            <EntryTime at={entry.at} className="max-md:hidden" />
            <SpareAction className="max-md:hidden" />
            <SeenButton group={group} inbox={inbox} name={entry.title} />
        </div>
    )
}
