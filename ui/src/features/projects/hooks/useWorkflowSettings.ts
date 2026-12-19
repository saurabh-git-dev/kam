import type { CreateLabelInput, CreateStateInput, EditWorkflowInput } from "@kam/api"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useState } from "react"
import { itemsApi } from "../../../shared/api/hooks/items"
import { boardUsageOptions, projectKeys, projectsApi } from "../../../shared/api/hooks/projects"
import type { Entry, Kind } from "../components/Workflow/words"

/** One call of a change; a change can take several, one after the other. */
type Save = () => Promise<unknown>

/** The statuses and labels of a project with how many items use each, and the changes to them. */
export function useWorkflowSettings(workspace: string, projectKey: string) {
    const client = useQueryClient()
    const usage = boardUsageOptions(workspace, projectKey)
    const board = useQuery(usage)
    const [editing, setEditing] = useState<{ kind: Kind; entry?: Entry }>()
    const [removing, setRemoving] = useState<{ kind: Kind; entry: Entry }>()
    const write = useMutation({
        mutationFn: async (input: Save[] | (() => Promise<Save[]>)) => {
            const steps = typeof input === "function" ? await input() : input
            for (const step of steps) await step()
        },
        // Also after a failure: the steps before it were saved.
        onSettled: () =>
            client.invalidateQueries({ queryKey: projectKeys.board(workspace, projectKey) }),
        onSuccess: () => {
            setEditing(undefined)
            setRemoving(undefined)
        },
    })
    const start = (open: () => void) => {
        write.reset()
        open()
    }
    /** Saves a status or a label as it is now. */
    const change = (kind: Kind, id: string, body: EditWorkflowInput) =>
        kind === "states"
            ? projectsApi.updateStates({ key: projectKey, id, body })
            : projectsApi.updateLabels({ key: projectKey, id, body })
    function reorder(rows: Entry[], kind: Kind, from: number, to: number) {
        const order = [...rows]
        order.splice(to, 0, ...order.splice(from, 1))
        write.mutate(
            order.flatMap((row, position) =>
                row.position === position
                    ? []
                    : [
                          () =>
                              change(kind, row.id, {
                                  name: row.name,
                                  position,
                                  aliases: row.aliases,
                              }),
                      ],
            ),
        )
    }
    function save(kind: Kind, entry: Entry | undefined, body: CreateStateInput) {
        let step: Save = () => projectsApi.createState({ key: projectKey, body })
        if (kind === "labels")
            step = () =>
                projectsApi.createLabel({ key: projectKey, body: body as CreateLabelInput })
        if (entry) step = () => change(kind, entry.id, { ...body, position: entry.position })
        write.mutate([step])
    }
    function remove(kind: Kind, entry: Entry, stateId: string) {
        write.mutate(async () => {
            // Every item of the status, archived and long closed ones too, comes from the server.
            const itemIds = stateId
                ? ((await projectsApi.stateItems({ key: projectKey, id: entry.id })).itemIds ?? [])
                : []
            const moves: Save[] = []
            for (let i = 0; i < itemIds.length; i += 500) {
                const body = { itemIds: itemIds.slice(i, i + 500), stateId, anyway: true }
                moves.push(() => itemsApi.bulkMove({ key: projectKey, body }))
            }
            // Removing takes no body; the generated call asks for one.
            const none = {} as EditWorkflowInput
            const at = { key: projectKey, id: entry.id, body: none }
            return [
                ...moves,
                () =>
                    kind === "states" ? projectsApi.removeStates(at) : projectsApi.removeLabels(at),
            ]
        })
    }
    const restoreLabels = () => write.mutate([() => projectsApi.restoreLabels({ key: projectKey })])
    return {
        board,
        key: usage.queryKey,
        write,
        editing,
        setEditing,
        removing,
        setRemoving,
        start,
        reorder,
        save,
        remove,
        restoreLabels,
    }
}
