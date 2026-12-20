import type { ItemMergeRuleRow } from "@kam/api"
import { Button, Switch } from "@kam/ui"
import { completeWhenMergedOptions } from "../../../../shared/api/hooks/codehosts"
import { itemAt } from "../../../../shared/api/hooks/items"
import { setMemberOptions } from "../../../../shared/api/hooks/projects"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { hostSection, type LinksProps } from "./HostLinks"
import { developmentKey, useDevelopment } from "./useDevelopment"

/** What the switch says: what it does when off, who switched it on, or why it does nothing. */
function ruleText(rule: ItemMergeRuleRow | null | undefined) {
    if (!rule)
        return "When the last open pull request of this item is merged, the code host’s bot moves it to Done. Closing one without merging changes nothing."
    if (rule.works)
        return "Switched on by " + rule.name + ". While other work blocks this item, it stays open."
    if (rule.bot)
        return (
            "Switched on by " +
            rule.name +
            ", but " +
            rule.bot +
            " can’t change items in this project, so nothing happens. Add it to the project, with the Bot role."
        )
    return "Switched on by " + rule.name + ". It waits for a linked pull request."
}

/** Off at first. It is only shown next to a pull request, or while it is on. */
export function DoneWhenMerged({ itemURL, canEdit }: LinksProps) {
    const { data } = useDevelopment(itemURL)
    const rule = data?.doneWhenMerged
    const write = useAction(completeWhenMergedOptions(itemAt(itemURL)), [developmentKey(itemURL)])
    const add = useAction(setMemberOptions(itemAt(itemURL).key), [developmentKey(itemURL)])
    const pulls = data?.links.some((link) => link.kind === "pull_request")
    if (!rule && !(pulls && canEdit)) return null
    return (
        <section aria-label="Done when merged" className={hostSection}>
            <label className="flex items-start gap-4 text-sm">
                <span className="min-w-0 grow">
                    Mark as done when merged
                    <small className="mt-1 block text-xs font-normal text-muted">
                        {ruleText(rule)}
                    </small>
                </span>
                <Switch
                    checked={write.isPending ? write.variables : !!rule}
                    disabled={!canEdit || write.isPending}
                    onCheckedChange={(on) => write.mutate(on)}
                />
            </label>
            {rule?.bot && canEdit && (
                <Button
                    size="sm"
                    variant="outline"
                    className="mt-2"
                    disabled={add.isPending}
                    onClick={() => add.mutate({ email: rule.botEmail, role: "bot" })}
                >
                    Add {rule.bot} to the project
                </Button>
            )}
            <ErrorText error={write.error ?? add.error} />
        </section>
    )
}
