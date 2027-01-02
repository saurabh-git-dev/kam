import { Button, Input } from "@kam/ui"
import { ListChecks, Search } from "@kam/ui/icons"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingNotices } from "../../../../shared/components/LoadingPages"
import { dayName } from "../../../../shared/lib/dates"
import { useWindowedRows } from "../../../../shared/lib/windowedRows"
import { filters, useInbox, type Inbox } from "../../hooks/useInbox"
import { RootNotices } from "../../RootNotices"
import { InboxEmpty } from "./InboxEmpty"
import { EntryRow } from "./kinds"

function Tools({ inbox }: { inbox: Inbox }) {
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
                                {inbox.unread}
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
                    disabled={!inbox.unread || readAll.isPending}
                    onClick={() => readAll.mutate()}
                >
                    <ListChecks size={15} />
                    Mark all as read
                </Button>
            )}
        </div>
    )
}

function Older({ inbox }: { inbox: Inbox }) {
    const { entries } = inbox
    if (!entries.hasNextPage) return null
    return (
        <div className="mt-4 flex justify-center">
            <Button
                variant="outline"
                size="sm"
                disabled={entries.isFetchingNextPage}
                onClick={() => void entries.fetchNextPage()}
            >
                {entries.isFetchingNextPage ? "Loading…" : "Load older notifications"}
            </Button>
        </div>
    )
}

export function InboxFeed({ workspace }: { workspace: string }) {
    const inbox = useInbox(workspace)
    const { entries } = inbox
    // An error hides what was there before it, unless it only failed to load older pages.
    const groups = entries.error && !entries.isFetchNextPageError ? [] : inbox.groups
    // A long inbox draws only the entries in view.
    const rows = useWindowedRows(groups.length, { estimate: 64 })
    return (
        <div>
            <Tools inbox={inbox} />
            <ErrorText error={inbox.update.error} className="mt-3 text-red-500" />
            <ErrorText error={inbox.readAll.error} className="mt-3 text-red-500" />
            <RootNotices />
            {entries.error && <p role="alert">{entries.error.message}</p>}
            {entries.isPending && (
                <div className="mt-6">
                    <LoadingNotices />
                </div>
            )}
            {entries.isSuccess && !groups.length && <InboxEmpty inbox={inbox} />}
            <div {...rows.list}>
                {rows.parts.map((part) => {
                    if ("space" in part)
                        return <div key={part.key} aria-hidden style={{ height: part.space }} />
                    const i = part.index
                    const group = groups[i]
                    return (
                        <div key={group[0].id} data-row={i}>
                            {(!i || dayName(groups[i - 1][0].at) !== dayName(group[0].at)) && (
                                <h3 className="mt-6 mb-2 text-xs font-semibold text-muted">
                                    {dayName(group[0].at)}
                                </h3>
                            )}
                            <EntryRow group={group} inbox={inbox} />
                        </div>
                    )
                })}
            </div>
            <Older inbox={inbox} />
        </div>
    )
}
