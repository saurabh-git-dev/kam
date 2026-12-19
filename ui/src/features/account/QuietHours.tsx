import { useState } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import {
    inboxKeys,
    setQuietHoursOptions,
    snoozeNotificationsOptions,
} from "../../shared/api/hooks/inbox"
import { weekDays, type Quiet } from "./notificationRules"

const until = (at: string) =>
    new Date(at).toLocaleString([], { weekday: "short", hour: "2-digit", minute: "2-digit" })

const snoozes = [
    ["hour", "1 hour"],
    ["tomorrow", "Until tomorrow"],
    ["monday", "Until Monday"],
] as const

/** Quiet hours and one-off snoozes: Slack, email and Web Push hold everything, and the inbox still fills. */
export function QuietHours({ workspace, quiet }: { workspace: string; quiet: Quiet }) {
    const client = useQueryClient()
    const [times, setTimes] = useState({ start: quiet.start, end: quiet.end })
    const refresh = () =>
        client.invalidateQueries({ queryKey: inboxKeys.notificationPreferences(workspace) })
    // The generated call sends only the fields of quiet hours, not what the settings add to them.
    const save = useMutation({ ...setQuietHoursOptions(), onSettled: refresh })
    const snooze = useMutation({ ...snoozeNotificationsOptions(), onSettled: refresh })
    const busy = save.isPending || snooze.isPending
    const change = (part: Partial<Quiet>) => save.mutate({ ...quiet, ...times, ...part })
    const timeInput = (which: "start" | "end", label: string) => (
        <input
            type="time"
            aria-label={label}
            value={times[which]}
            disabled={busy || !quiet.enabled}
            className="rounded-md border border-line bg-canvas px-2 py-1"
            onChange={(e) => setTimes({ ...times, [which]: e.target.value })}
            onBlur={() => {
                if (times[which] && times[which] !== quiet[which] && times.start !== times.end)
                    change({})
            }}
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
                            checked={quiet.enabled}
                            disabled={busy}
                            onChange={(e) => change({ enabled: e.target.checked })}
                        />
                        <span>
                            Hold notifications during quiet hours
                            <small className="block text-xs text-muted">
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
                    <span className="w-24 shrink-0 text-xs text-muted">Days</span>
                    {weekDays.map(([day, name]) => {
                        const on = quiet.days.includes(day)
                        return (
                            <button
                                key={day}
                                type="button"
                                aria-pressed={on}
                                disabled={busy || !quiet.enabled}
                                onClick={() =>
                                    change({
                                        days: on
                                            ? quiet.days.filter((d) => d !== day)
                                            : [...quiet.days, day],
                                    })
                                }
                                className={
                                    "rounded-md border px-2 py-0.5 text-xs " +
                                    (on
                                        ? "border-primary bg-primary/15 text-foreground"
                                        : "border-line text-muted hover:bg-soft")
                                }
                            >
                                {name}
                            </button>
                        )
                    })}
                    <span className="text-xs text-muted">Each night starts on the day picked.</span>
                </div>
                <label className="flex items-start gap-2">
                    <input
                        type="checkbox"
                        className="mt-0.5"
                        checked={quiet.urgentThrough}
                        disabled={busy}
                        onChange={(e) => change({ urgentThrough: e.target.checked })}
                    />
                    <span>
                        Urgent items still come through
                        <small className="block text-xs text-muted">Also while snoozed.</small>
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
                            <span className="text-muted">Snooze once:</span>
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
                        <span className="text-muted">
                            Quiet now, until {until(quiet.quietUntil)}.
                        </span>
                    )}
                </div>
                {(save.error || snooze.error) && (
                    <p role="alert" className="text-xs text-rose-500">
                        Could not save. Check the times and try again.
                    </p>
                )}
            </div>
        </section>
    )
}
