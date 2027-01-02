import { ArrowUpRight } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { listCommentMessagesOptions } from "../../../shared/api/hooks/slack"
import { itemAt } from "../../../shared/api/hooks/items"
import { SlackMark } from "../../../shared/components/PlatformMarks"

export function SlackSource({ itemURL, commentId }: { itemURL: string; commentId: number }) {
    const message = useSlackMessages(itemURL, commentId)[0]
    return (
        <span title={message ? undefined : "via Slack"} className="whitespace-nowrap">
            {" "}
            ·{" "}
            {message ? (
                <a
                    className="text-xs text-primary-text [&_svg]:inline"
                    href={message.url}
                    target="_blank"
                    rel="noreferrer"
                    title={
                        "Open the message in " + (message.channel ? "#" + message.channel : "Slack")
                    }
                >
                    <SlackMark size={14} /> Open in Slack <ArrowUpRight size={11} />
                </a>
            ) : (
                <SlackMark size={14} />
            )}
        </span>
    )
}

export function useSlackMessages(itemURL: string, commentId: number, expected = false) {
    const messages = useQuery({
        ...listCommentMessagesOptions(itemURL, itemAt(itemURL)),
        retry: false,
        staleTime: 60_000,
        enabled: commentId > 0,
        // A shared comment reaches Slack a few seconds later. Look for its link a few times, then stop.
        refetchInterval: (query) =>
            expected &&
            query.state.dataUpdateCount < 6 &&
            !query.state.data?.some((message) => message.commentId === commentId)
                ? 5_000
                : false,
    })
    return (messages.data ?? []).filter((message) => message.commentId === commentId)
}
