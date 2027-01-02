import type { WritingToolbarEnum } from "@kam/api"
import { ChoiceRow, Rows } from "../../../settings/SettingsParts"
import type { PreferencesForm } from "./form"
import { Source } from "./Source"

export const toolbars = [
    ["buttons", "Buttons"],
    ["grouped", "Grouped"],
    ["off", "Off"],
] as const satisfies readonly (readonly [WritingToolbarEnum, string])[]

/** How writing a comment looks. */
export function WritingFields(form: PreferencesForm) {
    return (
        <Rows>
            <ChoiceRow
                name="Comment toolbar"
                about="The formatting buttons above a comment. Descriptions and wiki pages always use the / menu."
                options={toolbars}
                value={form.value.writing?.toolbar ?? "buttons"}
                disabled={form.disabled}
                onChange={(toolbar) => form.set({ writing: { toolbar } })}
                aside={<Source form={form} path="writing.toolbar" />}
            />
        </Rows>
    )
}
