import { Button } from "@kam/ui"
import { Lock } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useState } from "react"
import { copy } from "../../../../shared/lib/copy"
import { RelationIcon } from "../../RelationIcon"
import { DetailChip } from "./DetailChip"

export type RestrictedRef = {
    itemId: string
    displayKey: string
    // The other item's status is all that is known of it, never its title.
    state: string
    icon: string
    color: string
    direction: "Parent" | "Sub-item" | "Blocks" | "Blocked by"
}

/** A linked item in a project the person can't open: its key and status, and how to ask for access. */
export function RestrictedLink({
    entry,
    itemKey,
    compact = false,
}: {
    entry: RestrictedRef
    itemKey: string
    compact?: boolean
}) {
    const [result, setResult] = useState("")
    const { direction, displayKey, state, icon, color } = entry
    const message =
        "Could you review my access to " + displayKey + "? It’s linked to " + itemKey + "."
    return (
        <DetailChip
            look={compact ? "plain" : "bordered"}
            label={
                direction +
                " · " +
                displayKey +
                " · Status: " +
                state +
                ". You can’t open this item."
            }
            icon={
                <>
                    {compact && <RelationIcon label={direction} />}
                    <WorkflowIcon icon={icon} color={color} />
                </>
            }
            value={
                <span className="inline-flex items-center gap-1">
                    {displayKey}
                    <Lock size={11} aria-hidden />
                </span>
            }
            className="text-muted"
        >
            <strong className="flex items-center gap-2">
                <RelationIcon label={direction} />
                {direction} · {displayKey}
            </strong>
            <p className="flex items-center gap-1 text-sm">
                <WorkflowIcon icon={icon} color={color} />
                {state}
            </p>
            <p className="text-xs text-muted">
                This item belongs to a restricted project. Ask a project admin for access.
            </p>
            <Button
                variant="outline"
                size="sm"
                className="w-fit"
                onClick={async () => {
                    try {
                        await copy(message)
                        setResult("Request copied")
                    } catch {
                        // The browser refused: the request is shown so it can be copied by hand.
                        setResult(message)
                    }
                }}
            >
                Copy access request
            </Button>
            {result && (
                <p role="status" className="text-xs select-text">
                    {result}
                </p>
            )}
        </DetailChip>
    )
}
