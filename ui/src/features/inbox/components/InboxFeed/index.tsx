import { Button, Input } from "@kam/ui"
import { ListChecks, Search } from "@kam/ui/icons"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingNotices } from "../../../../shared/components/LoadingPages"
import { dayOf, dayOnly, today } from "../../../../shared/lib/dates"
import { filters, useInbox, type Inbox } from "../../hooks/useInbox"
import { shownAt, useReminderInbox, type ReminderInbox } from "../../hooks/useReminderInbox"
import { RootNotices } from "../../RootNotices"
import { InboxEmpty } from "./InboxEmpty"
import { NoticeGroup } from "./NoticeGroup"
import { ReminderEntryRow } from "./ReminderEntry"

function day(at: string) {
    const date = dayOf(at)
    if (date === today()) return "Today"
    return date === dayOf(Date.now() - 24 * 60 * 60 * 1000) ? "Yesterday" : dayOnly(at)
}

function Tools({ inbox, reminders }: { inbox: Inbox; reminders: ReminderInbox }) {
    const { filter, update, readAll, pending } = inbox
    return (
        <div className="flex flex-wrap items-center gap-3 text-xs">
            <div className="no-scrollbar flex max-w-full items-center overflow-auto rounded-lg border border-line bg-soft p-1">
                {filters.map((label) => (
                    <button
                        type="button"
                        key={label}
                        aria-pressed={filter === label}
                        onClick={() => inbox.setFilter(label)}
                        className="flex items-center gap-1 rounded-md px-2 py-1.5 font-medium text-muted hover:text-foreground aria-pressed:bg-panel aria-pressed:text-foreground aria-pressed:shadow-sm"
                    >
                        {label}
                        {label === "Unread" && (
                            <span className="rounded-sm bg-blue-500/10 px-1 text-accent">
                                {inbox.unread + reminders.unread}
                            </span>
                        )}
                    </button>
                ))}
            </div>
            <div className="relative ml-auto flex min-w-32 flex-1 items-center sm:max-w-56">
                <Search size={14} className="pointer-events-none absolute left-2 text-muted" />
                <Input
                    type="search"
                    aria-label="Search inbox"
                    placeholder="Search inbox"
                    className="mt-0 pl-7"
                    value={inbox.query}
                    onChange={(e) => inbox.setQuery(e.target.value)}
                />
            </div>
            {inbox.query.trim() ? (
                <Button
                    variant="outline"
                    size="sm"
                    disabled={!pending.length || update.isPending}
                    onClick={() => update.mutate({ ids: pending, seen: true })}
                >
                    <ListChecks size={15} />
                    Mark visible as read
                </Button>
            ) : (
                <Button
                    variant="outline"
                    size="sm"
                    disabled={(!inbox.unread && !reminders.unread) || readAll.isPending}
                    onClick={() => {
                        readAll.mutate()
                        if (reminders.unread) reminders.readAll.mutate()
                    }}
                >
                    <ListChecks size={15} />
                    Mark all as read
                </Button>
            )}
        </div>
    )
}

function Older({ inbox }: { inbox: Inbox }) {
    const { notices } = inbox
    if (!notices.hasNextPage) return null
    return (
        <div className="mt-4 flex justify-center">
            <Button
                variant="outline"
                size="sm"
                disabled={notices.isFetchingNextPage}
                onClick={() => void notices.fetchNextPage()}
            >
                {notices.isFetchingNextPage ? "Loading…" : "Load older notifications"}
            </Button>
        </div>
    )
}

export function InboxFeed({ workspace }: { workspace: string }) {
    const inbox = useInbox(workspace)
    const { notices } = inbox
    // An error hides what was there before it, unless it only failed to load older pages.
    const groups = notices.error && !notices.isFetchNextPageError ? [] : inbox.groups
    const reminders = useReminderInbox(workspace, inbox.filter === "Unread", inbox.query)
    // Reminder runs older than the notices loaded so far wait for the older pages, so the days stay in order.
    const oldest = notices.hasNextPage ? Date.parse(groups.at(-1)?.[0].at ?? "") : 0
    const entries = [
        ...groups.map((group) => ({ at: group[0].at, group, run: undefined })),
        ...reminders.visible
            .filter((run) => !(Date.parse(shownAt(run)) < oldest))
            .map((run) => ({ at: shownAt(run), group: undefined, run })),
    ].toSorted((a, b) => Date.parse(b.at) - Date.parse(a.at))
    return (
        <div>
            <Tools inbox={inbox} reminders={reminders} />
            <ErrorText error={inbox.update.error} className="mt-3 text-red-500" />
            <ErrorText error={inbox.readAll.error} className="mt-3 text-red-500" />
            <ErrorText error={reminders.error} className="mt-3 text-red-500" />
            <RootNotices />
            {notices.error && <p role="alert">{notices.error.message}</p>}
            {notices.isPending && (
                <div className="mt-6">
                    <LoadingNotices />
                </div>
            )}
            {notices.isSuccess && !entries.length && <InboxEmpty inbox={inbox} />}
            {entries.map((entry, i) => (
                <div key={entry.run ? "run-" + entry.run.id : entry.group[0].itemId}>
                    {(!i || day(entries[i - 1].at) !== day(entry.at)) && (
                        <h3 className="mt-6 mb-2 text-xs font-semibold text-muted">
                            {day(entry.at)}
                        </h3>
                    )}
                    {entry.run ? (
                        <ReminderEntryRow entry={entry.run} inbox={reminders} />
                    ) : (
                        <NoticeGroup group={entry.group} update={inbox.update} />
                    )}
                </div>
            ))}
            <Older inbox={inbox} />
        </div>
    )
}
