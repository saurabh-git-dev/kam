import { dayOnly } from "../../shared/lib/dates"
import { SlackMark } from "../../shared/components/PlatformMarks"
import { productName } from "../../shared/lib/product"
import { Link2Off, ArrowUpRight } from "@kam/ui/icons"
import { Button } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import type { ItemThread } from "@kam/api"
import { listItemThreadsOptions, slackApi } from "../../shared/api/hooks/slack"
import { useSlackMessages } from "../../providers/discussion/slack/Source"
import { itemAt, itemKeys } from "../../shared/api/hooks/items"
import {
    subscribeItemOptions,
    listItemSubscriptionsOptions,
    unsubscribeItemOptions,
} from "../../shared/api/hooks/subscriptions"
import { useAction } from "../../shared/api/useAction"
import { ErrorText } from "../../shared/components/ErrorText"

function useSlackThreads(itemURL: string) {
    const options = listItemThreadsOptions(itemURL, itemAt(itemURL))
    const threads = useQuery({ ...options, retry: false })
    const change = useAction(
        {
            mutationFn: (run: (at: { key: string; item: string }) => Promise<unknown>) =>
                run(itemAt(itemURL)),
        },
        [options.queryKey],
    )
    return { threads: threads.data ?? [], change }
}

/** The switch of a linked thread that posts the item's status and assignee changes there: a subscription of the item. */
function useThreadUpdates(itemURL: string) {
    const subscriptions = listItemSubscriptionsOptions(itemURL)
    const refresh = [
        subscriptions.queryKey,
        listItemThreadsOptions(itemURL, itemAt(itemURL)).queryKey,
        itemKeys.detail(itemURL),
    ]
    const listed = useQuery({ ...subscriptions, retry: false })
    const turnOn = useAction(subscribeItemOptions(itemURL), refresh)
    const turnOff = useAction(unsubscribeItemOptions(itemURL), refresh)
    return {
        isPending: turnOn.isPending || turnOff.isPending,
        error: listed.error ?? turnOn.error ?? turnOff.error,
        set(thread: ItemThread, on: boolean) {
            const subscription = listed.data?.items.find((one) => one.linkId === thread.id)
            if (on) turnOn.mutate({ linkId: thread.id })
            else if (subscription) turnOff.mutate(subscription.id)
        },
    }
}

/** The Slack message a comment came from, or its shared copies. Empty for people who are not in the channel. */
const threadName = (threads: ItemThread[], index: number) =>
    (threads[index].channel ? "#" + threads[index].channel : "Slack thread") +
    (threads.length > 1 ? " (" + (index + 1) + ")" : "")

export function SlackThreads({ itemURL, canEdit }: { itemURL: string; canEdit: boolean }) {
    const { threads, change } = useSlackThreads(itemURL)
    const updates = useThreadUpdates(itemURL)
    if (!threads.length) return null
    return (
        <section
            aria-label="Slack threads"
            className="mb-5.5 grid grid-cols-[minmax(0,1fr)] gap-2.5"
        >
            <header className="flex items-center gap-2.5">
                <SlackMark />
                <h3 className="text-sm font-semibold">Slack threads</h3>
                <span className="text-xs text-muted">{threads.length}</span>
            </header>
            <ul className="rounded-[9px] border border-line bg-panel">
                {threads.map((thread, index) => (
                    <li
                        key={thread.id}
                        className="grid gap-2.5 px-3 py-2.5 not-first:border-t not-first:border-line"
                    >
                        <div className="flex items-center gap-2">
                            <a
                                className="group flex min-w-0 flex-1 items-center gap-2.5 wrap-anywhere [&>svg]:flex-none"
                                href={thread.url}
                                target="_blank"
                                rel="noreferrer"
                            >
                                <SlackMark size={17} />
                                <span>
                                    <strong className="text-sm font-semibold group-hover:text-(--link)">
                                        {threadName(threads, index)}{" "}
                                        <ArrowUpRight size={13} className="inline text-muted" />
                                    </strong>
                                    <small className="block text-xs text-muted">
                                        {thread.linkedBy
                                            ? "Linked by " + thread.linkedBy + ", "
                                            : "Linked "}
                                        <time dateTime={thread.linkedAt}>
                                            {dayOnly(thread.linkedAt)}
                                        </time>
                                    </small>
                                </span>
                            </a>
                            {canEdit && (
                                <Button
                                    variant="ghost"
                                    size="icon-sm"
                                    disabled={change.isPending}
                                    title="Unlink thread"
                                    aria-label={"Unlink " + threadName(threads, index)}
                                    onClick={() =>
                                        change.mutate((at) =>
                                            slackApi.unlinkThread({
                                                ...at,
                                                thread: String(thread.id),
                                            }),
                                        )
                                    }
                                >
                                    <Link2Off size={15} />
                                </Button>
                            )}
                        </div>
                        {canEdit && (
                            <label className="flex items-center gap-2 text-sm">
                                <input
                                    type="checkbox"
                                    className="w-auto"
                                    checked={thread.updates}
                                    disabled={updates.isPending}
                                    onChange={(event) => updates.set(thread, event.target.checked)}
                                />
                                Post status and assignee changes there
                            </label>
                        )}
                    </li>
                ))}
            </ul>
            {canEdit && (
                <p className="text-xs text-muted">
                    Everyone in the channel can read what {productName} posts.
                </p>
            )}
            <ErrorText error={change.error ?? updates.error} />
        </section>
    )
}

export function SharedCopyNote({ itemURL, commentId }: { itemURL: string; commentId: number }) {
    const { threads } = useSlackThreads(itemURL)
    return threads.some((thread) => thread.shared?.includes(commentId)) ? (
        <p className="text-xs text-muted">The copy already shared to Slack won’t change.</p>
    ) : null
}

export function SharedComment({ itemURL, commentId }: { itemURL: string; commentId: number }) {
    const { threads } = useSlackThreads(itemURL)
    const shared = threads.some((thread) => thread.shared?.includes(commentId))
    const copies = useSlackMessages(itemURL, shared ? commentId : 0, true)
    return threads.map((thread, index) =>
        thread.shared?.includes(commentId) ? (
            <span key={thread.id} className="mr-3 text-xs text-muted">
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
    const { threads, change } = useSlackThreads(itemURL)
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
