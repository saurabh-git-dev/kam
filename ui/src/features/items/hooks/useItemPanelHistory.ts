import type { ItemActivitiesAnswer, ItemCommentsAnswer } from "@kam/api"
import { useInfiniteQuery } from "@tanstack/react-query"
import { itemActivitiesOptions, itemCommentsOptions } from "../../../shared/api/hooks/items"
import { privateAnswer } from "../../pilot/PilotReply"
import { activityRow, commentParts, type DeletedLine } from "../historyAnswers"
import type { Entry } from "../components/ItemPanel/context"
import { showsComments, type FeedFilter } from "../feedFilters"
import { feedRows, startedAt } from "../feedRows"
import { useDevelopment } from "../DevelopmentLinks"
import { foldMerges, mergeComments } from "../mergedEntries"

type Event = { id: number; at: string; completed: boolean }

export type Said = Entry | DeletedLine

export const isEntry = (one: Said): one is Entry => "field" in one

/**
 * A comment with its replies. `gone` is a first comment that was deleted; neither is there when it was deleted for
 * good before its replies were let go.
 */
export type Thread = { id: number; first?: Entry; gone?: DeletedLine; replies: Said[] }

export function threadsOf(comments: Entry[], deleted: DeletedLine[] = []) {
    const threads: Thread[] = []
    for (const one of [...comments, ...deleted].toSorted((a, b) => a.id - b.id)) {
        const thread = one.replyTo ? threads.find((each) => each.id === one.replyTo) : undefined
        if (thread) thread.replies.push(one)
        else if (one.replyTo) threads.push({ id: one.replyTo, replies: [one] })
        else if (isEntry(one)) threads.push({ id: one.id, first: one, replies: [] })
        else threads.push({ id: one.id, gone: one, replies: [] })
    }
    threads.sort((a, b) => a.id - b.id)
    return threads
}

export type Loaded = { comments?: ItemCommentsAnswer; activities?: ItemActivitiesAnswer }

function joined<T extends object>(pages: T[] | undefined, join: (all: T, page: T) => T) {
    return pages?.length ? pages.slice(1).reduce(join, pages[0]) : undefined
}

export function useItemPanelHistory(url: string, filter: FeedFilter) {
    const development = useDevelopment(url)
    const known =
        !development.isError && development.data?.ready ? (development.data.activity ?? []) : []
    const comments = useInfiniteQuery({
        ...itemCommentsOptions(url),
        enabled: showsComments(filter),
    })
    // Reactions to comments are in the log, shown only under All.
    const activity = useInfiniteQuery({
        ...itemActivitiesOptions(url, filter === "All"),
        enabled: filter !== "Comments",
    })
    const loaded: Loaded = {
        comments: joined(comments.data?.pages, (all, page) => ({
            comments: [...page.comments, ...all.comments],
            next: page.next,
        })),
        activities: joined(activity.data?.pages, (all, page) => ({
            ...all,
            activities: [...all.activities, ...page.activities],
            next: page.next,
        })),
    }
    const reads = [
        ...(showsComments(filter) ? [comments] : []),
        ...(filter !== "Comments" ? [activity] : []),
    ]
    return {
        ...historyOf(loaded, filter, known),
        reading: {
            pending: reads.some((read) => read.isPending && read.fetchStatus !== "idle"),
            error: reads.find((read) => read.error)?.error ?? null,
            more: reads.some((read) => read.hasNextPage),
            loadingMore: reads.some((read) => read.isFetchingNextPage),
            /** Older pages, or the read ones again. Asking for one of them stops the other. */
            fetching: reads.some((read) => read.isFetching),
            loadMore: () => {
                for (const read of reads) if (read.hasNextPage) void read.fetchNextPage()
            },
        },
    }
}

/** The history of an item as the feed shows it, with the code host events the person may see (`known`). */
export function historyOf<E extends Event>(loaded: Loaded, filter: FeedFilter, known: E[]) {
    // A link to code that the Development panel lets this person open shows as its event, with its title.
    const opened = new Set(known.map((one) => one.id))
    const said = commentParts(loaded.comments?.comments ?? [])
    const comments = said.rows
    const read = showsComments(filter)
    const log = filter === "Comments" ? [] : (loaded.activities?.activities ?? []).map(activityRow)
    const changes = log.filter((h) => h.field !== "code" || !opened.has(h.id))
    const threads = read ? threadsOf(comments, said.deleted) : []
    // While older pages are not read, what is older than them waits with them.
    const since = [
        loaded.comments?.next ? threads[0] && startedAt(threads[0]) : undefined,
        loaded.activities?.next ? log.at(-1)?.at : undefined,
    ]
        .filter((at) => at !== undefined)
        .toSorted((a, b) => Date.parse(b) - Date.parse(a))[0]
    const events = filter === "Comments" ? [] : known
    // One merge is one entry: the status change shows the pull request, which has no entry of its own then.
    const merges = foldMerges(changes, events)
    const pilot = said.pilot
    return {
        comments,
        threads,
        feed: feedRows(filter, {
            threads,
            log: changes,
            events: events.filter((one) => !merges.folded.has(one.id)),
            since,
        }),
        inOrder: threads.flatMap((each) => [
            ...(each.first ? [each.first] : []),
            ...each.replies.filter(isEntry),
        ]),
        merges,
        // The bot's merge comment shows its pull request in every view, from the viewer's own development entries.
        mergeRefs: mergeComments(comments, known),
        reactions: said.reactions,
        revised: said.revised,
        /** Every comment read, deleted ones too. */
        commentIds: [...said.rows, ...said.deleted].map((one) => one.id),
        files: said.files,
        answers: new Map(pilot.map((one) => [one.answerId, one])),
        /** Pilot's answer to a comment that only the person who asked sees. It shows as a reply, but it is no comment. */
        mineOnly: (question: number) =>
            privateAnswer(pilot.find((one) => one.questionId === question)),
        replyTo: (question: number) => pilot.find((one) => one.questionId === question),
    }
}
export type ItemPanelHistory = ReturnType<typeof useItemPanelHistory>
