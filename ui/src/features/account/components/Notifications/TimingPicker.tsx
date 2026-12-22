import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@kam/ui"
import {
    timings,
    weekdayNames,
    withTiming,
    type ChannelInfo,
    type Rule,
} from "../../notificationRules"

const digestNames: Record<string, string> = {
    every_day: "Every day",
    every_week: "Every week",
    every_month: "Every month",
}

function minutesName(minutes: number) {
    if (!minutes) return "Right away"
    if (minutes % 60) return `Every ${minutes} minutes`
    return minutes === 60 ? "Every hour" : `Every ${minutes / 60} hours`
}

/** When a rule sends: right away, a bundle every few minutes, or a digest the channel offers on a day and at a time. */
export function TimingPicker({
    label,
    rule,
    channel,
    disabled,
    onChange,
}: {
    label: string
    rule: Rule
    channel: ChannelInfo
    disabled: boolean
    onChange: (rule: Rule) => void
}) {
    const digest = rule.schedule && rule.schedule !== "every_minute"
    const choices: { value: string; label: string }[] = [
        ...timings(channel).map((m) => ({ value: String(m), label: minutesName(m) })),
        ...channel.digests.map((one) => ({ value: one, label: digestNames[one] ?? one })),
    ]
    const days =
        rule.schedule === "every_week"
            ? weekdayNames.map((name, i) => ({ value: String(i), label: name }))
            : Array.from({ length: 31 }, (_, i) => ({
                  value: String(i + 1),
                  label: "Day " + (i + 1),
              }))
    return (
        <div className="flex flex-wrap items-center gap-2 font-normal">
            <Pick
                label={label}
                value={digest ? (rule.schedule ?? "") : String(rule.minutes ?? 0)}
                items={choices}
                disabled={disabled}
                onChange={(choice) => onChange(withTiming(rule, choice))}
            />
            {(rule.schedule === "every_week" || rule.schedule === "every_month") && (
                <Pick
                    label={rule.schedule === "every_week" ? "Weekday" : "Day of the month"}
                    value={String(rule.day ?? "")}
                    items={days}
                    disabled={disabled}
                    onChange={(day) => onChange({ ...rule, day: Number(day) })}
                />
            )}
            {digest && (
                <input
                    type="time"
                    aria-label="Time of day"
                    value={rule.at ?? "08:00"}
                    disabled={disabled}
                    className="rounded-md border border-line bg-canvas px-2 py-1"
                    onChange={(event) =>
                        event.target.value && onChange({ ...rule, at: event.target.value })
                    }
                />
            )}
        </div>
    )
}

function Pick({
    label,
    value,
    items,
    disabled,
    onChange,
}: {
    label: string
    value: string
    items: { value: string; label: string }[]
    disabled: boolean
    onChange: (value: string) => void
}) {
    return (
        <Select
            items={items}
            value={value}
            disabled={disabled}
            onValueChange={(next) => next != null && onChange(String(next))}
        >
            <SelectTrigger aria-label={label} size="sm">
                <SelectValue />
            </SelectTrigger>
            <SelectContent>
                {items.map((one) => (
                    <SelectItem key={one.value} value={one.value}>
                        {one.label}
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    )
}
