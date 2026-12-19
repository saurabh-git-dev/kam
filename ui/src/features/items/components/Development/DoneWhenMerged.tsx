import type { ItemMergeRuleRow } from "@kam/api"
import { Switch } from "@kam/ui"
import { completeWhenMergedOptions } from "../../../../shared/api/hooks/codehosts"
import { itemAt } from "../../../../shared/api/hooks/items"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { hostSection, type LinksProps } from "./HostLinks"
import { developmentKey, useDevelopment } from "./useDevelopment"

/** What the switch says: what it does when off, who switched it on, or why it does nothing. */
function ruleText(rule: ItemMergeRuleRow | null | undefined, canEdit: boolean) {
    if (!rule)
        return "When the last open pull request of this item is merged. Closing one without merging changes nothing."
    if (rule.works)
        return "Switched on by " + rule.name + ". While other work blocks this item, it stays open."
    const takeOver = canEdit ? " Switch it off and on to take it over." : ""
    return (
        rule.name +
        " switched this on but can't change this item any more, so nothing happens." +
        takeOver
    )
}

/** Off at first. It is only shown next to a pull request, or while it is on. */
export function DoneWhenMerged({ itemURL, canEdit }: LinksProps) {
    const { data } = useDevelopment(itemURL)
    const rule = data?.doneWhenMerged
    const write = useAction(completeWhenMergedOptions(itemAt(itemURL)), [developmentKey(itemURL)])
    const pulls = data?.links.some((link) => link.kind === "pull_request")
    if (!rule && !(pulls && canEdit)) return null
    return (
        <section aria-label="Done when merged" className={hostSection}>
            <label className="flex items-start gap-4 text-sm">
                <span className="min-w-0 grow">
                    Mark as done when merged
                    <small className="mt-1 block text-xs font-normal text-muted">
                        {ruleText(rule, canEdit)}
                    </small>
                </span>
                <Switch
                    checked={write.isPending ? write.variables : !!rule}
                    disabled={!canEdit || write.isPending}
                    onCheckedChange={(on) => write.mutate(on)}
                />
            </label>
            <ErrorText error={write.error} />
        </section>
    )
}
