import type { ChannelDetails, Thread } from "@kam/api"
import { Button } from "@kam/ui"
import { conversationService } from "../../../../providers/registry"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { dayOnly } from "../../../../shared/lib/dates"
import { useChannelMessages } from "../../hooks/useChannelMessages"
import { useMessageScroll } from "../../hooks/useMessageScroll"
import { ThreadMessages } from "./Thread"

const startedOn = (thread: Thread) => dayOnly(thread.messages[0]?.sentAt)

/**
 * The messages kept of the channel by thread, oldest first, opened at the newest. Earlier ones are read when the
 * reader scrolls up to them, or asks for them.
 */
export function ChannelMessages({ channel }: { channel: ChannelDetails }) {
    const { pages, threads } = useChannelMessages(channel.id, true)
    const { top, end } = useMessageScroll(pages, !!pages.data, pages.data?.pages.length ?? 0)
    if (pages.isPending) return <LoadingRows label="Loading messages" />
    if (!pages.data)
        return (
            <div className="flex flex-wrap items-center gap-2 text-sm">
                <ErrorText error={pages.error} />
                <Button variant="link" className="h-auto p-0" onClick={() => pages.refetch()}>
                    Try again
                </Button>
            </div>
        )
    const service = conversationService(channel.source)?.name ?? "the chat service"
    return (
        // The view is kept in place by hand when an earlier page comes in, so the browser must not move it too.
        <div className="grid gap-4 [overflow-anchor:none]">
            <div ref={top} aria-hidden />
            {pages.hasNextPage && (
                <Button
                    variant="outline"
                    size="sm"
                    className="justify-self-center"
                    disabled={pages.isFetchingNextPage}
                    onClick={() => pages.fetchNextPage()}
                >
                    Show earlier messages
                </Button>
            )}
            {threads.length === 0 && channel.sync !== "off" && (
                <p className="text-sm text-ink-faint">
                    No messages are kept from this channel yet.
                </p>
            )}
            {threads.map((thread, i) => {
                const before = threads[i - 1]
                const sameDay = !!before && startedOn(thread) === startedOn(before)
                return (
                    <div key={thread.key} className="grid gap-4">
                        {!sameDay && (
                            <p className="flex items-center gap-3 text-xs font-medium text-ink-faint before:h-px before:flex-1 before:bg-line after:h-px after:flex-1 after:bg-line">
                                {startedOn(thread)}
                            </p>
                        )}
                        <ThreadMessages
                            channel={channel.id}
                            thread={thread}
                            source={channel.source}
                            above={
                                sameDay && before.messages.length === 1
                                    ? before.messages[0]
                                    : undefined
                            }
                        />
                    </div>
                )
            })}
            <ErrorText error={pages.data ? pages.error : null} className="text-sm text-bad" />
            <p ref={end} className="border-t pt-3 pb-4 text-xs text-ink-faint">
                You can only read here. To answer, open the channel in {service}.
            </p>
        </div>
    )
}
