import type { ChannelDetails } from "@kam/api"
import { Button } from "@kam/ui"
import { ExternalLink, UserRound } from "@kam/ui/icons"
import { useState } from "react"
import { conversationService } from "../../../../providers/registry"
import { keptText } from "../../hooks/useDiscussions"
import { ChannelMenu } from "./ChannelMenu"
import { ChannelMessages } from "./ChannelMessages"
import { ChannelNotes } from "./ChannelNotes"
import { ChannelSettings } from "./ChannelSettings"
import { Members } from "./Members"

/** One channel: what it is, what keeps it from being up to date, and its messages for a member. */
export function ChannelView({
    channel,
    me,
    manages,
}: {
    channel: ChannelDetails
    me: string
    manages: boolean
}) {
    const [dialog, setDialog] = useState<"members" | "settings">()
    const service = conversationService(channel.source)
    return (
        <article className="mx-auto grid max-w-3xl content-start gap-4 px-6 pb-6 sm:px-8 sm:pb-8">
            {/* The header stays in place while the messages scroll under it. */}
            <header className="sticky top-0 z-10 -mx-6 flex flex-wrap items-center gap-x-2 gap-y-1 border-b border-line bg-background px-6 pt-4 pb-3 sm:-mx-8 sm:px-8">
                <h2 className="min-w-0 truncate text-lg font-semibold">{channel.name}</h2>
                <span className="flex items-center gap-1.5 text-xs text-muted">
                    {service && <service.Mark size={14} />}
                    {service?.name} · {keptText(channel)}
                </span>
                <span className="ml-auto flex items-center gap-1">
                    <Button variant="ghost" size="sm" onClick={() => setDialog("members")}>
                        <UserRound />
                        {channel.members} {channel.members === 1 ? "member" : "members"}
                    </Button>
                    {channel.url && (
                        <Button
                            variant="ghost"
                            size="sm"
                            render={
                                <a
                                    href={channel.url}
                                    target="_blank"
                                    rel="noreferrer"
                                    aria-label={"Open in " + (service?.name ?? "the chat service")}
                                />
                            }
                        >
                            <ExternalLink />
                            Open in {service?.name ?? "the chat service"}
                        </Button>
                    )}
                    {manages && (
                        <ChannelMenu channel={channel} openSettings={() => setDialog("settings")} />
                    )}
                </span>
            </header>
            <ChannelNotes
                channel={channel}
                me={me}
                manages={manages}
                openSettings={() => setDialog("settings")}
            />
            {channel.member && <ChannelMessages key={channel.id} channel={channel} />}
            <Members
                channel={dialog === "members" ? channel : undefined}
                manages={manages}
                close={() => setDialog(undefined)}
            />
            <ChannelSettings
                channel={dialog === "settings" ? channel : undefined}
                close={() => setDialog(undefined)}
            />
        </article>
    )
}
