// Puts the person's saved preferences and the workspace's brand colour on the page. The browser keeps a copy of the
// theme, the look and the keys for the next load; the server wins. The first time the server has none of a choice
// that the browser holds from before, the browser's is sent, once.
import type { PreferencesAnswer } from "@kam/api"
import { useEffect } from "react"
import { useMe } from "../shared/lib/me"
import { useFeatures } from "../shared/api/hooks/features"
import { usePreferencesQuery, useSavePreferences } from "../shared/api/hooks/preferences"
import {
    keyOverrides,
    keysFromServer,
    keysToServer,
    setKeyOverrides,
} from "../shared/keyboard/keyMap"
import { applyLook } from "../shared/lib/appearance"
import { setLively } from "../shared/lively/coordinator"
import { applyBrand } from "../shared/lib/brand"
import { setDateSettings, type DateFormat } from "../shared/lib/dates"
import { chooseTheme, themeChoice } from "../shared/lib/theme"
import { keepChoice, lastChoice } from "../features/pilot/hooks/useChatModel"

const sentKey = "kam.preferences.sent"
const dateFormats = new Set<string>(["short", "weekday", "dmy", "mdy", "iso"])

function apply({ preferences }: PreferencesAnswer) {
    const appearance = preferences.appearance ?? {}
    chooseTheme(appearance.theme ?? "system")
    applyLook(appearance)
    setLively({ on: appearance.livelyMark !== false, calm: !!appearance.reduceMotion })
    const formats = preferences.formats ?? {}
    setDateSettings({
        dateFormat:
            formats.date && dateFormats.has(formats.date)
                ? (formats.date as DateFormat)
                : undefined,
        timeFormat: formats.time,
        tipPattern: formats.tip,
    })
    setKeyOverrides(keysFromServer(preferences.keyboard?.keys))
    const pilot = preferences.pilot
    if (pilot?.model) keepChoice({ model: pilot.model, effort: pilot.effort ?? "" })
}

/** What the browser holds that the server has not had yet. */
function fromBrowser({ own }: PreferencesAnswer) {
    const theme = themeChoice()
    const keys = keyOverrides()
    const pilot = lastChoice()
    const input = {
        appearance: !own.appearance?.theme && theme !== "system" ? { theme } : undefined,
        keyboard:
            !Object.keys(own.keyboard?.keys ?? {}).length && Object.keys(keys).length
                ? { keys: keysToServer(keys) }
                : undefined,
        pilot: !own.pilot?.model && pilot ? pilot : undefined,
    }
    return Object.values(input).some(Boolean) ? input : null
}

const alreadySent = () => {
    try {
        return localStorage.getItem(sentKey) === "1"
    } catch {
        return true
    }
}

/** Rendered once beside the router, lazily, so the first screen doesn't wait for it. */
export function PreferencesOnPage() {
    const me = useMe().data
    const signedIn = !!me?.role && !me.mustLink
    const preferences = usePreferencesQuery(signedIn).data
    const brandColor = useFeatures(signedIn).data?.brandColor
    const { mutate: save } = useSavePreferences()
    useEffect(() => {
        if (!preferences) return
        const unsent = alreadySent() ? null : fromBrowser(preferences)
        try {
            localStorage.setItem(sentKey, "1")
        } catch {
            // Without storage the browser's choices are offered again next load.
        }
        if (unsent) save(unsent)
        else apply(preferences)
    }, [preferences, save])
    useEffect(() => {
        if (brandColor !== undefined) applyBrand(brandColor || null)
    }, [brandColor])
    return null
}
