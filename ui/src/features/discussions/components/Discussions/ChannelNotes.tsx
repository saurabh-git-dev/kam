import type { ChannelDetails } from "@kam/api"
import { Button } from "@kam/ui"
import { conversationService } from "../../../../providers/registry"
import {
    addDiscussionMemberOptions,
    discussionKeys,
} from "../../../../shared/api/hooks/discussions"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { dayOnly } from "../../../../shared/lib/dates"
import { productName } from "../../../../shared/lib/product"
import { Summary } from "../../../settings/SettingsParts"
import { useComesBack } from "../../hooks/useDiscussions"

/** For someone who manages discussions and is not in the channel: they see its settings and members only. */
function NotIn({ channel, me }: { channel: ChannelDetails; me: string }) {
    const join = useAction(addDiscussionMemberOptions(channel.id), [discussionKeys.all])
    return (
        <Summary tone="off" title="You are not in this channel">
            <p>
                You manage discussions, so you see its settings and members, but not its messages.
            </p>
            <Button
                variant="outline"
                size="sm"
                className="w-fit"
                disabled={join.isPending}
                onClick={() => join.mutate(me)}
            >
                Add myself
            </Button>
            <ErrorText error={join.error} />
        </Summary>
    )
}

/** The lines over a channel's messages that say why it is not simply up to date. */
export function ChannelNotes({
    channel,
    me,
    manages,
    openSettings,
}: {
    channel: ChannelDetails
    me: string
    manages: boolean
    openSettings: () => void
}) {
    const service = conversationService(channel.source)?.name ?? "The chat service"
    const comesBack = useComesBack(channel, manages)
    const settings = (text: string) =>
        manages && (
            <Button variant="outline" size="sm" className="w-fit" onClick={openSettings}>
                {text}
            </Button>
        )
    return (
        <>
            {!channel.member && <NotIn channel={channel} me={me} />}
            {!channel.connected && (
                <Summary tone="off" title={service + " is disconnected"}>
                    <p>Nothing new is read. The messages kept here stay readable.</p>
                </Summary>
            )}
            {channel.archivedAt ? (
                <Summary tone="off" title={"Archived on " + dayOnly(channel.archivedAt)}>
                    <p>Nothing more is read from this channel or posted there.</p>
                    {comesBack && settings("Turn sync on…")}
                    {manages && !comesBack && (
                        <p>
                            It can come back when {service} is connected to the workspace it was in
                            and {productName}'s app is in the channel there.
                        </p>
                    )}
                </Summary>
            ) : (
                <>
                    {channel.connected && channel.unreachableAt && (
                        <Summary tone="waiting" title={service + " no longer reaches this channel"}>
                            <p>
                                Since {dayOnly(channel.unreachableAt)} nothing new is read:{" "}
                                {productName}'s app was removed from the channel, or the channel is
                                gone. Invite the app to the channel in {service} to go on.
                            </p>
                        </Summary>
                    )}
                    {channel.importing && (
                        <Summary tone="waiting" title="Bringing in earlier messages">
                            <p>
                                {channel.oldestAt
                                    ? "Back to " + dayOnly(channel.oldestAt) + " so far."
                                    : "It starts in a moment."}
                            </p>
                            <div
                                role="progressbar"
                                aria-label="Bringing in earlier messages"
                                className="h-1 overflow-hidden rounded-full bg-soft"
                            >
                                <div className="h-full w-1/3 animate-pulse rounded-full bg-accent" />
                            </div>
                        </Summary>
                    )}
                    {channel.sync === "off" && channel.messages === 0 && (
                        <Summary tone="off" title="No messages are kept from this channel.">
                            {settings("Channel settings…")}
                        </Summary>
                    )}
                </>
            )}
        </>
    )
}
