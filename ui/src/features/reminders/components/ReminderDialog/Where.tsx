import type { Channel } from "@kam/api"
import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Lock } from "@kam/ui/icons"
import { useQuery } from "@tanstack/react-query"
import { reminderChannelsOptions } from "../../../../shared/api/hooks/reminders"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { Pill } from "../../../account/components/Notifications/Choices"
import type { Draft, ReminderForm } from "../../hooks/useReminderForm"
import { placeNames } from "../../hooks/useReminders"

/**
 * Step 3: the inbox always; then the place it was asked to be posted in, if any, or else the person's default
 * channels; and any channels chosen here.
 */
export function Where({ form, workspace }: { form: ReminderForm; workspace: string }) {
    const { draft, change } = form
    const channels = useQuery(reminderChannelsOptions(workspace))
    if (channels.isPending) return <LoadingRows label="Loading channels" />
    if (channels.error) return <ErrorText error={channels.error} />
    const list = channels.data.items
    const chosen = draft.channels
    const places = Object.entries(draft.places)
    const posted = places.length > 0 && !draft.dropPlace
    return (
        <div className="grid gap-3">
            <div role="group" aria-label="Channels" className="flex flex-wrap items-center gap-1.5">
                <Tooltip>
                    <TooltipTrigger render={<span className="inline-flex" />}>
                        {/* Pressing it does nothing: the inbox is always on, so it reads as chosen and locked. */}
                        <Pill on disabled={false} onClick={() => {}}>
                            <Lock size={13} className="mr-1 inline" aria-label="Always on" />
                            Inbox
                        </Pill>
                    </TooltipTrigger>
                    <TooltipContent>Always: every reminder reaches your inbox</TooltipContent>
                </Tooltip>
                {places.map(([kind, place]) => (
                    <Pill
                        key={kind}
                        on={!draft.dropPlace}
                        disabled={false}
                        onClick={() => change({ dropPlace: !draft.dropPlace })}
                    >
                        {placeLabel(kind, place, list)}
                    </Pill>
                ))}
                {!posted && (
                    <Pill on={!chosen} disabled={false} onClick={() => change({ channels: null })}>
                        My defaults
                    </Pill>
                )}
                {list.map((one) => {
                    const on = !!chosen?.includes(one.key)
                    return (
                        <Pill
                            key={one.key}
                            on={on}
                            // One that can't reach you can only be taken off.
                            disabled={!!one.why && !on}
                            onClick={() =>
                                change({
                                    channels: on
                                        ? (chosen ?? []).filter((key) => key !== one.key)
                                        : [...(chosen ?? []), one.key],
                                })
                            }
                        >
                            {one.name}
                        </Pill>
                    )
                })}
            </div>
            {list
                .filter((one) => one.why)
                .map((one) => (
                    <p key={one.key} className="text-xs text-ink-faint">
                        <span className="font-medium text-ink">{one.name}:</span> {one.why}
                    </p>
                ))}
            <p className="text-xs text-ink-faint">
                {whereText(draft, list)}{" "}
                <AppLink className="text-primary-text" href="/settings/notifications">
                    Change your defaults
                </AppLink>
            </p>
        </div>
    )
}

function placeLabel(kind: string, place: Draft["places"][string], list: Channel[]) {
    const channel = list.find((one) => one.key === kind)?.name ?? kind
    return [channel, place.name, place.onlyMe && "only you"].filter(Boolean).join(" · ")
}

/** Where it goes, in words. */
function whereText(draft: Draft, list: Channel[]) {
    const chosen = draft.channels
    const places = Object.values(draft.places)
    const names = placeNames(draft)
    if (places.length && !draft.dropPlace) {
        const there = places.every((one) => one.onlyMe)
            ? `shows in ${names}, visible only to you`
            : `is posted in ${names}`
        return chosen?.length
            ? `It goes to the inbox, ${there}, and goes to the channels chosen here.`
            : `It goes to the inbox and ${there}. Choose channels to send it there too.`
    }
    const stops = places.length ? ` It stops posting in ${names} when you save.` : ""
    if (chosen) return "It goes to the inbox and the channels chosen here." + stops
    const defaults = list.filter((one) => one.byDefault).map((one) => one.name)
    return (
        "It goes to the inbox" +
        (defaults.length ? " and " + defaults.join(", ") : "") +
        ", your default reminder channels." +
        stops
    )
}
