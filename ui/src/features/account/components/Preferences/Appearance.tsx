import type {
    AppearanceBordersEnum,
    AppearanceDensityEnum,
    AppearanceTextSizeEnum,
    AppearanceThemeEnum,
} from "@kam/api"
import { ChoiceRow, Rows, SwitchRow } from "../../../settings/SettingsParts"
import type { PreferencesForm } from "./form"
import { productName } from "../../../../shared/lib/product"
import { Source } from "./Source"

export const themes = [
    ["system", "System"],
    ["light", "Light"],
    ["dark", "Dark"],
] as const satisfies readonly (readonly [AppearanceThemeEnum, string])[]
export const densities = [
    ["comfortable", "Comfortable"],
    ["compact", "Compact"],
] as const satisfies readonly (readonly [AppearanceDensityEnum, string])[]
export const sizes = [
    ["small", "Small"],
    ["medium", "Medium"],
    ["large", "Large"],
] as const satisfies readonly (readonly [AppearanceTextSizeEnum, string])[]
export const borders = [
    ["soft", "Soft"],
    ["strong", "Strong"],
] as const satisfies readonly (readonly [AppearanceBordersEnum, string])[]

/** Theme, density, text size, borders, motion and the lively mark. */
export function AppearanceFields(form: PreferencesForm) {
    const look = form.value.appearance ?? {}
    const set = (patch: typeof look) => form.set({ appearance: patch })
    return (
        <Rows>
            <ChoiceRow
                name="Theme"
                about={
                    (look.theme ?? "system") === "system"
                        ? "Follows your device's light or dark mode."
                        : "Stays the same whatever your device uses."
                }
                options={themes}
                value={look.theme ?? "system"}
                disabled={form.disabled}
                onChange={(theme) => set({ theme })}
                aside={<Source form={form} path="appearance.theme" />}
            />
            <ChoiceRow
                name="Density"
                about="How much space rows and cards take."
                options={densities}
                value={look.density ?? "comfortable"}
                disabled={form.disabled}
                onChange={(density) => set({ density })}
                aside={<Source form={form} path="appearance.density" />}
            />
            <ChoiceRow
                name="Text size"
                about="The size of text everywhere, menus included."
                options={sizes}
                value={look.textSize ?? "medium"}
                disabled={form.disabled}
                onChange={(textSize) => set({ textSize })}
                aside={<Source form={form} path="appearance.textSize" />}
            />
            <ChoiceRow
                name="Borders"
                about="Strong borders make cards, panels and dividers easier to see."
                options={borders}
                value={look.borders ?? "soft"}
                disabled={form.disabled}
                onChange={(value) => set({ borders: value })}
                aside={<Source form={form} path="appearance.borders" />}
            />
            <SwitchRow
                name="Reduce motion"
                about="Turns off moving panels and fades."
                checked={!!look.reduceMotion}
                disabled={form.disabled}
                onChange={(reduceMotion) => set({ reduceMotion })}
            />
            <SwitchRow
                name={"Lively " + productName + " mark"}
                about="The mark looks at your pointer and reacts for a moment to what just happened. Off keeps it still everywhere."
                checked={look.livelyMark !== false}
                disabled={form.disabled}
                onChange={(livelyMark) => set({ livelyMark })}
            />
        </Rows>
    )
}
