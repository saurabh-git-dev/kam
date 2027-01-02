import type { ItemPlace } from "@kam/api"
import {
    Badge,
    Button,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
    Switch,
    Tooltip,
    TooltipContent,
    TooltipTrigger,
} from "@kam/ui"
import { Lock, MoreHorizontal } from "@kam/ui/icons"
import { conversationService } from "../../../../providers/registry"
import { AppLink } from "../../../../shared/components/AppLink"
import { ConversationMark } from "../../../../shared/components/ConversationMark"
import { DateText } from "../../../../shared/components/DateText"
import { confirm } from "../../../../shared/lib/confirm"
import { dayOnly } from "../../../../shared/lib/dates"
import { channelPath } from "../../../discussions/hooks/useDiscussions"
import { Row } from "../../../settings/SettingsParts"
import type { ItemDiscussionActions } from "../../hooks/useItemDiscussions"
import { placeTitle, placeWords } from "./discussionPlace"
import { KeptMessages } from "./KeptMessages"

type Shown = { place: ItemPlace; canEdit: boolean; actions: ItemDiscussionActions }

/** An archived channel is restored by the item's linked thread, or by a channel the reader still sees. */
const canRestore = (place: ItemPlace) =>
    place.connected && (place.kind === "thread" ? !!place.linkId : !!place.channelKey)

/** Why nothing is posted in a place now, or nothing when its changes are posted or were never asked for. */
function Halt({ place, canEdit, actions, service }: Shown & { service: string }) {
    if (place.archived)
        return (
            <p className="text-xs text-ink-faint">
                This channel is archived, so updates are not posted. Restore it to post updates
                again.{" "}
                {canEdit && canRestore(place) && (
                    <Button
                        variant="link"
                        className="h-auto p-0 text-xs"
                        disabled={actions.isPending}
                        onClick={() =>
                            actions.restore.mutate(
                                place.linkId
                                    ? { linkId: place.linkId }
                                    : { subscriptionId: place.subscriptionId! },
                            )
                        }
                    >
                        Restore
                    </Button>
                )}
            </p>
        )
    if (place.stoppedAt)
        return (
            <p className="text-xs text-bad">
                Stopped on <time dateTime={place.stoppedAt}>{dayOnly(place.stoppedAt)}</time>:{" "}
                {service} can no longer post there.
            </p>
        )
    if (!place.updates) return null
    if (!place.connected)
        return (
            <p className="text-xs text-ink-faint">{service} is disconnected. Nothing is posted.</p>
        )
    if (!place.paused) return null
    return (
        <p className="text-xs text-warn">
            {place.subscribedBy} turned the updates on and may no longer edit this item, so nothing
            is posted.{" "}
            {canEdit && place.subscriptionId && (
                <Button
                    variant="link"
                    className="h-auto p-0 text-xs"
                    disabled={actions.isPending}
                    onClick={() => actions.takeOver.mutate(place.subscriptionId!)}
                >
                    Post as me instead
                </Button>
            )}
        </p>
    )
}

/**
 * The place's name, and for a thread "· Thread" and its day. Who linked it is in the name's tooltip; the day keeps its
 * own exact tooltip, so the two never stack.
 */
function PlaceName({ place }: { place: ItemPlace }) {
    const name = placeTitle(place)
    const thread = place.kind === "thread"
    const title = (
        <>
            {place.channelId ? (
                <AppLink href={channelPath(place.channelId)} className="truncate hover:underline">
                    {name}
                </AppLink>
            ) : (
                <span className="truncate">{name}</span>
            )}
            {thread && (
                <span className="shrink-0 font-normal whitespace-nowrap text-ink-faint">
                    · Thread
                </span>
            )}
        </>
    )
    return (
        <>
            {place.linkedBy ? (
                <Tooltip delay={400}>
                    <TooltipTrigger render={<span className="flex min-w-0 items-center gap-1.5" />}>
                        {title}
                    </TooltipTrigger>
                    <TooltipContent>Linked by {place.linkedBy}</TooltipContent>
                </Tooltip>
            ) : (
                title
            )}
            {thread && place.startedAt && (
                <span className="shrink-0 font-normal whitespace-nowrap text-ink-faint">
                    · <DateText at={place.startedAt} form="day" />
                </span>
            )}
        </>
    )
}

const switchRow = "flex h-ctl-sm items-center gap-1.5 whitespace-nowrap"

