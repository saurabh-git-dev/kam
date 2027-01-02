import type { Available } from "@kam/api"
import { useSavePreferences } from "../../../../shared/api/hooks/preferences"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { ModelEffortPicker } from "../../../../shared/components/ModelEffortPicker"
import type { ChatModel } from "../../hooks/useChatModel"

/** The model and effort the next question goes to. */
export function ModelPicker({
    models,
    chosen,
    disabled,
}: {
    models: Available[]
    chosen: ChatModel
    disabled?: boolean
}) {
    const save = useSavePreferences()
    if (!models.length) return null
    return (
        <>
            <ErrorText error={save.error} />
            <ModelEffortPicker
                label="Model"
                look="bare"
                models={models}
                value={chosen.choice}
                disabled={disabled}
                onChange={(next) => {
                    chosen.pick(next)
                    save.mutate({ pilot: next })
                }}
            />
        </>
    )
}
