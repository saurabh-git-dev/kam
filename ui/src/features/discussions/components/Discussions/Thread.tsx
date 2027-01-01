import type { Message, Thread } from "@kam/api"
import { Button } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { showDiscussionThreadOptions } from "../../../../shared/api/hooks/discussions"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { ItemCard } from "./ItemCard"
import { MessageRow } from "./MessageRow"
import { continues, runsOf } from "./messageRuns"

function Runs({ messages, source }: { messages: Message[]; source: string }) {
    return runsOf(messages).map((run) =>
        run.kind === "item" ? (
            <ItemCard key={run.entries[0].key} entries={run.entries} card={false} />
        ) : (
            <MessageRow
                key={run.message.key}
                message={run.message}
                source={source}
                continued={run.continued}
            />
        ),
    )
}

/**
 * One thread: its first message with the replies under it. Replies left out are read when asked for. A thread that
 * starts with kam's card of a work item is that card with the item's changes in it, and what people answered under
 * it. above: the message right over the thread, which its first message may go on from. Nothing can be written here.
 */
export function ThreadMessages({
    channel,
    thread,
    source,
    above,
}: {
    channel: string
    thread: Thread
    source: string
    above?: Message
}) {
    const [unfolded, setUnfolded] = useState(false)
    const whole = useQuery({
        ...showDiscussionThreadOptions(channel, thread.key),
        enabled: unfolded,
    })
    const shown = whole.data ?? thread
    const [first, ...replies] = shown.messages
    if (!first) return null
    const more = shown.folded > 0 && (
        <Button
            variant="link"
            className="h-auto justify-self-start p-0 text-xs"
            disabled={whole.isFetching}
            onClick={() => setUnfolded(true)}
        >
            Show {shown.folded} more {shown.folded === 1 ? "reply" : "replies"}
        </Button>
    )
    const card = first.aboutItem
    const answers = card ? replies.filter((reply) => !reply.aboutItem) : replies
    // The replies left out are between the first and the last two.
    const fold = card ? 0 : 1
    return (
        <div className="grid gap-2.5">
            {card ? (
                <ItemCard entries={shown.messages.filter((one) => one.aboutItem)} card />
            ) : (
                <MessageRow
                    message={first}
                    source={source}
                    continued={!replies.length && continues(above, first)}
                />
            )}
            {(answers.length > 0 || more) && (
                <div className="ml-3 grid gap-2.5 border-l border-line pl-5.5">
                    <Runs messages={answers.slice(0, fold)} source={source} />
                    {more}
                    <Runs messages={answers.slice(fold)} source={source} />
                </div>
            )}
            <ErrorText error={whole.error} className="text-sm text-destructive" />
        </div>
    )
}
