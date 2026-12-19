import { ArrowUpRight } from "@kam/ui/icons"
import { SlackMark } from "../../shared/components/PlatformMarks"
import { useSlackMessages } from "./SlackThreads"

export function SlackSource({ itemURL, commentId }: { itemURL: string; commentId: number }) {
    const message = useSlackMessages(itemURL, commentId)[0]
    return (
        <span title={message ? undefined : "via Slack"} className="whitespace-nowrap">
            {" "}
            ·{" "}
            {message ? (
                <a
                    className="text-xs text-(--link) [&_svg]:inline"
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
