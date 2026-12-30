import { WorkflowIcon } from "@kam/ui/workflow"
import { cn } from "@kam/ui"
import type { State } from "./boardDisplay"

export const chipLook = cn(
    "inline-flex max-w-full items-center gap-1 rounded-md border border-line px-1.5 py-0.5 align-middle text-[11px] font-medium wrap-anywhere text-foreground [&_svg]:size-3",
)

export function Chip({ entry }: { entry: Pick<State, "color" | "icon" | "name"> }) {
    const color = entry.color || "#7893af"
    return (
        <span className={chipLook} style={{ borderColor: color + "55", background: color + "12" }}>
            <WorkflowIcon {...entry} />
            {entry.name}
        </span>
    )
}
