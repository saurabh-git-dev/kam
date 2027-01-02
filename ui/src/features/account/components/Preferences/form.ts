import type { Preferences } from "@kam/api"

/** What a part of the preferences form reads and changes: the person's own, or the workspace's defaults. */
export type PreferencesForm = {
    /** What counts now. */
    value: Preferences
    /** What was chosen at this level, to say "Default" for the rest; left out for the defaults themselves. */
    own?: Preferences
    set: (patch: Preferences) => void
    /** Takes a dotted path such as appearance.theme back to the default. */
    reset?: (path: string) => void
    disabled: boolean
}

/** Whether the path is set at this level; true when there is no level below the defaults. */
export function chosen(form: PreferencesForm, path: string) {
    if (!form.own) return true
    const [section, key] = path.split(".") as [keyof Preferences, string]
    const part = form.own[section] as Record<string, unknown> | undefined
    return part?.[key] !== undefined
}
