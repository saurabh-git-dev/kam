import type { FormatsTimeEnum, FormatsWeekStartEnum } from "@kam/api"
import { ChoiceRow, Rows } from "../../../settings/SettingsParts"
import type { PreferencesForm } from "./form"
import { Source } from "./Source"
import { TipPattern } from "./TipPattern"

export const dates = [
    ["weekday", "Mon 4 Jan"],
    ["dmy", "04/01"],
    ["mdy", "01/04"],
    ["iso", "2027-01-04"],
] as const
export const times = [
    ["24h", "24-hour"],
    ["12h", "12-hour"],
] as const satisfies readonly (readonly [FormatsTimeEnum, string])[]
export const weekStarts = [
    ["monday", "Monday"],
    ["sunday", "Sunday"],
    ["saturday", "Saturday"],
] as const satisfies readonly (readonly [FormatsWeekStartEnum, string])[]
/** The moment the examples show, written in the person's own time zone. */
const sample = Date.UTC(2027, 0, 4, 8, 30)

/** How dates and times are written, and what the tooltip on a date shows. */
export function FormatsFields(form: PreferencesForm) {
    const formats = form.value.formats ?? {}
    const set = (patch: typeof formats) => form.set({ formats: patch })
    return (
        <div className="grid gap-4">
            <Rows>
                <ChoiceRow
                    name="Date"
                    about="The year shows only when it isn't this year."
                    options={dates}
                    value={dates.find(([id]) => id === formats.date)?.[0] ?? "weekday"}
                    disabled={form.disabled}
                    onChange={(date) => set({ date })}
                    aside={<Source form={form} path="formats.date" />}
                />
                <ChoiceRow
                    name="Time"
                    options={times}
                    value={formats.time ?? "24h"}
                    disabled={form.disabled}
                    onChange={(time) => set({ time })}
                    aside={<Source form={form} path="formats.time" />}
                />
                <ChoiceRow
                    name="Week starts on"
                    options={weekStarts}
                    value={formats.weekStart ?? "monday"}
                    disabled={form.disabled}
                    onChange={(weekStart) => set({ weekStart })}
                    aside={<Source form={form} path="formats.weekStart" />}
                />
            </Rows>
            <div>
                <h3 className="mb-1 font-semibold">Date tooltips</h3>
                <p className="mb-3 text-ink-faint">
                    Point at any date to see the exact moment, written as you set it here.
                </p>
                <Rows>
                    <TipPattern form={form} at={sample} />
                </Rows>
            </div>
        </div>
    )
}
