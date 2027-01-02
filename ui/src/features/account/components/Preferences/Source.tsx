import { Button } from "@kam/ui"
import { chosen, type PreferencesForm } from "./form"

/** Reset, once the person changed a value from its default. */
export function Source({ form, path }: { form: PreferencesForm; path: string }) {
    if (!form.own || !form.reset || !chosen(form, path)) return null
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
