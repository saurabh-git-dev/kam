import type { Available, ShowSessionAnswer } from "@kam/api"
import { useState } from "react"

/** A model and how hard it thinks. An empty effort is the model's own default. */
export type ModelChoice = { model: string; effort: string }

const stored = "kam.pilot.model"

function lastChoice(): ModelChoice | null {
    try {
        const kept = JSON.parse(localStorage.getItem(stored) ?? "null")
        return typeof kept?.model === "string"
            ? { model: kept.model, effort: String(kept.effort ?? "") }
            : null
    } catch {
        // Something else wrote there; the default applies.
        return null
    }
}

/**
 * The model a question goes to. An open chat keeps its own; a new chat starts with the person's last choice, then
 * the Chats setting. A model that cannot answer now is not offered.
 */
export function useChatModel(
    models: Available[],
    fallback: ModelChoice | null | undefined,
    chat: ShowSessionAnswer | undefined,
    opened: string,
) {
    const [picked, setPicked] = useState<{ at: string; choice: ModelChoice } | null>(null)
    const here = picked?.at === opened ? picked.choice : null
    const usable = (one: ModelChoice | null | undefined) =>
        one && models.some((model) => model.id === one.model) ? one : null
    const saved = chat?.model ? { model: chat.model, effort: chat.effort } : null
    const choice = usable(here) ?? usable(saved) ?? usable(lastChoice()) ?? usable(fallback) ?? null
    const model = models.find((one) => one.id === choice?.model)
    return {
        choice,
        model,
        /** The chat's model was changed here and not asked with yet. */
        changed: !!here && !!saved && here.model !== saved.model,
        pick(next: ModelChoice) {
            setPicked({ at: opened, choice: next })
            try {
                localStorage.setItem(stored, JSON.stringify(next))
            } catch {
                // Private windows may refuse; the choice still holds here.
            }
        },
    }
}
export type ChatModel = ReturnType<typeof useChatModel>
