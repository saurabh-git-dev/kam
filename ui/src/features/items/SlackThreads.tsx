import { ArrowUpRight } from "@kam/ui/icons"
import type { ItemLink } from "@kam/api"
import { useSlackMessages } from "../../providers/discussion/slack/Source"
import { discussionKeys } from "../../shared/api/hooks/discussions"
import { itemAt } from "../../shared/api/hooks/items"
import { slackApi } from "../../shared/api/hooks/slack"
import { useAction } from "../../shared/api/useAction"
import { useItemLinks } from "./hooks/useItemLinks"

// The comments of an item that were shared into its linked Slack threads.

/** The item's Slack threads in channels the reader is in: a comment is shared there, and its copies are named. */
const useSharedThreads = (itemURL: string) =>
    useItemLinks(itemURL).filter((one) => one.source === "slack" && one.member && one.thread)

const threadName = (threads: ItemLink[], index: number) =>
    (threads[index].channelName ? "#" + threads[index].channelName : "Slack thread") +
    (threads.length > 1 ? " (" + (index + 1) + ")" : "")

export function SharedCopyNote({ itemURL, commentId }: { itemURL: string; commentId: number }) {
    const threads = useSharedThreads(itemURL)
    return threads.some((thread) => thread.shared?.includes(commentId)) ? (
        <p className="text-xs text-ink-faint">The copy already shared to Slack won’t change.</p>
    ) : null
}

export function SharedComment({ itemURL, commentId }: { itemURL: string; commentId: number }) {
    const threads = useSharedThreads(itemURL)
    const shared = threads.some((thread) => thread.shared?.includes(commentId))
    const copies = useSlackMessages(itemURL, shared ? commentId : 0, true)
    return threads.map((thread, index) =>
        thread.shared?.includes(commentId) ? (
            <span key={thread.id} className="mr-3 text-xs text-ink-faint">
                {copies.length === 1 ? (
                    <a href={copies[0].url} target="_blank" rel="noreferrer" title="Open in Slack">
                        Shared to {threadName(threads, index)}{" "}
                        <ArrowUpRight size={11} className="inline" />
                    </a>
                ) : (
                    "Shared to " + threadName(threads, index)
                )}
            </span>
        ) : null,
    )
}

export function useShareComment(itemURL: string, commentId: number) {
    const threads = useSharedThreads(itemURL)
    const change = useAction(
        {
            mutationFn: (run: (at: { key: string; item: string }) => Promise<unknown>) =>
                run(itemAt(itemURL)),
        },
        [discussionKeys.links(itemURL)],
    )
    const entries = threads.flatMap((thread, index) =>
        thread.shared?.includes(commentId)
            ? []
            : [
                  {
                      label: "Share to " + threadName(threads, index),
                      run: () =>
                          change.mutate((at) =>
                              slackApi.shareComment({
                                  ...at,
                                  thread: String(thread.id),
                                  body: { commentId },
                              }),
                          ),
                  },
              ],
    )
    return { entries, change }
}
