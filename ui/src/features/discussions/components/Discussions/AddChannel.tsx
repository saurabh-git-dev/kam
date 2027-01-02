import type { DiscussionsPlace as Place } from "@kam/api"
import { Button, DialogBody, DialogFooter, DialogHeader, DialogTitle } from "@kam/ui"
import { Lock } from "@kam/ui/icons"
import { conversationServices } from "../../../../providers/registry"
import { useQuery } from "@tanstack/react-query"
import { useRouter } from "@tanstack/react-router"
import { useState, type FormEvent } from "react"
import {
    addDiscussionChannelOptions,
    discussionKeys,
    listDiscussionPlacesOptions,
} from "../../../../shared/api/hooks/discussions"
import { useAction } from "../../../../shared/api/useAction"
import { ConversationMark } from "../../../../shared/components/ConversationMark"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { productName } from "../../../../shared/lib/product"
import { ItemPicker } from "../../../items/components/Pickers/ItemPicker"
import { Listed, Popup } from "../../../settings/SettingsParts"
import { channelPath } from "../../hooks/useDiscussions"
import { SyncFields, syncInput, type SyncChoice } from "./SyncFields"

/** A channel to add, as the picker shows it: its chat service, its name, and a lock when it is private. */
function PlaceName({ place }: { place: Place }) {
    return (
        <>
            <ConversationMark source={place.source} size={14} />
            <span className="truncate"># {place.name}</span>
            {place.private && <Lock size={12} className="text-ink-faint" aria-label="Private" />}
        </>
    )
}

/** The channels to add, then those archived here that would come back, each under its heading when there are both. */
function options(places: Place[], chosen?: Place) {
    const both = places.some((one) => one.archivedId) && places.some((one) => !one.archivedId)
    return places
        .toSorted((a, b) => Number(!!a.archivedId) - Number(!!b.archivedId))
        .map((one) => ({
            id: one.source + " " + one.key,
            text: one.name,
            selected: one === chosen,
            group: both
                ? one.archivedId
                    ? "Archived here: comes back with its messages"
                    : "Channels"
                : undefined,
            icon: <ConversationMark source={one.source} size={14} />,
            hint: one.private && <Lock size={12} className="text-ink-faint" aria-label="Private" />,
        }))
}

function Form({ close }: { close: () => void }) {
    const router = useRouter()
    // Asked of the chat service each time the dialog opens: a channel the app was just invited to is there.
    const places = useQuery({ ...listDiscussionPlacesOptions(), staleTime: 0, gcTime: 0 })
    const [place, setPlace] = useState("")
    const [choice, setChoice] = useState<SyncChoice>({
        sync: "channel",
        keepDays: "",
        keepFiles: true,
        importDays: "",
    })
    const add = useAction(addDiscussionChannelOptions(), [discussionKeys.all], (added) => {
        close()
        router.history.push(channelPath(added.id))
    })
    const services = conversationServices.map((one) => one.name).join(" or ")
    const none = places.data?.length === 0
    const chosen = places.data?.find((one) => one.source + " " + one.key === place)
    const submit = (event: FormEvent) => {
        event.preventDefault()
        if (chosen) add.mutate({ source: chosen.source, key: chosen.key, ...syncInput(choice) })
    }
    return (
        <form aria-label="Add a channel" onSubmit={submit} className="contents">
            <DialogHeader>
                <DialogTitle>Add a channel</DialogTitle>
            </DialogHeader>
            <DialogBody className="gap-3">
                <Listed
                    list={places}
                    empty={
                        none &&
                        `There is no channel to add. Invite ${productName}'s app to a channel in ${services} first.`
                    }
                >
                    {(found) => (
                        <>
                            <div className="grid gap-1.5 text-sm">
                                <ItemPicker
                                    title="Channel"
                                    name="channel"
                                    fieldId="discussion-channel"
                                    search
                                    options={options(found, chosen)}
                                    onChoose={setPlace}
                                    busy={add.isPending}
                                    disabled={add.isPending}
                                >
                                    {chosen ? (
                                        <PlaceName place={chosen} />
                                    ) : (
                                        <span className="text-ink-faint">Choose a channel</span>
                                    )}
                                </ItemPicker>
                                <small className="text-xs text-ink-faint">
                                    A channel is listed once {productName}'s app is invited to it. A
                                    private one also needs your own account linked and in it.
                                </small>
                            </div>
                            <SyncFields
                                choice={choice}
                                stored={false}
                                disabled={add.isPending}
                                onChange={setChoice}
                            />
                        </>
                    )}
                </Listed>
                <ErrorText error={add.error} className="text-sm text-bad" />
            </DialogBody>
            <DialogFooter>
                <Button variant="outline" type="button" onClick={close}>
                    {none ? "Close" : "Cancel"}
                </Button>
                {!none && (
                    <Button type="submit" disabled={!chosen || add.isPending}>
                        Add channel
                    </Button>
                )}
            </DialogFooter>
        </form>
    )
}

/** Adds a channel that a chat service reaches and kam does not have, with what to keep of it. */
export function AddChannel({ open, close }: { open: boolean; close: () => void }) {
    return (
        <Popup value={open || null} onClose={close}>
            {() => <Form close={close} />}
        </Popup>
    )
}
