import type { Available } from "@kam/api"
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
    if (!models.length) return null
    return (
        <ModelEffortPicker
            label="Model"
            look="bare"
            models={models}
            value={chosen.choice}
            disabled={disabled}
            onChange={chosen.pick}
        />
    )
}
