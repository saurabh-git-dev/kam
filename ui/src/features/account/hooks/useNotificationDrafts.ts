import type { Rule } from "@kam/api"
import { useState } from "react"
import type { LiveSettings } from "../../board/liveChanges"
import type { Provider, Quiet } from "../notificationRules"

export type PlaceDraft = { rules: Rule[]; reminders: boolean }
export type QuietDraft = Pick<Quiet, "enabled" | "start" | "end" | "days" | "urgentThrough">
export type OpenDraft = { quiet: QuietDraft; live: LiveSettings }

/** Each tab's edits wait here until its Save, so switching tabs keeps them. */
export function useNotificationDrafts() {
    const [places, setPlaces] = useState<Partial<Record<Provider, PlaceDraft>>>({})
    const [open, setOpen] = useState<OpenDraft>()
    return {
        places,
        setPlace: (provider: Provider, draft?: PlaceDraft) =>
            setPlaces((old) => ({ ...old, [provider]: draft })),
        open,
        setOpen,
    }
}

export const differs = (draft: unknown, saved: unknown) =>
    JSON.stringify(draft) !== JSON.stringify(saved)
