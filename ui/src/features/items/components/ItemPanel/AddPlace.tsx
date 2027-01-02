import type { SubscriptionPlaces } from "@kam/api"
import {
    Alert,
    AlertDescription,
    Button,
    DialogBody,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { Lock } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { useState, type FormEvent } from "react"
import { conversationServices } from "../../../../providers/registry"
import { listSubscriptionPlacesOptions } from "../../../../shared/api/hooks/subscriptions"
import { ConversationMark } from "../../../../shared/components/ConversationMark"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { productName } from "../../../../shared/lib/product"
import { Listed, Popup, SwitchRow } from "../../../settings/SettingsParts"
import type { ItemDiscussionActions } from "../../hooks/useItemDiscussions"
import { ItemPicker, type Option } from "../Pickers/ItemPicker"
import { usePanel } from "./context"
import { placeName } from "./subscriptionPlace"

type Choice = Option & {
    thread: boolean
    body: { source?: string; channel?: string; linkId?: number }
}

/**
 * The channels the chat service can post in and the person can see, then the item's linked threads without updates,
 * each under its heading when there are both. A private channel is marked.
 */
function choices(places: SubscriptionPlaces, chosen: string): Choice[] {
    const both = places.channels.length > 0 && places.threads.length > 0
    const channels = places.channels.map((one) => ({
        id: "channel:" + one.source + ":" + one.key,
        name: "# " + one.name,
        source: one.source,
        private: one.private,
        thread: false,
        group: both ? "Channels" : undefined,
        body: { source: one.source, channel: one.key },
    }))
    const threads = places.threads.map((one) => ({
        id: "thread:" + one.linkId,
        name: placeName({ ...one, thread: true }),
        source: one.source,
        private: false,
        thread: true,
        group: both ? "Linked threads of this item" : undefined,
        body: { linkId: one.linkId },
    }))
    return [...channels, ...threads].map(({ name, source, private: locked, ...one }) => ({
        ...one,
        text: name,
        selected: one.id === chosen,
        icon: <ConversationMark source={source} />,
        hint: locked && <Lock size={12} className="text-ink-faint" aria-label="Private" />,
    }))
}

/** Nothing to choose: the app must be in a channel, and the person must be able to see it. */
function NoPlace({ onClose }: { onClose: () => void }) {
    const names = conversationServices.map((one) => one.name).join(" or ")
    return (
        <>
            <p className="text-sm">
                There is no channel to choose. {productName}'s app must be in the channel, and you
                must be able to see it.
            </p>
            <p className="text-sm text-ink-faint">
                Invite {productName}'s app to a channel in {names}, then open this again. To see
                your private channels, link your {names} account in your account settings.
            </p>
            <DialogFooter>
                <Button variant="outline" onClick={onClose}>
                    Close
                </Button>
            </DialogFooter>
        </>
    )
}

function PlaceForm({
    places,
    linkId,
    itemKey,
    add,
    onClose,
}: {
    places: SubscriptionPlaces
    linkId?: number
    itemKey: string
    add: ItemDiscussionActions["add"]
    onClose: () => void
}) {
    const [chosen, setChosen] = useState(linkId ? "thread:" + linkId : "")
    const [comments, setComments] = useState(true)
    const options = choices(places, chosen)
    const place = options.find((one) => one.selected)
    if (!options.length) return <NoPlace onClose={onClose} />
    const submit = (event: FormEvent) => {
        event.preventDefault()
        if (place) add.mutate({ ...place.body, comments }, { onSuccess: onClose })
    }
    const where = place ? place.text : "the channel"
    return (
        <form aria-label="Add a place" onSubmit={submit} className="contents">
            <DialogBody className="gap-3">
                <div className="grid gap-1.5 text-sm">
                    <ItemPicker
                        title="Place"
                        name="place"
                        fieldId="subscription-place"
                        search
                        options={options}
                        onChoose={setChosen}
                        busy={add.isPending}
                        disabled={add.isPending}
                    >
                        <span className={place ? "truncate" : "text-ink-faint"}>
                            {place ? (
                                <>
                                    {place.icon}
                                    {place.text}
                                    {place.hint}
                                </>
                            ) : (
                                "Choose a channel"
                            )}
                        </span>
                    </ItemPicker>
                    <small className="text-xs text-ink-faint">
                        A channel is listed once {productName}'s app is invited to it. A private one
                        also needs your own account linked and in it.
                    </small>
                </div>
                <SwitchRow
                    name="Comments too"
                    about={
                        place?.thread
                            ? "New comments are posted as replies in the thread."
                            : "New comments are posted as replies under the item's card."
                    }
                    checked={comments}
                    disabled={add.isPending}
                    onChange={setComments}
                />
                <Alert>
                    <AlertDescription>
                        Everyone in {where} will see {itemKey}'s key, title, status and assignee,
                        also people who may not open this project. Its comments too, while that is
                        on.
                    </AlertDescription>
                </Alert>
                <small>Updates are posted for as long as you may edit this item.</small>
                <ErrorText error={add.error} />
            </DialogBody>
            <DialogFooter>
                <Button variant="outline" type="button" onClick={onClose}>
                    Cancel
                </Button>
                <Button type="submit" disabled={!place || add.isPending}>
                    {place ? "Post updates in " + place.text : "Post updates"}
                </Button>
            </DialogFooter>
        </form>
    )
}

/**
 * The dialog that adds a place. What there is to choose is asked of the chat service when it opens. linkId: the
 * linked thread that is chosen at first.
 */
export function AddPlace({
    open,
    linkId,
    itemKey,
    add,
    onClose,
}: {
    open: boolean
    linkId?: number
    itemKey: string
    add: ItemDiscussionActions["add"]
    onClose: () => void
}) {
    const { url } = usePanel()
    const places = useQuery({ ...listSubscriptionPlacesOptions(url), enabled: open })
    return (
        <Popup value={open || null} onClose={onClose}>
            {() => (
                <>
                    <DialogHeader>
                        <DialogTitle>Add a place for {itemKey}</DialogTitle>
                    </DialogHeader>
                    <Listed list={places}>
                        {(found) => (
                            <PlaceForm
                                places={found}
                                linkId={linkId}
                                itemKey={itemKey}
                                add={add}
                                onClose={onClose}
                            />
                        )}
                    </Listed>
                </>
            )}
        </Popup>
    )
}
