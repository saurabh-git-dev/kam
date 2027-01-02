import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { TopBarSlot } from "../../../../shared/components/TopBarSlot"
import type { Item, Person, State } from "../../../items/boardDisplay"
import { usePlans } from "../../hooks/usePlans"
import { PlanCard } from "./PlanCard"
import { PlanDialog } from "./PlanDialog"
import { tabNames, words, type Kind, type Plan } from "./words"

export function Plans({
    kind,
    plans,
    items,
    states,
    people,
    workspace,
    projectKey,
    canEdit,
    openItem,
}: {
    kind: Kind
    plans: Plan[]
    items: Item[]
    states: State[]
    people: Person[]
    workspace: string
    projectKey: string
    canEdit: boolean
    openItem: (id: string) => void
}) {
    const { title, about, Icon, tabs, empty } = words[kind]
    const state = usePlans({ kind, plans, items, states, workspace, projectKey })
    const { tab, shown } = state
    return (
        <section aria-label={title} className="grid gap-4">
            <header className="flex items-start justify-between gap-4">
                <div>
                    <h2 className="flex items-center gap-3 text-xl font-semibold tracking-tight">
                        <Icon />
                        {title}
                    </h2>
                    <p className="text-xs text-ink-faint">{about}</p>
                </div>
                {canEdit && (
                    <TopBarSlot place="page-primary">
                        <Button size="sm" onClick={() => state.open({ form: "edit" })}>
                            <Plus /> New {kind}
                        </Button>
                    </TopBarSlot>
                )}
            </header>
            <div
                className="flex gap-1 border-b border-line"
                role="group"
                aria-label={"Show " + title.toLowerCase()}
            >
                {tabs.map((name) => (
                    <button
                        type="button"
                        key={name}
                        className="-mb-px border-b-2 border-transparent px-3 py-2 text-[13px] font-medium text-ink-faint hover:text-ink aria-pressed:border-primary aria-pressed:text-ink"
                        aria-pressed={tab === name}
                        onClick={() => state.setTab(name)}
                    >
                        {tabNames[name]}{" "}
                        <span className="ml-1 rounded-[9px] bg-hover px-1.5 py-px text-[11px]">
                            {state.rows.filter((one) => one.tab === name).length}
                        </span>
                    </button>
                ))}
            </div>
            {!state.dialog && <ErrorText error={state.write.error} />}
            {!shown.length && (
                <div className="grid justify-items-center gap-2 rounded-xl border border-dashed border-line px-4 py-12 text-ink-faint">
                    <Icon size={22} />
                    <p>{empty[tab]}</p>
                </div>
            )}
            <ul className="grid gap-3">
                {shown.map((row) => (
                    <PlanCard
                        key={row.plan.id}
                        row={row}
                        kind={kind}
                        state={state}
                        states={states}
                        people={people}
                        projectKey={projectKey}
                        canEdit={canEdit}
                        openItem={openItem}
                    />
                ))}
            </ul>
            <PlanDialog
                kind={kind}
                state={state}
                plans={plans}
                items={items}
                projectKey={projectKey}
            />
        </section>
    )
}
