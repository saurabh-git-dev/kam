import { Button, cn } from "@kam/ui"
import { CalendarDays, ChevronRight } from "@kam/ui/icons"
import { Faces } from "../../../../shared/components/People"
import { dayText } from "../../../../shared/lib/dates"
import type { Person } from "../../../items/boardDisplay"
import type { PlanRow, PlansState } from "../../hooks/usePlans"
import { PlanItems, type ItemsProps } from "./PlanItems"
import { count, timing, type Kind } from "./words"

const small = cn("text-xs text-muted")

/** One cycle or module: its name, dates and progress, and its items when it is open. */
export function PlanCard({
    row,
    kind,
    state,
    people,
    canEdit,
    ...rest
}: {
    row: PlanRow
    kind: Kind
    state: PlansState
    people: Person[]
    canEdit: boolean
} & Omit<ItemsProps, "plan" | "planned" | "kind" | "state" | "people" | "canEdit">) {
    const { plan, planned, done, started, total } = row
    const { tab, expanded } = state
    const percent = total ? Math.round((100 * done) / total) : 0
    const left = planned.filter(state.isOpen)
    const unfinished = kind === "cycle" && tab === "completed" ? left.length : 0
    const busy = people.filter((person) =>
        left.some((item) => item.assigneeIds.includes(person.id)),
    )
    return (
        <li
            className="overflow-hidden rounded-xl border border-line bg-panel p-0"
            aria-label={plan.name}
        >
            <button
                type="button"
                className="flex w-full items-center gap-3.5 px-4.5 py-3.5 text-left hover:bg-soft/45 max-[600px]:flex-wrap max-[600px]:gap-2.5 max-[600px]:p-3"
                aria-expanded={expanded(plan.id)}
                onClick={() => state.toggle(plan.id)}
            >
                <ChevronRight
                    size={16}
                    className={
                        "flex-none text-muted transition-[rotate] duration-150" +
                        (expanded(plan.id) ? " rotate-90" : "")
                    }
                />
                <span className="min-w-0 flex-1">
                    <strong className="block text-sm font-semibold">{plan.name}</strong>
                    <small className={small + " [&_svg]:inline [&_svg]:align-[-2px]"}>
                        {plan.startsOn && plan.endsOn && (
                            <>
                                <CalendarDays size={13} /> {dayText(plan.startsOn)} –{" "}
                                {dayText(plan.endsOn)} · {timing(plan, tab)} ·{" "}
                            </>
                        )}
                        {count(planned.length, "item")}
                    </small>
                </span>
                <Faces people={busy} />
                <span className="w-47.5 flex-none max-[600px]:w-full max-[600px]:pl-6.5">
                    <small className={small + " mb-1.5 flex justify-between"}>
                        {total ? done + " of " + total + " done" : "Nothing planned"}
                        <b className="text-foreground">{total > 0 && percent + "%"}</b>
                    </small>
                    <span
                        className="flex h-1.5 overflow-hidden rounded-[3px] bg-soft"
                        role="progressbar"
                        aria-label={plan.name + " progress"}
                        aria-valuenow={percent}
                        aria-valuemin={0}
                        aria-valuemax={100}
                    >
                        <i className="bg-green-500" style={{ width: percent + "%" }} />
                        <i
                            className="bg-amber-500"
                            style={{ width: (total ? (100 * started) / total : 0) + "%" }}
                        />
                    </span>
                </span>
            </button>
            {unfinished > 0 && (
                <div className="flex items-center justify-between gap-3 border-t border-line bg-amber-500/10 py-2 pr-4.5 pl-12 text-[13px] max-[600px]:px-3">
                    <span>{count(unfinished, "item")} not finished</span>
                    {canEdit && (
                        <Button
                            size="sm"
                            variant="outline"
                            onClick={() => state.open({ form: "move", plan })}
                        >
                            Move to another cycle
                        </Button>
                    )}
                </div>
            )}
            {expanded(plan.id) && (
                <PlanItems
                    plan={plan}
                    planned={planned}
                    kind={kind}
                    state={state}
                    people={people}
                    canEdit={canEdit}
                    {...rest}
                />
            )}
        </li>
    )
}
