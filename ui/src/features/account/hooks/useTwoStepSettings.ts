import { useState } from "react"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import {
    authKeys,
    twoStepOptions,
    twoStepPreferOptions,
    twoStepRecoveryOptions,
    twoStepRemoveOptions,
} from "../../../shared/api/hooks/auth"
import { useAction } from "../../../shared/api/useAction"
import { Refused } from "../../../shared/lib/request"
import type { StepKind } from "../components/TwoStep/ways"

/** What the dialog of the two-step settings does: add a step, remove one, or make new recovery codes. */
export type Todo =
    | { add: StepKind }
    | { remove: StepKind; id?: string; name: string }
    | { recovery: true }

/** The state of someone's two-step settings: what they have, and the one change open in the dialog. */
export function useTwoStepSettings() {
    const client = useQueryClient()
    const status = useQuery(twoStepOptions())
    const refresh = () => client.invalidateQueries({ queryKey: authKeys.twoStep() })
    const keys = [authKeys.twoStep()]
    const [todo, setTodo] = useState<Todo | null>(null)
    // New recovery codes, which are shown once.
    const [codes, setCodes] = useState<string[]>()
    // When the confirmation ran out while the dialog was open, it asks for it again.
    const onError = (error: Error) => error instanceof Refused && error.prove && refresh()
    const remove = useAction({ ...twoStepRemoveOptions(), gcTime: 0, onError }, keys, () => close())
    const recovery = useAction(
        { ...twoStepRecoveryOptions(), gcTime: 0, onError },
        keys,
        (answer) => setCodes(answer.recovery),
    )
    const prefer = useAction(twoStepPreferOptions(), keys)
    // Confirmed: what was refused for want of it can be tried again.
    function proved() {
        remove.reset()
        recovery.reset()
        void refresh()
    }
    function close() {
        setTodo(null)
        setCodes(undefined)
        remove.reset()
        recovery.reset()
    }
    return {
        status,
        refresh,
        proved,
        todo,
        setTodo,
        codes,
        setCodes,
        close,
        remove,
        recovery,
        prefer,
    }
}

export type TwoStepSettingsState = ReturnType<typeof useTwoStepSettings>
