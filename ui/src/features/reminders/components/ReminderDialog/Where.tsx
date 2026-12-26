import type { Channel } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { reminderChannelsOptions } from "../../../../shared/api/hooks/reminders"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { Pill } from "../../../account/components/Notifications/Choices"
import type { Draft, ReminderForm } from "../../hooks/useReminderForm"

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
    const posted = draft.place && !draft.dropPlace
    return (
        <div className="grid gap-3">
            <div role="group" aria-label="Channels" className="flex flex-wrap items-center gap-1.5">
                <Pill on disabled onClick={() => {}}>
                    Inbox
                </Pill>
                {draft.place && (
                    <Pill
                        on={!draft.dropPlace}
                        disabled={false}
                        onClick={() => change({ dropPlace: !draft.dropPlace })}
                    >
                        {placeLabel(draft.place, list)}
                    </Pill>
                )}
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
                            disabled={false}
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
            <p className="text-xs text-muted">
                {whereText(draft, list)}{" "}
                <AppLink className="text-accent" href="/settings/notifications">
                    Change your defaults
                </AppLink>
            </p>
        </div>
    )
}

function placeLabel(place: NonNullable<Draft["place"]>, list: Channel[]) {
    const channel = list.find((one) => one.key === place.kind)?.name ?? place.kind
    return [channel, place.name, place.onlyMe && "only you"].filter(Boolean).join(" · ")
}

/** Where it goes, in words. */
function whereText(draft: Draft, list: Channel[]) {
    const chosen = draft.channels
    const place = draft.place
    if (place && !draft.dropPlace) {
        const there = place.onlyMe
            ? `shows in ${place.name}, visible only to you`
            : `is posted in ${place.name} for everyone`
        return chosen?.length
            ? `It goes to the inbox, ${there}, and goes to the channels chosen here.`
            : `It goes to the inbox and ${there}. Choose channels to send it there too.`
    }
    const stops = place ? ` It stops posting in ${place.name} when you save.` : ""
    if (chosen) return "It goes to the inbox and the channels chosen here." + stops
    const defaults = list.filter((one) => one.byDefault).map((one) => one.name)
    return (
        "It goes to the inbox" +
        (defaults.length ? " and " + defaults.join(", ") : "") +
        ", your default reminder channels." +
        stops
    )
}
