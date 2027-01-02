import { Button } from "@kam/ui"
import { chosen, type PreferencesForm } from "./form"

/** Where a value comes from: "Default" while it is, and Reset once the person changed it. */
export function Source({ form, path }: { form: PreferencesForm; path: string }) {
    if (!form.own || !form.reset) return null
    if (!chosen(form, path)) return <span className="text-xs text-ink-faint">Default</span>
    return (
        <Button
            type="button"
            variant="ghost"
            size="sm"
            disabled={form.disabled}
            onClick={() => form.reset?.(path)}
        >
            Reset
        </Button>
    )
}
