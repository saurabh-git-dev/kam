import { useQuery } from "@tanstack/react-query"
import { reminderChannelsOptions } from "../../../../shared/api/hooks/reminders"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LoadingRows } from "../../../../shared/components/Loading"
import { Pill } from "../../../account/components/Notifications/Choices"
import type { ReminderForm } from "../../hooks/useReminderForm"

/** Step 3: the inbox always, and the person's default channels unless they choose others for this one. */
export function Where({ form, workspace }: { form: ReminderForm; workspace: string }) {
    const { draft, change } = form
    const channels = useQuery(reminderChannelsOptions(workspace))
    if (channels.isPending) return <LoadingRows label="Loading channels" rows={2} />
    if (channels.error) return <ErrorText error={channels.error} />
    const list = channels.data.items
    const chosen = draft.channels
    const defaults = list.filter((one) => one.byDefault).map((one) => one.name)
    return (
        <div className="grid gap-3">
            <div role="group" aria-label="Channels" className="flex flex-wrap items-center gap-1.5">
                <Pill on disabled onClick={() => {}}>
                    Inbox
                </Pill>
                <Pill on={!chosen} disabled={false} onClick={() => change({ channels: null })}>
                    My defaults
                </Pill>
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
                {chosen
                    ? "It goes to the inbox and the channels chosen here."
                    : "It goes to the inbox" +
                      (defaults.length ? " and " + defaults.join(", ") : "") +
                      ", your default reminder channels."}{" "}
                <AppLink className="text-accent" href="/settings/notifications">
                    Change your defaults
                </AppLink>
            </p>
        </div>
    )
}
