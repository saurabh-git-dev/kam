import { WorkflowIcon } from "@kam/ui/workflow"
import { dayText } from "../../../../../shared/lib/dates"
import type { ImportReview } from "../../../hooks/useImportReview"
import { Priority } from "../../../../items/Priority"
import { plural, type Member, type Preview, type State } from "../types"

/** The first items as they will be here, with what is chosen so far. */
export function Sample({
    preview,
    states,
    members,
    review,
}: {
    preview: Preview
    states: State[]
    members: Member[]
    review: ImportReview
}) {
    if (!preview.items.length) return null
    const stateOf = (name: string) => {
        const id = review.statuses[name] ?? preview.statuses.find((one) => one.name === name)?.state
        return states.find((state) => state.id === id)
    }
    const memberOf = (name: string) => {
        const found = preview.people.find((one) => one.name === name)?.member
        const id = name in review.people ? review.people[name] : found
        return members.find((member) => member.id === id)?.name
    }
    const made = [
        ["label", preview.labels],
        ["module", preview.modules],
        ["cycle", preview.cycles],
    ] as const
    return (
        <section aria-label="First items" className="grid gap-2">
            <h4 className="font-semibold">
                {preview.items.length === 1
                    ? "The first item, as it will be"
                    : "The first items, as they will be"}
            </h4>
            <ul className="divide-y divide-line rounded-xl border bg-panel">
                {preview.items.map((item) => {
                    const state = stateOf(item.status)
                    const people = item.people.map(memberOf).filter(Boolean)
                    return (
                        <li key={item.key} className="grid gap-1 px-4 py-2.5 text-sm">
                            <span className="font-medium wrap-anywhere">{item.title}</span>
                            {item.description && (
                                <span className="truncate text-ink-faint">{item.description}</span>
                            )}
                            <span className="flex flex-wrap items-center gap-x-3 gap-y-1 text-[13px] text-ink-faint">
                                <span className="inline-flex items-center gap-1.5">
                                    <WorkflowIcon {...state} />
                                    {state?.name}
                                </span>
                                {item.priority !== "none" && <Priority value={item.priority} />}
                                <span>{people.join(", ") || "Unassigned"}</span>
                                {item.startDate && <span>Starts {dayText(item.startDate)}</span>}
                                {item.dueDate && <span>Due {dayText(item.dueDate)}</span>}
                                {[item.module, item.cycle, ...item.labels]
                                    .filter(Boolean)
                                    .map((name, index) => (
                                        <span key={index}>{name}</span>
                                    ))}
                                {item.comments > 0 && (
                                    <span>{plural(item.comments, "comment")}</span>
                                )}
                            </span>
                        </li>
                    )
                })}
            </ul>
            {made.map(
                ([kind, names]) =>
                    names.length > 0 && (
                        <p key={kind} className="text-sm text-ink-faint">
                            Adds {plural(names.length, kind)}: {names.slice(0, 10).join(", ")}
                            {names.length > 10 && ` and ${names.length - 10} more`}
                        </p>
                    ),
            )}
        </section>
    )
}
