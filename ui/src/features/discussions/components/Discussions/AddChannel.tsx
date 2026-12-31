import { Button, DialogTitle } from "@kam/ui"
import { Hash } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { useRouter } from "@tanstack/react-router"
import { useState, type FormEvent } from "react"
import { conversationService } from "../../../../providers/registry"
import {
    addDiscussionChannelOptions,
    discussionKeys,
    listDiscussionPlacesOptions,
} from "../../../../shared/api/hooks/discussions"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { productName } from "../../../../shared/lib/product"
import { ItemPicker } from "../../../items/components/Pickers/ItemPicker"
import { Listed, Popup } from "../../../settings/SettingsParts"
import { channelPath } from "../../hooks/useDiscussions"
import { SyncFields, syncInput, type SyncChoice } from "./SyncFields"

function Form({ close }: { close: () => void }) {
    const router = useRouter()
    // Asked of the chat service each time the dialog opens: a channel the app was just invited to is there.
    const places = useQuery({ ...listDiscussionPlacesOptions(), staleTime: 0, gcTime: 0 })
    const [place, setPlace] = useState("")
    const [choice, setChoice] = useState<SyncChoice>({
        sync: "channel",
        keepDays: "",
        importDays: "",
    })
    const add = useAction(addDiscussionChannelOptions(), [discussionKeys.all], (added) => {
        close()
        router.history.push(channelPath(added.id))
    })
    const chosen = places.data?.find((one) => one.source + " " + one.key === place)
    const submit = (event: FormEvent) => {
        event.preventDefault()
        if (chosen) add.mutate({ source: chosen.source, key: chosen.key, ...syncInput(choice) })
    }
    return (
        <form aria-label="Add a channel" onSubmit={submit}>
            <DialogTitle>Add a channel</DialogTitle>
            <Listed
                list={places}
                empty={
                    places.data?.length === 0 &&
                    `There is no channel to add. Invite ${productName}'s app to a channel in the chat service first.`
                }
            >
                {(found) => (
                    <>
                        <div className="grid gap-1.5 text-sm">
                            <ItemPicker
                                title="Channel"
                                name="channel"
                                fieldId="discussion-channel"
                                search="Find channels"
                                options={found.map((one) => ({
                                    id: one.source + " " + one.key,
                                    text: one.archivedId
                                        ? one.name + " (archived here, comes back)"
                                        : one.name,
                                    selected: one === chosen,
                                }))}
                                onChoose={setPlace}
                                busy={add.isPending}
                                disabled={add.isPending}
                            >
                                <Hash size={14} />
                                <span className={chosen ? "truncate" : "text-muted"}>
                                    {chosen?.name ?? "Choose a channel"}
                                </span>
                            </ItemPicker>
                        </div>
                        <SyncFields
                            choice={choice}
                            stored={false}
                            service={
                                conversationService(chosen?.source)?.name ?? "The chat service"
                            }
                            disabled={add.isPending}
                            onChange={setChoice}
                        />
                    </>
                )}
            </Listed>
            <ErrorText error={add.error} className="text-sm text-destructive" />
            <footer>
                <Button variant="outline" type="button" onClick={close}>
                    Cancel
                </Button>
                <Button type="submit" disabled={!chosen || add.isPending}>
                    Add channel
                </Button>
            </footer>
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
