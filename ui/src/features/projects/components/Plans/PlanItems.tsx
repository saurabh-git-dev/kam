import { Button } from "@kam/ui"
import { Pencil, Plus, Trash2, X } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { Faces } from "../../../../shared/components/People"
import type { Item, Person, State } from "../../../items/boardDisplay"
import { Priority } from "../../../items/Priority"
import type { PlansState } from "../../hooks/usePlans"
import type { Kind, Plan } from "./words"

export type ItemsProps = {
    plan: Plan
    planned: Item[]
    kind: Kind
    state: PlansState
    states: State[]
    people: Person[]
    projectKey: string
    canEdit: boolean
    openItem: (id: string) => void
}

export function PlanItems({
    plan,
    planned,
    kind,
    state,
    states,
    people,
    projectKey,
    canEdit,
    openItem,
}: ItemsProps) {
    return (
        <div className="grid gap-4 border-t border-line px-4.5 py-4 max-[600px]:px-3">
            {states.map((status) => {
                const inState = planned.filter((item) => item.stateId === status.id)
                if (!inState.length) return null
                return (
                    <section key={status.id} aria-label={status.name}>
                        <h3 className="mb-1 flex items-center gap-1.75 text-xs font-semibold">
                            <WorkflowIcon {...status} /> {status.name}{" "}
                            <small className="text-xs text-ink-faint">{inState.length}</small>
                        </h3>
                        <ul>
                            {inState.map((item) => (
                                <li
                                    key={item.id}
                                    className="flex min-h-9 items-center gap-2.5 rounded-md pl-5.5 hover:bg-hover/45 max-[600px]:pl-0"
                                >
                                    <button
                                        type="button"
                                        className="flex min-w-0 flex-1 items-baseline gap-2.5 py-1.5 text-left text-[13px] hover:[&>span]:underline"
                                        onClick={() => openItem(item.id)}
                                    >
                                        <small className="min-w-13 flex-none text-xs text-ink-faint">
                                            {projectKey}-{item.number}
                                        </small>
                                        <WorkflowIcon
                                            icon={status.icon}
                                            color={status.color}
                                            size={14}
                                            className="flex-none self-center"
                                        />
                                        <span>{item.title}</span>
                                    </button>
                                    {item.archivedAt && (
                                        <small className="text-xs text-ink-faint">Archived</small>
                                    )}
                                    {item.priority !== "none" && (
                                        <Priority value={item.priority} compact />
                                    )}
                                    <Faces
                                        people={people.filter((person) =>
                                            item.assigneeIds.includes(person.id),
                                        )}
                                    />
                                    {canEdit && (
                                        <Button
                                            variant="ghost"
                                            size="icon-sm"
                                            title={"Remove from " + kind}
                                            aria-label={"Remove " + item.title + " from " + kind}
                                            disabled={state.write.isPending}
                                            onClick={() => state.remove(plan, item)}
                                        >
                                            <X size={14} />
                                        </Button>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </section>
                )
            })}
            {!planned.length && <p className="text-ink-faint">No work items here yet.</p>}
            {canEdit && (
                <footer className="flex flex-wrap gap-2">
                    <Button
                        size="sm"
                        variant="outline"
                        onClick={() => state.open({ form: "add", plan })}
                    >
                        <Plus /> Add items
                    </Button>
                    <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => state.open({ form: "edit", plan })}
                    >
                        <Pencil /> Edit {kind}
                    </Button>
                    <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => state.open({ form: "delete", plan })}
                    >
                        <Trash2 /> Delete {kind}
                    </Button>
                </footer>
            )}
        </div>
    )
}
