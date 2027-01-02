import type { PlanItemInput } from "@kam/api"
import { Box, RefreshCw } from "@kam/ui/icons"
import { Fragment } from "react"
import { itemsApi } from "../../../../shared/api/hooks/items"
import { useFeatureCheck } from "../../../../shared/lib/features"
import { ItemPicker } from "../../ItemPickers"
import { PlanningPreview, PreviewLink } from "../../PlanningPreview"
import { usePanel } from "./context"
import { cn } from "@kam/ui"

const box = cn(
    "min-h-6.5 gap-0.5 rounded-[7px] border border-line bg-panel pr-0.5 pl-1.5 text-[13px] font-medium hover:bg-soft **:data-[look=pick]:min-h-6 **:data-[look=pick]:border-0 **:data-[look=pick]:py-0! [&_.preview-link.compact]:py-px!",
)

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
                <Fragment key={kind}>
                    <span>
                        {kind === "cycle" ? <RefreshCw /> : <Box />}
                        {title}
                    </span>
                    <div className={"flex min-w-0 items-center " + box} title={title}>
                        {kind === "cycle" ? <RefreshCw size={14} /> : <Box size={14} />}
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
                                <span className="truncate">{selected.name}</span>
                            </PreviewLink>
                        )}
                        {(!selected || canEdit) && (
                            <ItemPicker
                                name={kind}
                                title={title}
                                busy={busy}
                                disabled={!canEdit}
                                search={"Find " + kind}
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
                                {!selected && <span className="text-muted">{title}</span>}
                            </ItemPicker>
                        )}
                    </div>
                </Fragment>
            )
        })
}
