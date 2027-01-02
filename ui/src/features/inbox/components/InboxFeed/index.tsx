import { useState } from "react"
import { Button, SearchInput, Segmented, SegmentedItem } from "@kam/ui"
import { ListChecks } from "@kam/ui/icons"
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
    const searching = !!inbox.query.trim()
    return (
        <div className="flex flex-wrap items-center gap-3 text-xs">
            <Segmented
                aria-label="Show"
                value={[filter]}
                onValueChange={([label]) => label && inbox.setFilter(label as typeof filter)}
            >
                {filters.map((label) => (
                    <SegmentedItem key={label} value={label}>
                        {label}
                    </SegmentedItem>
                ))}
            </Segmented>
            {/* The search keeps its place at the end while the button beside it changes its words. */}
            <Button
                className="ml-auto"
                variant="outline"
                size="sm"
                disabled={
                    searching
                        ? !pending.length || update.isPending
                        : !inbox.unread || readAll.isPending
                }
                onClick={() =>
                    searching ? update.mutate({ ids: pending, seen: true }) : readAll.mutate()
                }
            >
                <ListChecks size={15} />
                {searching ? "Mark these as read" : "Mark all as read"}
            </Button>
            <SearchInput
                size="sm"
                className="w-56 max-sm:w-full"
                aria-label="Search inbox"
                placeholder="Search inbox"
                value={inbox.query}
                onChange={(e) => inbox.setQuery(e.target.value)}
            />
        </div>
    )
}

function Older({ inbox }: { inbox: Inbox }) {
    const { entries } = inbox
    // With a search that matches nothing, the empty state offers the way out instead.
    if (!entries.hasNextPage || (inbox.query.trim() && !inbox.visible.length)) return null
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
    // Whether entries were here before, so an empty inbox knows it was just cleared.
    const [hadEntries, setHadEntries] = useState(false)
    if (groups.length && !hadEntries) setHadEntries(true)
    return (
        <div>
            <Tools inbox={inbox} />
            <ErrorText error={inbox.update.error} className="mt-3 text-bad" />
            <ErrorText error={inbox.readAll.error} className="mt-3 text-bad" />
            <RootNotices />
            {entries.error && <p role="alert">{entries.error.message}</p>}
            {entries.isPending && (
                <div className="mt-6">
                    <LoadingNotices />
                </div>
            )}
            {entries.isSuccess && !groups.length && (
                <InboxEmpty inbox={inbox} cleared={hadEntries} />
            )}
            <div
                {...rows.list}
                className={groups.length ? "mt-4 overflow-clip rounded-lg border border-line" : ""}
            >
                {rows.parts.map((part) => {
                    if ("space" in part)
                        return <div key={part.key} aria-hidden style={{ height: part.space }} />
                    const i = part.index
                    const group = groups[i]
                    return (
                        <div key={group[0].id} data-row={i}>
                            {(!i || dayName(groups[i - 1][0].at) !== dayName(group[0].at)) && (
                                <h3 className="flex h-row items-center border-b border-line bg-sub px-4 text-xs font-semibold text-ink-faint">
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
