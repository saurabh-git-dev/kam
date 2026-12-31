import type { ChannelDetails } from "@kam/api"
import {
    Button,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from "@kam/ui"
import { MoreHorizontal } from "@kam/ui/icons"
import { conversationService } from "../../../../providers/registry"
import {
    archiveDiscussionChannelOptions,
    discussionKeys,
} from "../../../../shared/api/hooks/discussions"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { confirm } from "../../../../shared/lib/confirm"
import { productName } from "../../../../shared/lib/product"
import { useComesBack } from "../../hooks/useDiscussions"

/** What someone who manages discussions does with a channel: its settings, and archiving it. */
export function ChannelMenu({
    channel,
    openSettings,
}: {
    channel: ChannelDetails
    openSettings: () => void
}) {
    const archive = useAction(archiveDiscussionChannelOptions(channel.id), [discussionKeys.all])
    const comesBack = useComesBack(channel, true)
    const service = conversationService(channel.source)?.name ?? "the chat service"
    const ask = () =>
        confirm(
            {
                title: `Archive ${channel.name}?`,
                about: `${productName} reads nothing more from this channel and posts nothing there. Nothing changes in ${service}.`,
                list: [
                    "Its messages stay readable for the same members",
                    ...(channel.subscribedItems
                        ? [
                              channel.subscribedItems === 1
                                  ? "1 work item no longer posts its changes there"
                                  : `${channel.subscribedItems} work items no longer post their changes there`,
                          ]
                        : []),
                    `It comes back with “Turn sync on” while ${service} is connected to the same workspace and the channel is still there`,
                ],
                action: "Archive",
                danger: true,
            },
            () => archive.mutate(),
        )
    // An archived channel that cannot come back has nothing to do here.
    if (channel.archived && !comesBack) return null
    return (
        <>
            <DropdownMenu>
                <DropdownMenuTrigger
                    render={
                        <Button
                            variant="ghost"
                            size="icon-sm"
                            aria-label={"More for " + channel.name}
                            disabled={archive.isPending}
                        />
                    }
                >
                    <MoreHorizontal />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" className="z-50 w-48">
                    <DropdownMenuItem onClick={openSettings}>
                        {channel.archived ? "Turn sync on…" : "Channel settings…"}
                    </DropdownMenuItem>
                    {!channel.archived && (
                        <DropdownMenuItem variant="destructive" onClick={ask}>
                            Archive…
                        </DropdownMenuItem>
                    )}
                </DropdownMenuContent>
            </DropdownMenu>
            <ErrorText error={archive.error} className="basis-full text-sm text-destructive" />
        </>
    )
}
