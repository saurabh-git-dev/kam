import type { DeletedCommentsRow, ItemActivityAnswer, ItemCommentsAnswer } from "@kam/api"
import { useInfiniteQuery } from "@tanstack/react-query"
import { itemActivityOptions, itemCommentsOptions } from "../../../shared/api/hooks/items"
import { privateAnswer } from "../../pilot/PilotReply"
import type { Entry, ItemTab } from "../components/ItemPanel/context"
import { useDevelopment } from "../DevelopmentLinks"
import { foldMerges, mergeComments } from "../mergedEntries"

type Event = { id: number; at: string; completed: boolean }

/** A comment of a thread, or a deleted one that stands in its place. */
export type Said = Entry | DeletedCommentsRow

export const isEntry = (one: Said): one is Entry => "field" in one

/**
 * A comment with its replies. `gone` is a first comment that was deleted; neither is there when it was deleted for
 * good before its replies were let go.
 */
export type Thread = { id: number; first?: Entry; gone?: DeletedCommentsRow; replies: Said[] }

/** The comments and the deleted ones, each with its replies, in the order they were written. */
export function threadsOf(comments: Entry[], deleted: DeletedCommentsRow[] = []) {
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

/** The pages of comments and of the log that are read, each joined into one. */
export type Loaded = { comments?: ItemCommentsAnswer; activity?: ItemActivityAnswer }

function joined<T extends object>(pages: T[] | undefined, join: (all: T, page: T) => T) {
    return pages?.length ? pages.slice(1).reduce(join, pages[0]) : undefined
}

/**
 * What the Comments and Activity tabs show: comments in threads, and the timeline with code host events. Each tab
 * reads its own address when it is opened, a page at a time.
 */
export function useItemPanelHistory(url: string, current: ItemTab) {
    const development = useDevelopment(url)
    const known =
        !development.isError && development.data?.status === "ready"
            ? (development.data.activity ?? [])
            : []
    const comments = useInfiniteQuery({
        ...itemCommentsOptions(url),
        enabled: current === "Comments",
    })
    const activity = useInfiniteQuery({
        ...itemActivityOptions(url),
        enabled: current === "Activity",
    })
    const loaded: Loaded = {
        comments: joined(comments.data?.pages, (all, page) => ({
            ...page,
            comments: [...page.comments, ...all.comments],
            deletedComments: [...page.deletedComments, ...all.deletedComments],
            reactions: [...all.reactions, ...page.reactions],
            pilot: [...all.pilot, ...page.pilot],
            revised: [...all.revised, ...page.revised],
        })),
        activity: joined(activity.data?.pages, (all, page) => ({
            ...all,
            entries: [...all.entries, ...page.entries],
            next: page.next,
        })),
    }
    const read = current === "Activity" ? activity : comments
    return {
        ...historyOf(loaded, current, known),
        /** The tab's reading: whether it waits, failed, or has older pages to read. */
        reading: {
            pending: read.isPending && read.fetchStatus !== "idle",
            error: read.error,
            more: read.hasNextPage,
            loadingMore: read.isFetchingNextPage,
            loadMore: () => void read.fetchNextPage(),
        },
    }
}

/** The history of an item as the tab shows it, with the code host events the person may see (`known`). */
export function historyOf<E extends Event>(loaded: Loaded, current: ItemTab, known: E[]) {
    // A link to code that the Development panel lets this person open shows as its event, with its title.
    const opened = new Set(known.map((one) => one.id))
    const comments = loaded.comments?.comments ?? []
    const log = (loaded.activity?.entries ?? []).filter(
        (h) => h.field !== "code" || !opened.has(h.id),
    )
    const history = current === "Activity" ? log : comments
    // While older pages are not read, older events wait with them.
    const oldest = loaded.activity?.next ? log.at(-1)?.at : undefined
    const events =
        current === "Activity"
            ? known.filter((one) => !oldest || Date.parse(one.at) >= Date.parse(oldest))
            : []
    // One merge is one entry: the status change shows the pull request, which has no entry of its own then.
    const merges = foldMerges(history, events)
    const timeline: (Entry | E)[] = events.length
        ? [...history, ...events.filter((one) => !merges.folded.has(one.id))].toSorted(
              (a, b) => Date.parse(b.at) - Date.parse(a.at),
          )
        : history
    const pilot = loaded.comments?.pilot ?? []
    const threads = threadsOf(comments, loaded.comments?.deletedComments)
    return {
        comments,
        threads,
        /** The comments in the order they are read, for the large view. */
        inOrder: threads.flatMap((each) => [
            ...(each.first ? [each.first] : []),
            ...each.replies.filter(isEntry),
        ]),
        timeline,
        merges,
        // The bot's merge comment shows its pull request in every view, from the viewer's own development entries.
        mergeRefs: mergeComments(comments, known),
        reactions: loaded.comments?.reactions ?? [],
        /** The comments read that have more than one version. */
        revised: loaded.comments?.revised ?? [],
        /** What the log names of comments: those still there, and the deleted ones. */
        live: new Set(loaded.activity?.liveComments ?? []),
        deleted: loaded.activity?.deletedComments ?? [],
        /** Pilot's answers, by the comment that is the answer. */
        answers: new Map(pilot.map((one) => [one.answerId, one])),
        /** Pilot's answer to a comment that only the person who asked sees. It shows as a reply, but it is no comment. */
        mineOnly: (question: number) =>
            privateAnswer(pilot.find((one) => one.questionId === question)),
        /** Pilot's reply to a question. */
        replyTo: (question: number) => pilot.find((one) => one.questionId === question),
    }
}
export type ItemPanelHistory = ReturnType<typeof useItemPanelHistory>
