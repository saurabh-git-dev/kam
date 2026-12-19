import { privateAnswer } from "../../pilot/PilotReply"
import type { Detail, Entry, ItemTab } from "../components/ItemPanel/context"
import { useDevelopment } from "../DevelopmentLinks"
import { foldMerges, mergeComments } from "../mergedEntries"

type Event = { id: number; at: string; completed: boolean }

/** A comment with its replies. Its first comment is gone when it was deleted. */
export type Thread = { id: number; first?: Entry; replies: Entry[] }

/** The comments, each with its replies. A thread stays together when its first comment is gone. */
export function threadsOf(comments: Entry[]) {
    const threads: Thread[] = []
    for (const one of comments) {
        const thread = one.replyTo ? threads.find((each) => each.id === one.replyTo) : undefined
        if (thread) thread.replies.push(one)
        else if (one.replyTo) threads.push({ id: one.replyTo, replies: [one] })
        else threads.push({ id: one.id, first: one, replies: [] })
    }
    threads.sort((a, b) => a.id - b.id)
    return threads
}

/** What the Comments and Activity tabs show: comments in threads, and the timeline with code host events. */
export function useItemPanelHistory(detail: Detail | undefined, url: string, current: ItemTab) {
    const development = useDevelopment(url)
    const known =
        !development.isError && development.data?.status === "ready"
            ? (development.data.activity ?? [])
            : []
    return historyOf(detail, current, known)
}

/** The history of an item as the tab shows it, with the code host events the person may see (`known`). */
export function historyOf<E extends Event>(
    detail: Detail | undefined,
    current: ItemTab,
    known: E[],
) {
    const all = detail?.history ?? []
    const comments = all.filter((h) => h.field === "comment")
    const history = current === "Activity" ? all.toReversed() : comments
    const events = current === "Activity" ? known : []
    // One merge is one entry: the status change shows the pull request, which has no entry of its own then.
    const merges = foldMerges(history, events)
    const timeline: (Entry | E)[] = events.length
        ? [...history, ...events.filter((one) => !merges.folded.has(one.id))].toSorted(
              (a, b) => Date.parse(b.at) - Date.parse(a.at),
          )
        : history
    const threads = threadsOf(comments)
    return {
        comments,
        threads,
        /** The comments in the order they are read, for the large view. */
        inOrder: threads.flatMap((each) => [...(each.first ? [each.first] : []), ...each.replies]),
        timeline,
        merges,
        // The bot's merge comment shows its pull request in every view, from the viewer's own development entries.
        mergeRefs: mergeComments(all, known),
        /** Pilot's answers, by the comment that is the answer. */
        answers: new Map(detail?.pilot.map((one) => [one.answerId, one])),
        /** Pilot's answer to a comment that only the person who asked sees. It shows as a reply, but it is no comment. */
        mineOnly: (question: number) =>
            privateAnswer(detail?.pilot.find((one) => one.questionId === question)),
    }
}
export type ItemPanelHistory = ReturnType<typeof useItemPanelHistory>
