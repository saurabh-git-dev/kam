import { Button } from "@kam/ui"
import { inboxKeys, snoozeNotificationsOptions } from "../../shared/api/hooks/inbox"
import { useAction } from "../../shared/api/useAction"
import { ErrorText } from "../../shared/components/ErrorText"
import { dayName, timeText } from "../../shared/lib/dates"
import type { QuietDraft } from "./hooks/useNotificationDrafts"
import { weekDays, type Quiet } from "./notificationRules"

const until = (at: string) => dayName(at) + ", " + timeText(at)

const snoozes = [
    ["hour", "1 hour"],
    ["tomorrow", "Until tomorrow"],
    ["monday", "Until Monday"],
] as const

/**
 * Quiet hours and one-off snoozes: Slack, email and Web Push hold everything, and the inbox still fills. The hours are
 * a draft the tab saves; a snooze takes effect at once.
 */
export function QuietHours({
    workspace,
    quiet,
    value,
    disabled,
    onChange: change,
}: {
    workspace: string
    quiet: Quiet
    value: QuietDraft
    disabled: boolean
    onChange: (part: Partial<QuietDraft>) => void
}) {
    const snooze = useAction(snoozeNotificationsOptions(), [
        inboxKeys.notificationPreferences(workspace),
    ])
    const busy = disabled || snooze.isPending
    const timeInput = (which: "start" | "end", label: string) => (
        <input
            type="time"
            aria-label={label}
            value={value[which]}
            disabled={busy || !value.enabled}
            className="rounded-md border border-line bg-bg px-2 py-1"
            onChange={(e) => change({ [which]: e.target.value })}
        />
    )
    return (
        <section aria-labelledby="quiet-hours">
            <h3 id="quiet-hours" className="mb-2 font-semibold">
                Quiet hours
            </h3>
            <div className="grid gap-3 rounded-lg border bg-panel px-4 py-3">
                <div className="flex flex-wrap items-start justify-between gap-2">
                    <label className="flex flex-1 items-start gap-2">
                        <input
                            type="checkbox"
                            className="mt-0.5"
                            checked={value.enabled}
                            disabled={busy}
                            onChange={(e) => change({ enabled: e.target.checked })}
                        />
                        <span>
                            Hold notifications during quiet hours
                            <small className="block text-xs text-ink-faint">
                                Slack, email and Web Push wait, and the inbox still collects. When
                                quiet hours end, each place sends one bundle of what you haven't
                                seen. In your time zone ({quiet.timeZone}).
                            </small>
                        </span>
                    </label>
                    <span className="flex items-center gap-1.5 text-xs">
                        {timeInput("start", "Quiet hours start")} –{" "}
                        {timeInput("end", "Quiet hours end")}
                    </span>
                </div>
                <div className="flex flex-wrap items-center gap-1.5">
                    <span className="w-24 shrink-0 text-xs text-ink-faint">Days</span>
                    {weekDays.map(([day, name]) => {
                        const on = value.days.includes(day)
                        return (
                            <button
                                key={day}
                                type="button"
                                aria-pressed={on}
                                disabled={busy || !value.enabled}
                                onClick={() =>
                                    change({
                                        days: on
                                            ? value.days.filter((d) => d !== day)
                                            : [...value.days, day],
                                    })
                                }
                                className={
                                    "rounded-md border px-2 py-0.5 text-xs " +
                                    (on
                                        ? "border-primary bg-primary/15 text-ink"
                                        : "border-line text-ink-faint hover:bg-hover")
                                }
                            >
                                {name}
                            </button>
                        )
                    })}
                    <span className="text-xs text-ink-faint">
                        Each night starts on the day picked.
                    </span>
                </div>
                <label className="flex items-start gap-2">
                    <input
                        type="checkbox"
                        className="mt-0.5"
                        checked={value.urgentThrough}
                        disabled={busy}
                        onChange={(e) => change({ urgentThrough: e.target.checked })}
                    />
                    <span>
                        Urgent items still come through
                        <small className="block text-xs text-ink-faint">Also while snoozed.</small>
                    </span>
                </label>
                <div className="flex flex-wrap items-center gap-2 border-t pt-3 text-xs">
                    {quiet.snoozedUntil ? (
                        <>
                            <span>
                                <strong>Snoozed</strong> until {until(quiet.snoozedUntil)}.
                            </span>
                            <Button
                                variant="outline"
                                size="sm"
                                disabled={busy}
                                onClick={() => snooze.mutate({ until: "off" })}
                            >
                                End snooze
                            </Button>
                        </>
                    ) : (
                        <>
                            <span className="text-ink-faint">Snooze once:</span>
                            {snoozes.map(([when, name]) => (
                                <Button
                                    key={when}
                                    variant="outline"
                                    size="sm"
                                    disabled={busy}
                                    onClick={() => snooze.mutate({ until: when })}
                                >
                                    {name}
                                </Button>
                            ))}
                        </>
                    )}
                    {!quiet.snoozedUntil && quiet.quietUntil && (
                        <span className="text-ink-faint">
                            Quiet now, until {until(quiet.quietUntil)}.
                        </span>
                    )}
                </div>
                <ErrorText error={snooze.error} className="text-xs text-rose-500" />
            </div>
        </section>
    )
}
