import { Button } from "@kam/ui"
import { MessageSquare } from "@kam/ui/icons"
import { useState } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingText, LoadingWiki } from "../../../../shared/components/LoadingPages"
import { NarrowMenuButton } from "../../../../shared/components/NarrowMenuButton"
import { useDiscussions, type DiscussionsPage } from "../../hooks/useDiscussions"
import { AddChannel } from "./AddChannel"
import { ChannelList } from "./ChannelList"
import { ChannelView } from "./ChannelView"
import { NoChannels } from "./NoChannels"

function Shown({ page, add }: { page: DiscussionsPage; add: () => void }) {
    const { id, channel } = page
    if (!id) return <NoChannels page={page} add={add} />
    if (channel.isPending) return <LoadingText label="Loading channel" />
    // A channel the person may not read answers as one that is not there.
    if (!channel.data)
        return (
            <div className="flex flex-wrap items-center gap-2 p-6 text-sm sm:p-10">
                <ErrorText error={channel.error} />
                <Button variant="link" className="h-auto p-0" onClick={() => channel.refetch()}>
                    Try again
                </Button>
            </div>
        )
    return <ChannelView channel={channel.data} me={page.me?.id ?? ""} manages={page.manages} />
}

/** The channels of the chat services that kam keeps messages of, each for its members to read. Nothing is written here. */
export function Discussions() {
    const page = useDiscussions()
    const [listed, setListed] = useState(false)
    const [adding, setAdding] = useState(false)
    if (page.list.isPending) return <LoadingWiki />
    if (!page.list.data)
        return (
            <div className="flex flex-wrap items-center gap-2 p-6 text-sm">
                <ErrorText error={page.list.error} />
                <Button variant="link" className="h-auto p-0" onClick={() => page.list.refetch()}>
                    Try again
                </Button>
            </div>
        )
    const add = () => setAdding(true)
    return (
        <div className="flex min-h-0 flex-1 flex-col overflow-auto md:flex-row">
            {page.channels.length > 0 && (
                <>
                    <div className="px-4 pt-4 md:hidden">
                        <NarrowMenuButton
                            label="Channels"
                            open={listed}
                            controls="discussion-channels"
                            toggle={() => setListed(!listed)}
                        >
                            <MessageSquare size={16} />
                            Channels
                        </NarrowMenuButton>
                    </div>
                    {/* oxlint-disable-next-line jsx-a11y/click-events-have-key-events, jsx-a11y/no-noninteractive-element-interactions -- a link chosen inside closes the list; Enter on a link clicks it too */}
                    <aside
                        id="discussion-channels"
                        onClick={(event) =>
                            (event.target as HTMLElement).closest("a") && setListed(false)
                        }
                        className={
                            (listed ? "" : "max-md:hidden ") +
                            "shrink-0 overflow-auto border-r bg-sidebar p-3 max-md:mx-4 max-md:mt-2 max-md:max-h-[60dvh] max-md:rounded-md max-md:border md:w-64"
                        }
                    >
                        <ChannelList page={page} add={add} />
                    </aside>
                </>
            )}
            <div className="min-w-0 flex-1 md:overflow-auto" key={page.id}>
                <Shown page={page} add={add} />
            </div>
            <AddChannel open={adding} close={() => setAdding(false)} />
        </div>
    )
}