/** The two switches of a place: the item's changes are posted there, and its comments with them. */
function Switches({ place, canEdit, actions, itemKey }: Shown & { itemKey: string }) {
    const name = placeTitle(place)
    const service = conversationService(place.source)?.name ?? "The chat service"
    const start = () =>
        place.kind === "thread" && place.linkId
            ? actions.add.mutate({ linkId: place.linkId, comments: false })
            : actions.add.mutate({
                  source: place.source,
                  channel: place.channelKey,
                  comments: place.comments,
              })
    const stop = () =>
        confirm(
            {
                title: "Stop posting " + itemKey + " in " + placeWords(place) + "?",
                about:
                    (place.kind === "thread"
                        ? "Nothing more is posted in the thread. "
                        : "The item's card stays in the channel as it is now. It no longer changes, and no reply is added. ") +
                    service +
                    " posts a notice that it stopped.",
                action: "Stop posting",
                danger: true,
            },
            () => actions.stop.mutate(place.subscriptionId!),
        )
    // Updates can start in a linked thread, or again in a channel the reader still sees.
    const canStart = place.kind === "thread" ? !!place.linkId : !!place.channelKey
    const fixed = !canEdit || actions.isPending || place.archived
    return (
        <span className="flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-ink-faint">
            <Tooltip delay={400}>
                <TooltipTrigger render={<span />}>
                    <label className={switchRow}>
                        Updates
                        <Switch
                            size="sm"
                            aria-label={"Post updates in " + name}
                            checked={place.updates}
                            disabled={fixed || (!place.updates && !canStart)}
                            onCheckedChange={(on) => (on ? start() : stop())}
                        />
                    </label>
                </TooltipTrigger>
                <TooltipContent className="max-w-64">
                    Everyone in the channel sees {itemKey}'s key, title, status and assignee, also
                    people who may not open this project.
                </TooltipContent>
            </Tooltip>
            <label className={switchRow}>
                Comments too
                <Switch
                    size="sm"
                    aria-label={"Post comments in " + name}
                    checked={place.updates && place.comments}
                    disabled={fixed || !place.updates}
                    onCheckedChange={(comments) =>
                        actions.setComments.mutate({
                            subscription: place.subscriptionId!,
                            comments,
                        })
                    }
                />
            </label>
        </span>
    )
}

/**
 * One channel or thread that the item is linked to or posts its changes in. Someone who may not edit the item only
 * reads it, and someone who is not in its channel sees that it is there and no more.
 */
export function DiscussionRow({ place, canEdit, actions, itemKey }: Shown & { itemKey: string }) {
    const service = conversationService(place.source)?.name ?? "the chat service"
    const name = placeTitle(place)
    const remove = () =>
        confirm(
            {
                title: "Remove " + placeWords(place) + " from " + itemKey + "?",
                about:
                    place.kind === "thread"
                        ? "The thread is no longer linked to this item and gets no more updates. Its messages that are kept stay."
                        : "The item's changes are no longer posted in the channel. Its card stays there as it is now.",
                action: "Remove",
                danger: true,
            },
            () =>
                place.linkId
                    ? actions.unlink.mutate(place.linkId)
                    : actions.stop.mutate(place.subscriptionId!),
        )
    return (
        <Row>
            <div className="grid min-w-0 flex-1 gap-2">
                <div className="flex min-w-0 items-center gap-2">
                    {place.member ? (
                        <ConversationMark source={place.source} size={17} />
                    ) : (
                        <Lock size={15} className="text-ink-faint" aria-hidden />
                    )}
                    <strong className="flex min-w-0 flex-1 items-center gap-1.5 font-medium">
                        <PlaceName place={place} />
                        {place.stoppedAt && !place.archived && (
                            <Badge variant="destructive">Stopped</Badge>
                        )}
                        {!place.archived && !place.stoppedAt && place.updates && place.paused && (
                            <Badge className="bg-warn/15 text-warn">Paused</Badge>
                        )}
                    </strong>
                    {(place.url || canEdit) && (
                        <DropdownMenu>
                            <DropdownMenuTrigger
                                render={
                                    <Button
                                        variant="ghost"
                                        size="icon-sm"
                                        aria-label={"More for " + name}
                                        disabled={actions.isPending}
                                    />
                                }
                            >
                                <MoreHorizontal />
                            </DropdownMenuTrigger>
                            <DropdownMenuContent align="end" className="z-50 w-44">
                                {place.url && (
                                    <DropdownMenuItem
                                        render={
                                            <a
                                                href={place.url}
                                                target="_blank"
                                                rel="noreferrer"
                                                aria-label={"Open in " + service}
                                            />
                                        }
                                    >
                                        Open in {service}
                                    </DropdownMenuItem>
                                )}
                                {canEdit && (
                                    <DropdownMenuItem variant="destructive" onClick={remove}>
                                        Remove…
                                    </DropdownMenuItem>
                                )}
                            </DropdownMenuContent>
                        </DropdownMenu>
                    )}
                </div>
                {/* The lines under the name start where the name does, past the mark. */}
                <div className="grid gap-2 pl-6.25">
                    <Halt place={place} canEdit={canEdit} actions={actions} service={service} />
                    <Switches place={place} canEdit={canEdit} actions={actions} itemKey={itemKey} />
                    {place.kind === "thread" && <KeptMessages place={place} />}
                </div>
            </div>
        </Row>
    )
}
