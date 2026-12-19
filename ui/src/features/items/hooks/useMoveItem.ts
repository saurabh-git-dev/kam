import type { MoveChoice, MoveToProjectAnswer } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { moveOptions, moveToProjectOptions } from "../../../shared/api/hooks/items"
import { useAction } from "../../../shared/api/useAction"

type Picks = {
    stateId: string
    labelIds: string[]
    assigneeIds: string[]
    cycleId: string
    moduleId: string
    skipRelations: boolean
    leaveSubItems: boolean
}

const picked = (choices: MoveChoice[]) =>
    choices.filter((choice) => choice.picked).map((choice) => choice.id)

/**
 * The state of the move dialog (ATL-268): the target project, and what the item takes there. What the person has not
 * changed follows what kam picks for that project: the status of the same name or group, labels of the same name, and
 * the assignees who can see it.
 */
export function useMoveItem(url: string, onMoved: (answer: MoveToProjectAnswer) => void) {
    const [target, setTarget] = useState("")
    const [edits, setEdits] = useState<Partial<Picks>>({})
    const options = useQuery(moveOptions(url, target))
    const shown = target ? options.data : undefined
    const picks: Picks = {
        stateId: shown?.states.find((state) => state.picked)?.id ?? "",
        labelIds: shown ? picked(shown.labels) : [],
        assigneeIds: shown ? picked(shown.people) : [],
        cycleId: "",
        moduleId: "",
        skipRelations: false,
        leaveSubItems: false,
        ...edits,
    }
    const move = useAction(moveToProjectOptions(url), [["board"]], onMoved)
    return {
        target,
        choose: (key: string) => {
            setTarget(key)
            setEdits({})
            move.reset()
        },
        projects: options.data?.projects ?? [],
        loading: options.isPending,
        error: options.error ?? move.error,
        shown,
        picks,
        change: (change: Partial<Picks>) => setEdits((old) => ({ ...old, ...change })),
        move,
        submit: () =>
            move.mutate({
                project: target,
                stateId: picks.stateId,
                labelIds: picks.labelIds,
                assigneeIds: picks.assigneeIds,
                cycleId: picks.cycleId || undefined,
                moduleId: picks.moduleId || undefined,
                skipRelations: picks.skipRelations,
                leaveSubItems: picks.leaveSubItems,
            }),
    }
}

export type MoveItem = ReturnType<typeof useMoveItem>
