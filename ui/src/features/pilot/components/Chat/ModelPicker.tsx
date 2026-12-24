import type { Available } from "@kam/api"
import { EffortSelect, ModelSelect } from "../../../../shared/components/ModelSelect"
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
    const { choice, model } = chosen
    if (!models.length) return null
    const levels = model?.effortLevels ?? []
    return (
        <>
            <ModelSelect
                label="Model"
                look="bare"
                models={models}
                value={choice?.model ?? ""}
                disabled={disabled}
                onChange={(next) => {
                    const to = models.find((one) => one.id === next)
                    const keep =
                        choice?.effort && to?.effortLevels?.includes(choice.effort as never)
                    chosen.pick({ model: next, effort: keep ? choice!.effort : "" })
                }}
            />
            {choice && levels.length > 0 && (
                <EffortSelect
                    label="Effort"
                    look="bare"
                    levels={levels}
                    value={choice.effort}
                    disabled={disabled}
                    onChange={(effort) => chosen.pick({ model: choice.model, effort })}
                />
            )}
        </>
    )
}
