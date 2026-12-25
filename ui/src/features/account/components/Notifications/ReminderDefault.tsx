import type { ChannelInfo, PlaceSettings } from "@kam/api"
import { inboxKeys, setPlaceRemindersOptions } from "../../../../shared/api/hooks/inbox"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { SwitchRow } from "../../../settings/components/Kit/Inputs"

// ReminderDefault chooses whether reminders that name no channels come here. The inbox always gets them.
export function ReminderDefault({
    place,
    channel,
    workspace,
}: {
    place: PlaceSettings
    channel: ChannelInfo
    workspace: string
}) {
    const save = useAction(setPlaceRemindersOptions(), [
        inboxKeys.notificationPreferences(workspace),
    ])
    const locked = channel.alwaysOn
    if (!locked && (!channel.notes || !place.reachable)) return null
    const on = locked || (save.isPending ? save.variables.reminders : place.reminders)
    return (
        <div className="rounded-xl border">
            <SwitchRow
                name="Default reminder channel"
                about={
                    locked
                        ? "Every reminder shows in your inbox."
                        : "Your reminders come here too, unless a reminder names its own channels."
                }
                checked={on}
                disabled={locked || save.isPending}
                onChange={(reminders) => save.mutate({ provider: place.provider, reminders })}
            />
            {save.error && <ErrorText error={save.error} className="px-4 pb-3" />}
        </div>
    )
}
