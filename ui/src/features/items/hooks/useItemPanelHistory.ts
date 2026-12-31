import type { ItemActivitiesAnswer, ItemCommentsAnswer } from "@kam/api"
import { useInfiniteQuery } from "@tanstack/react-query"
import { useState } from "react"
import { itemActivitiesOptions, itemCommentsOptions } from "../../../shared/api/hooks/items"
import { privateAnswer } from "../../pilot/PilotReply"
import { activityRow, commentParts, type DeletedLine } from "../historyAnswers"
import type { Entry, ItemTab } from "../components/ItemPanel/context"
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

export function useItemPanelHistory(url: string, current: ItemTab) {
    const development = useDevelopment(url)
    const known =
        !development.isError && development.data?.ready ? (development.data.activity ?? []) : []
    const comments = useInfiniteQuery({
        ...itemCommentsOptions(url),
        enabled: current === "Comments",
    })
    // Reactions to comments are in the log, shown only when asked.
    const [reactionsShown, showReactions] = useState(false)
    const activity = useInfiniteQuery({
        ...itemActivitiesOptions(url, reactionsShown),
        enabled: current === "Activities",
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
    const read = current === "Activities" ? activity : comments
    return {
        ...historyOf(loaded, current, known),
        reactionsShown,
        showReactions,
        reading: {
            pending: read.isPending && read.fetchStatus !== "idle",
            error: read.error,
            more: read.hasNextPage,
            loadingMore: read.isFetchingNextPage,
            /** Older pages, or the read ones again. Asking for one of them stops the other. */
            fetching: read.isFetching,
            loadMore: () => void read.fetchNextPage(),
        },
    }
}

/** The history of an item as the tab shows it, with the code host events the person may see (`known`). */
export function historyOf<E extends Event>(loaded: Loaded, current: ItemTab, known: E[]) {
    // A link to code that the Development panel lets this person open shows as its event, with its title.
    const opened = new Set(known.map((one) => one.id))
    const said = commentParts(loaded.comments?.comments ?? [])
    const comments = said.rows
    const log = (loaded.activities?.activities ?? [])
        .map(activityRow)
        .filter((h) => h.field !== "code" || !opened.has(h.id))
    const history = current === "Activities" ? log : comments
    // While older pages are not read, older events wait with them.
    const oldest = loaded.activities?.next ? log.at(-1)?.at : undefined
    const events =
        current === "Activities"
            ? known.filter((one) => !oldest || Date.parse(one.at) >= Date.parse(oldest))
            : []
    // One merge is one entry: the status change shows the pull request, which has no entry of its own then.
    const merges = foldMerges(history, events)
    const timeline: (Entry | E)[] = events.length
        ? [...history, ...events.filter((one) => !merges.folded.has(one.id))].toSorted(
              (a, b) => Date.parse(b.at) - Date.parse(a.at),
          )
        : history
    const pilot = said.pilot
    const threads = threadsOf(comments, said.deleted)
    return {
        comments,
        threads,
        inOrder: threads.flatMap((each) => [
            ...(each.first ? [each.first] : []),
            ...each.replies.filter(isEntry),
        ]),
        timeline,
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
