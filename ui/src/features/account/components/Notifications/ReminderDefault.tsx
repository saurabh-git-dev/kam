import type { ChannelInfo, PlaceSettings } from "@kam/api"
import { SwitchRow } from "../../../settings/components/Kit/Inputs"

// ReminderDefault chooses whether reminders that name no channels come here. The inbox always gets them.
export function ReminderDefault({
    place,
    channel,
    checked,
    disabled,
    onChange,
}: {
    place: PlaceSettings
    channel: ChannelInfo
    checked: boolean
    disabled: boolean
    onChange: (on: boolean) => void
}) {
    const locked = channel.alwaysOn
    if (!locked && (!channel.notes || !place.reachable)) return null
    return (
        <div className="rounded-xl border">
            <SwitchRow
                name="Default reminder channel"
                about={
                    locked
                        ? "Every reminder shows in your inbox."
                        : "Your reminders come here too, unless a reminder names its own channels."
                }
                checked={locked || checked}
                disabled={locked || disabled}
                onChange={onChange}
            />
        </div>
    )
}
