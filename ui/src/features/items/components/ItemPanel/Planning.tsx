import type { PlanItemInput } from "@kam/api"
import { ArrowUpRight, Box, RefreshCw } from "@kam/ui/icons"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { useFeatureCheck } from "../../../../shared/lib/features"
import { ItemPicker } from "../../ItemPickers"
import { PlanningPreview, PreviewLink } from "../../PlanningPreview"
import { usePanel } from "./context"
import { none, Property, valueLook } from "./PropertyRow"

export function Planning() {
    const { items, id, cycles, modules, states, projectKey, canEdit, busy, write, at } = usePanel()
    const on = useFeatureCheck(projectKey)
    const planning = items.find((one) => one.id === id)
    if (!planning) return null
    return (["cycle", "module"] as const)
        .filter((kind) => on(kind === "cycle" ? "cycles" : "modules"))
        .map((kind) => {
            const title = kind === "cycle" ? "Cycle" : "Module"
            const list = kind === "cycle" ? cycles : modules
            const currentId = kind === "cycle" ? planning.cycleId : planning.moduleId
            const selected = list.find((v) => v.id === currentId)
            return (
                <Property key={kind} icon={kind === "cycle" ? <RefreshCw /> : <Box />} name={title}>
                    <ItemPicker
                        name={kind}
                        title={title}
                        busy={busy}
                        disabled={!canEdit}
                        look={valueLook}
                        chevron={false}
                        search
                        options={[
                            { id: "", text: "Unassigned", selected: !currentId },
                            ...list.map((v) => ({
                                id: v.id,
                                text: v.name,
                                selected: currentId === v.id,
                            })),
                        ]}
                        onChoose={(value) =>
                            write.mutate({
                                run: () =>
                                    itemsApi.planItem({
                                        ...at,
                                        body: {
                                            moduleId: planning.moduleId,
                                            cycleId: planning.cycleId,
                                            [kind + "Id"]: value || null,
                                        } as PlanItemInput,
                                    }),
                            })
                        }
                    >
                        {selected ? <span className="truncate">{selected.name}</span> : none}
                    </ItemPicker>
                    {selected && (
                        <PreviewLink
                            compact
                            href={"?section=" + kind + "s&" + kind + "=" + selected.id}
                            preview={
                                <PlanningPreview
                                    plan={selected}
                                    items={items}
                                    states={states}
                                    projectKey={projectKey}
                                />
                            }
                        >
                            <ArrowUpRight size={14} aria-label={"Open " + selected.name} />
                        </PreviewLink>
                    )}
                </Property>
            )
        })
}
