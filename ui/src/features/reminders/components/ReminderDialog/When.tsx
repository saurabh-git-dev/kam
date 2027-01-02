import { Input, Label } from "@kam/ui"
import { fullText } from "../../../../shared/lib/dates"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Pill } from "../../../account/components/Notifications/Choices"
import { Picker } from "../../../settings/components/PilotSettings/Picker"
import type { Repeat, ReminderForm } from "../../hooks/useReminderForm"
import { Zone } from "./Zone"

const repeats: [Repeat, string, string][] = [
    ["once", "Once", ""],
    ["day", "Daily", "days"],
    ["week", "Weekly", "weeks"],
    ["month", "Monthly", "months"],
]
const weekdays = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"]
const field = "w-40 max-w-full rounded-md border border-line bg-bg px-2 py-1"

function toggle(list: number[], one: number) {
    return list.includes(one)
        ? list.filter((x) => x !== one)
        : [...list, one].toSorted((a, b) => a - b)
}

/** Step 2: when it runs. Shown in words, with the next dates, as the server works them out. */
export function When({ form }: { form: ReminderForm }) {
    const { draft, change, preview } = form
    const unit = repeats.find(([kind]) => kind === draft.repeat)?.[2]
    // Days before the end are kept as counted back from the end: -1 is the last day, so N days before it is -(N+1).
    const before = draft.monthDays.filter((d) => d < -1).map((d) => -d - 1)
    return (
        <div className="grid gap-4">
            <div role="group" aria-label="Repeats" className="flex flex-wrap gap-1.5">
                {repeats.map(([kind, name]) => (
                    <Pill
                        key={kind}
                        on={draft.repeat === kind}
                        disabled={false}
                        onClick={() => change({ repeat: kind })}
                    >
                        {name}
                    </Pill>
                ))}
            </div>
            {draft.repeat === "once" ? (
                <Label className="flex items-center gap-2 font-normal">
                    On
                    <input
                        type="date"
                        className={field}
                        value={draft.day}
                        onChange={(e) => e.target.value && change({ day: e.target.value })}
                    />
                </Label>
            ) : (
                <div className="flex flex-wrap items-center gap-2 text-sm">
                    Every
                    <Picker
                        label="Every"
                        value={String(draft.every)}
                        items={Array.from({ length: 12 }, (_, i) => ({
                            value: String(i + 1),
                            label: i ? `${i + 1} ${unit}` : (unit?.slice(0, -1) ?? ""),
                        }))}
                        onChange={(n) => change({ every: Number(n) })}
                    />
                    {draft.every > 1 && (
                        <Label className="flex items-center gap-2 font-normal">
                            counted from
                            <input
                                type="date"
                                className={field}
                                value={draft.start}
                                onChange={(e) =>
                                    e.target.value && change({ start: e.target.value })
                                }
                            />
                        </Label>
                    )}
                </div>
            )}
            {draft.repeat === "week" && (
                <div role="group" aria-label="Weekdays" className="flex flex-wrap gap-1.5">
                    {weekdays.map((name, i) => (
                        <Pill
                            key={name}
                            on={draft.weekDays.includes(i)}
                            disabled={false}
                            onClick={() => change({ weekDays: toggle(draft.weekDays, i) })}
                        >
                            {name}
                        </Pill>
                    ))}
                </div>
            )}
            {draft.repeat === "month" && (
                <div className="grid gap-2">
                    <div
                        role="group"
                        aria-label="Days of the month"
                        className="grid grid-cols-8 gap-1"
                    >
                        {Array.from({ length: 31 }, (_, i) => (
                            <Pill
                                key={i}
                                on={draft.monthDays.includes(i + 1)}
                                disabled={false}
                                onClick={() =>
                                    change({ monthDays: toggle(draft.monthDays, i + 1) })
                                }
                            >
                                {i + 1}
                            </Pill>
                        ))}
                        <Pill
                            on={draft.monthDays.includes(-1)}
                            disabled={false}
                            onClick={() => change({ monthDays: toggle(draft.monthDays, -1) })}
                        >
                            Last
                        </Pill>
                    </div>
                    <Label className="flex flex-wrap items-center gap-2 font-normal">
                        Also
                        <Input
                            type="number"
                            min={1}
                            max={30}
                            className="mt-0 w-16"
                            aria-label="Days before the end of the month"
                            value={before.length ? String(before[0]) : ""}
                            onChange={(e) => {
                                const n = Math.round(Number(e.target.value))
                                const kept = draft.monthDays.filter((d) => d >= -1)
                                change({
                                    monthDays: n >= 1 && n <= 30 ? [...kept, -(n + 1)] : kept,
                                })
                            }}
                        />
                        days before the end of the month
                    </Label>
                </div>
            )}
            <Label className="flex items-center gap-2 font-normal">
                <span className="shrink-0">At</span>
                <input
                    type="time"
                    className={field}
                    value={draft.at}
                    onChange={(e) => e.target.value && change({ at: e.target.value })}
                />
            </Label>
            {draft.repeat !== "once" && (
                <Label className="flex flex-wrap items-center gap-2 font-normal">
                    <span className="shrink-0">Until</span>
                    <input
                        type="date"
                        className={field}
                        value={draft.endsOn}
                        onChange={(e) => change({ endsOn: e.target.value })}
                    />
                    <span className="text-xs text-ink-faint">Leave empty to keep it going.</span>
                </Label>
            )}
            <Zone form={form} shown={preview.data?.zone ?? ""} />
            <div
                className="rounded-lg border border-line bg-hover px-3 py-2 text-sm"
                aria-live="polite"
            >
                {preview.isSuccess && (
                    <>
                        <strong>{preview.data.words}</strong>
                        <ul className="mt-1 text-xs text-ink-faint">
                            {preview.data.next.length ? (
                                preview.data.next.map((at) => (
                                    <li key={at}>{fullText(at, preview.data.zone)}</li>
                                ))
                            ) : (
                                <li>It would not run again.</li>
                            )}
                        </ul>
                    </>
                )}
                <ErrorText error={preview.error} />
            </div>
        </div>
    )
}
