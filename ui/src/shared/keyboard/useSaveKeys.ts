import { usePreferences, useSavePreferences } from "../api/hooks/preferences"
import { keyOverrides, keysToServer } from "./keyMap"

/** Saves the keys as they are now to the person's preferences, taking out the ones put back to their default. */
export function useSaveKeys() {
    const own = usePreferences().data?.own.keyboard?.keys ?? {}
    const save = useSavePreferences()
    return {
        ...save,
        saveKeys() {
            const keys = keyOverrides()
            const reset = Object.keys(own)
                .filter((id) => !(id in keys))
                .map((id) => "keyboard.keys." + id)
            save.mutate({ keyboard: { keys: keysToServer(keys) }, reset })
        },
    }
}
