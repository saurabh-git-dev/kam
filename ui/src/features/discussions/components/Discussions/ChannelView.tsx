import type { ChannelDetails, Thread } from "@kam/api"
import { Button } from "@kam/ui"
import { ExternalLink, UserRound } from "@kam/ui/icons"
import { useEffect, useRef, useState } from "react"
import { conversationService } from "../../../../providers/registry"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { dayOnly } from "../../../../shared/lib/dates"
import { useChannelMessages } from "../../hooks/useChannelMessages"
import { keptText } from "../../hooks/useDiscussions"
import { ChannelMenu } from "./ChannelMenu"
import { ChannelNotes } from "./ChannelNotes"
import { ChannelSettings } from "./ChannelSettings"
import { Members } from "./Members"
import { ThreadMessages } from "./Thread"

const startedOn = (thread: Thread) => dayOnly(thread.messages[0]?.sentAt)

/** The messages kept of the channel by thread, oldest first, opened at the newest. */
function Messages({ channel }: { channel: ChannelDetails }) {
    const { pages, threads } = useChannelMessages(channel.id, true)
    const end = useRef<HTMLParagraphElement>(null)
    const loaded = !!pages.data
    useEffect(() => {
        if (loaded) end.current?.scrollIntoView?.({ block: "end" })
    }, [loaded])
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
        <>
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
                <p className="text-sm text-muted">No messages are kept from this channel yet.</p>
            )}
            {threads.map((thread, i) => (
                <div key={thread.key} className="grid gap-4">
                    {startedOn(thread) !== (i ? startedOn(threads[i - 1]) : "") && (
                        <p className="flex items-center gap-3 text-xs font-medium text-muted before:h-px before:flex-1 before:bg-line after:h-px after:flex-1 after:bg-line">
                            {startedOn(thread)}
                        </p>
                    )}
                    <ThreadMessages channel={channel.id} thread={thread} source={channel.source} />
                </div>
            ))}
            <ErrorText
                error={pages.data ? pages.error : null}
                className="text-sm text-destructive"
            />
            <p ref={end} className="border-t pt-3 text-xs text-muted">
                You can only read here. To answer, open the channel in {service}.
            </p>
        </>
    )
}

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
        <article className="mx-auto grid max-w-3xl content-start gap-4 p-6 sm:p-8">
            <header className="flex flex-wrap items-center gap-x-2 gap-y-1">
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
            {channel.member && <Messages key={channel.id} channel={channel} />}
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
