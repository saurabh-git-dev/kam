import { useState } from "react"
import { placeOf, usePilotChat, type Place } from "../../hooks/usePilotChat"
import { usePilotComposer } from "../../hooks/usePilotComposer"
import { ChatHeader } from "./ChatHeader"
import { ChatList } from "./ChatList"
import { Composer } from "./Composer"
import { Thread } from "./Thread"

/** One chat. It starts again for each chat opened, so nothing of the last one carries over. */
function Chat({
    workspace,
    place,
    showList,
}: {
    workspace: string
    place: Place
    showList: () => void
}) {
    const composer = usePilotComposer(place.opened)
    const chat = usePilotChat(workspace, place, composer.clear)
    const writable = !chat.chat.data?.locked && !(place.id && chat.chat.error)
    return (
        <section className="flex min-w-0 flex-1 flex-col" aria-label="Chat">
            <ChatHeader chat={chat} showList={showList} />
            <Thread chat={chat} ask={(idea) => chat.submit(idea, composer.pointing.sources)} />
            {writable && !(!place.id && place.research) && (
                <Composer chat={chat} composer={composer} />
            )}
        </section>
    )
}

/** Pilot's own page: the person's chats beside the open one. */
export function Pilot({ workspace }: { workspace: string }) {
    const place = placeOf(location.search)
    const [listed, setListed] = useState(false)
    // Opening another chat closes the list on a phone.
    const [shown, setShown] = useState(place.opened)
    if (shown !== place.opened) {
        setShown(place.opened)
        setListed(false)
    }
    return (
        <div className="relative flex min-h-0 flex-1">
            {listed && (
                <button
                    type="button"
                    className="absolute inset-0 z-10 bg-[#070b1366] md:hidden"
                    aria-label="Close chats"
                    onClick={() => setListed(false)}
                />
            )}
            <ChatList
                workspace={workspace}
                id={place.id}
                open={listed}
                close={() => setListed(false)}
            />
            <Chat
                key={place.opened}
                workspace={workspace}
                place={place}
                showList={() => setListed(true)}
            />
        </div>
    )
}
