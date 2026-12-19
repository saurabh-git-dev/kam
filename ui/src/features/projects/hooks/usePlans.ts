import { useState } from "react"
import { projectKeys, projectsApi } from "../../../shared/api/hooks/projects"
import { useAction } from "../../../shared/api/useAction"
import { isClosed } from "../../../shared/lib/dates"
import type { Item, State } from "../../items/boardDisplay"
import {
    tabOf,
    type Kind,
    type Open,
    type Plan,
    type Save,
    type Tab,
} from "../components/Plans/words"

/** Sends one change of the cycles or modules page, and reads the board again when it worked. */
function useWrite(kind: Kind, workspace: string, key: string) {
    return useAction(
        {
            mutationFn: async (change: Save): Promise<unknown> => {
                if ("cycleItems" in change)
                    return projectsApi.moveCycleItems({ key, body: change.cycleItems })
                if ("moduleItems" in change)
                    return projectsApi.setModuleItems({
                        key,
                        module: change.id,
                        body: change.moduleItems,
                    })
                if ("remove" in change)
                    return kind === "cycle"
                        ? projectsApi.deleteCycle({ key, cycle: change.remove })
                        : projectsApi.deleteModule({ key, module: change.remove })
                const { save: body, id } = change
                if (kind === "module")
                    return id
                        ? projectsApi.updateModule({ key, module: id, body })
                        : projectsApi.addModule({ key, body })
                return id
                    ? projectsApi.updateCycle({ key, cycle: id, body })
                    : projectsApi.addCycle({ key, body })
            },
        },
        [projectKeys.board(workspace, key)],
    )
}

/** The cycles or modules of a project in their tabs, which are open, the dialog and the changes. */
export function usePlans({
    kind,
    plans,
    items,
    states,
    workspace,
    projectKey,
}: {
    kind: Kind
    plans: Plan[]
    items: Item[]
    states: State[]
    workspace: string
    projectKey: string
}) {
    const groups = new Map(states.map((state) => [state.id, state.stateGroup]))
    const rows = plans.map((plan) => {
        const planned = items.filter(
            (item) => (kind === "cycle" ? item.cycleId : item.moduleId) === plan.id,
        )
        const inGroup = (group: string) =>
            planned.filter((item) => groups.get(item.stateId) === group).length
        const done = inGroup("completed")
        const total = planned.length - inGroup("cancelled")
        return {
            plan,
            planned,
            done,
            started: inGroup("started"),
            total,
            tab: tabOf(plan, done, total),
        }
    })
    const linked = new URLSearchParams(location.search).get(kind)
    const [tab, setTab] = useState<Tab>(
        () => rows.find((row) => row.plan.id === linked)?.tab ?? "active",
    )
    const [opened, setOpened] = useState<Record<string, boolean>>(linked ? { [linked]: true } : {})
    const [dialog, setDialog] = useState<Open | null>(null)
    const write = useWrite(kind, workspace, projectKey)
    const open = (next: Open | null) => {
        write.reset()
        setDialog(next)
    }
    const shown = rows.filter((row) => row.tab === tab)
    if (kind === "cycle" && tab === "completed") shown.reverse()
    // When one cycle or module is running, that is what people come for, so it starts open. Both kinds work the same.
    const expanded = (id: string) => opened[id] ?? (tab === "active" && shown.length === 1)
    return {
        rows,
        shown,
        tab,
        setTab,
        expanded,
        toggle: (id: string) => setOpened({ ...opened, [id]: !expanded(id) }),
        dialog,
        /** The plan the dialog is about, with its items. */
        row: dialog?.plan && rows.find((one) => one.plan.id === dialog.plan!.id),
        open,
        write,
        save: (change: Save) => write.mutate(change, { onSuccess: () => setDialog(null) }),
        remove: (plan: Plan, item: Item) =>
            write.mutate(
                kind === "cycle"
                    ? { cycleItems: { itemIds: [item.id], sourceId: plan.id, destinationId: null } }
                    : { moduleItems: { itemIds: [item.id], linked: false }, id: plan.id },
            ),
        isOpen: (item: Item) => !item.archivedAt && !isClosed(groups.get(item.stateId)),
    }
}

export type PlansState = ReturnType<typeof usePlans>
export type PlanRow = PlansState["rows"][number]
