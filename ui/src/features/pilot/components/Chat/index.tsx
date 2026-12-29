import type { Advice } from "@kam/api"
import { useState } from "react"
import { useRouter } from "@tanstack/react-router"
import { pilotHere, placeOf, usePilotChat, type Place } from "../../hooks/usePilotChat"
import { SubsContext } from "../Subs/context"
import { AdvicePanel, SubPanel } from "../Subs/SubPanel"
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
    const router = useRouter()
    const [advice, setAdvice] = useState<Advice>()
    // The address carries the open sub session, so Back closes it and a link opens it again.
    const openSub = (sub?: string) =>
        router.history.push(pilotHere + "?chat=" + place.id + (sub ? "&sub=" + sub : ""))
    return (
        <section className="flex min-w-0 flex-1 flex-col" aria-label="Chat">
            <SubsContext value={{ subs: chat.subs.data, open: openSub, advise: setAdvice }}>
                <ChatHeader chat={chat} showList={showList} />
                <Thread chat={chat} ask={(idea) => chat.submit(idea, composer.pointing.sources)} />
            </SubsContext>
            {writable && !(!place.id && place.start) && (
                <Composer chat={chat} composer={composer} />
            )}
            {place.sub && (
                <SubPanel workspace={workspace} sub={place.sub} close={() => openSub()} />
            )}
            {advice && <AdvicePanel advice={advice} close={() => setAdvice(undefined)} />}
        </section>
    )
}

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
