import { Box, ExternalLink, RefreshCw } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { AppLink } from "../../../../shared/components/AppLink"
import { referenceState, type Item, type RelatedItem, type State } from "../../boardDisplay"
import { PlanningPreview, type Cycle } from "../../PlanningPreview"
import { DetailChip, popupRow } from "./DetailChip"

export function RelatedRows({
    title,
    rows,
    states,
    projectKey,
    openItem,
}: {
    title: string
    rows: RelatedItem[]
    states: State[]
    projectKey: string
    openItem: (id: string) => void
}) {
    return (
        <>
            <strong>{title}</strong>
            {rows.map((row) => {
                const state = referenceState(row, states)
                return (
                    <button
                        type="button"
                        key={row.id}
                        className={popupRow}
                        onClick={() => openItem(row.id)}
                    >
                        <WorkflowIcon {...state} />
                        <span>
                            <small>
                                {row.projectKey ?? projectKey}-{row.number} · {state?.name}
                            </small>
                            {row.title}
                        </span>
                    </button>
                )
            })}
        </>
    )
}

export function PlanChip({
    plan,
    kind,
    items,
    states,
    projectKey,
}: {
    plan: Cycle | { id: string; name: string }
    kind: "module" | "cycle"
    items: Item[]
    states: State[]
    projectKey: string
}) {
    return (
        <DetailChip
            look="plain"
            label={(kind === "cycle" ? "Cycle" : "Module") + " · " + plan.name}
            icon={kind === "cycle" ? <RefreshCw size={12} /> : <Box size={12} />}
            value={plan.name}
        >
            <PlanningPreview plan={plan} items={items} states={states} projectKey={projectKey} />
            <AppLink
                className={popupRow + " text-primary-text"}
                href={"?section=" + kind + "s&" + kind + "=" + plan.id}
            >
                Open {kind} <ExternalLink size={13} />
            </AppLink>
        </DetailChip>
    )
}
