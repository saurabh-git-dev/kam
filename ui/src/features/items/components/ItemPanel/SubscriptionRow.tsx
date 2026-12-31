import type { ItemSubscription } from "@kam/api"
import { Badge, Button, Switch } from "@kam/ui"
import { ExternalLink, Lock, X } from "@kam/ui/icons"
import { conversationService } from "../../../../providers/registry"
import { AppLink } from "../../../../shared/components/AppLink"
import { ConversationMark } from "../../../../shared/components/ConversationMark"
import { confirm } from "../../../../shared/lib/confirm"
import { dayOnly } from "../../../../shared/lib/dates"
import { channelPath } from "../../../discussions/hooks/useDiscussions"
import { IconAction, Row } from "../../../settings/SettingsParts"
import type { ItemSubscriptionActions } from "../../hooks/useItemSubscriptions"
import { placeInText, placeName } from "./subscriptionPlace"

/** Why nothing is posted in a place now, or nothing when its changes are posted. */
function Halt({
    place,
    service,
    canEdit,
    actions,
}: {
    place: ItemSubscription
    service: string
    canEdit: boolean
    actions: ItemSubscriptionActions
}) {
    if (place.stoppedAt)
        return (
            <p className="text-xs text-destructive">
                Stopped on <time dateTime={place.stoppedAt}>{dayOnly(place.stoppedAt)}</time>:{" "}
                {service} can no longer post there.
            </p>
        )
    if (!place.connected)
        return <p className="text-xs text-muted">{service} is disconnected. Nothing is posted.</p>
    if (!place.paused) return null
    return (
        <p className="text-xs text-amber-700 dark:text-amber-400">
            {place.subscribedBy} turned it on and may no longer edit this item, so nothing is
            posted.{" "}
            {canEdit && (
                <Button
                    variant="link"
                    className="h-auto p-0 text-xs"
                    disabled={actions.isPending}
                    onClick={() => actions.takeOver.mutate(place.id)}
                >
                    Post as me instead
                </Button>
            )}
        </p>
    )
}

/** One place where the item's changes are posted. Someone who may not edit the item only reads it. */
export function SubscriptionRow({
    place,
    itemKey,
    canEdit,
    actions,
}: {
    place: ItemSubscription
    itemKey: string
    canEdit: boolean
    actions: ItemSubscriptionActions
}) {
    const service = conversationService(place.source)
    const serviceName = service?.name ?? "The chat service"
    const name = placeName(place)
    const posting = !place.stoppedAt && !place.paused
    const remove = () =>
        confirm(
            {
                title: "Stop posting " + itemKey + " in " + placeInText(place) + "?",
                about: place.thread
                    ? "Nothing more is posted in the thread. " +
                      serviceName +
                      " posts a notice there that it stopped."
                    : "The item's card stays in the channel as it is now. It no longer changes, and no reply is added. " +
                      serviceName +
                      " posts a notice that it stopped.",
                action: "Stop posting",
                danger: true,
            },
            () => actions.remove.mutate(place.id),
        )
    return (
        <Row className="flex-wrap">
            <ConversationMark source={place.source} size={17} />
            <span className="min-w-0 flex-1">
                <strong className="flex items-center gap-1.5 font-medium">
                    {!place.member && <Lock size={13} className="text-muted" aria-hidden />}
                    {place.channelId ? (
                        <AppLink
                            href={channelPath(place.channelId)}
                            className="truncate hover:underline"
                        >
                            {name}
                        </AppLink>
                    ) : (
                        <span className="truncate">{name}</span>
                    )}
                    {place.url && (
                        <a
                            href={place.url}
                            target="_blank"
                            rel="noreferrer"
                            aria-label={
                                (place.thread
                                    ? "Open the thread in "
                                    : "Open the item's card in ") + serviceName
                            }
                            className="text-muted hover:text-foreground"
                        >
                            <ExternalLink size={13} />
                        </a>
                    )}
                    {place.stoppedAt && <Badge variant="destructive">Stopped</Badge>}
                    {!place.stoppedAt && place.paused && (
                        <Badge className="bg-amber-500/15 text-amber-700 dark:text-amber-400">
                            Paused
                        </Badge>
                    )}
                </strong>
                <small className="block text-xs text-muted">
                    Turned on by {place.subscribedBy},{" "}
                    <time dateTime={place.subscribedAt}>{dayOnly(place.subscribedAt)}</time>
                    {!canEdit && (place.comments ? " · comments too" : " · no comments")}
                </small>
                <Halt place={place} service={serviceName} canEdit={canEdit} actions={actions} />
            </span>
            {canEdit && posting && (
                <label className="flex flex-none items-center gap-2 text-xs text-muted">
                    Comments
                    <Switch
                        size="sm"
                        aria-label={"Post comments in " + name}
                        checked={place.comments}
                        disabled={actions.isPending}
                        onCheckedChange={(comments) =>
                            actions.setComments.mutate({ subscription: place.id, comments })
                        }
                    />
                </label>
            )}
            {canEdit && (
                <IconAction
                    label={"Stop posting in " + name}
                    disabled={actions.isPending}
                    onClick={remove}
                >
                    <X />
                </IconAction>
            )}
        </Row>
    )
}
