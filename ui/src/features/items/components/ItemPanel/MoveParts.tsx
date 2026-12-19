import type { MoveChoice } from "@kam/api"
import { Switch } from "@kam/ui"
import { Box, CircleDot, FolderKanban, Plus, RefreshCw, Tag, UserRound } from "@kam/ui/icons"
import { Faces } from "../../../../shared/components/People"
import type { MoveItem } from "../../hooks/useMoveItem"
import { ItemPicker, StatusPicker, labelOption, personOption } from "../../ItemPickers"
import { Chip } from "../../WorkUI"

const toggle = (list: string[], id: string) =>
    list.includes(id) ? list.filter((one) => one !== id) : [...list, id]

/** The target project, as the open item's pickers choose a value. A row of the grid that MoveDialog lays out. */
export function ProjectChoice({ move }: { move: MoveItem }) {
    const chosen = move.projects.find((project) => project.key === move.target)
    return (
        <>
            <span>
                <FolderKanban />
                Project
            </span>
            <ItemPicker
                name="project"
                title="Project"
                search="Find projects"
                busy={move.loading}
                disabled={move.projects.length === 0}
                options={move.projects.map((project) => ({
                    id: project.key,
                    text: project.name + " " + project.key,
                    selected: project.key === move.target,
                    display: (
                        <>
                            {project.name}
                            <span className="text-xs text-muted">{project.key}</span>
                        </>
                    ),
                }))}
                onChoose={move.choose}
            >
                {chosen ? chosen.name : "Choose a project"}
            </ItemPicker>
        </>
    )
}

/** What the item takes in the target: status, labels, assignees, cycle and module, rows of the same grid as in the open item. */
export function TargetChoices({ move }: { move: MoveItem }) {
    const { shown, picks, change } = move
    if (!shown) return null
    const states = shown.states.map((state) => ({ ...state, stateGroup: state.detail }))
    const labels = shown.labels.filter((label) => picks.labelIds.includes(label.id))
    const people = shown.people.map((person) => ({ ...person, email: person.detail ?? "" }))
    const assigned = people.filter((person) => picks.assigneeIds.includes(person.id))
    return (
        <>
            <span>
                <CircleDot />
                Status
            </span>
            <StatusPicker
                states={states}
                selected={states.find((state) => state.id === picks.stateId)}
                onChoose={(stateId) => change({ stateId })}
                disabled={false}
                busy={false}
            />
            <span>
                <Tag />
                Labels
            </span>
            <ItemPicker
                name="label"
                title="Labels"
                multiple
                search="Find labels"
                busy={false}
                disabled={shown.labels.length === 0}
                options={shown.labels.map((label) =>
                    labelOption(label, picks.labelIds.includes(label.id)),
                )}
                onChoose={(id) => change({ labelIds: toggle(picks.labelIds, id) })}
            >
                {labels.map((label) => (
                    <Chip key={label.id} entry={label} />
                ))}
                {!labels.length && "Add labels"}
                <Plus size={15} />
            </ItemPicker>
            <span>
                <UserRound />
                Assignees
            </span>
            <ItemPicker
                name="assignee"
                title="Assignees"
                multiple
                search="Find people"
                busy={false}
                disabled={false}
                options={people.map((person) =>
                    personOption(person, picks.assigneeIds.includes(person.id)),
                )}
                onChoose={(id) => change({ assigneeIds: toggle(picks.assigneeIds, id) })}
            >
                {assigned.length ? <Faces people={assigned} /> : "Unassigned"}
                <Plus size={15} />
            </ItemPicker>
            <Plan
                kind="cycle"
                choices={shown.cycles}
                value={picks.cycleId}
                onChoose={(cycleId) => change({ cycleId })}
            />
            <Plan
                kind="module"
                choices={shown.modules}
                value={picks.moduleId}
                onChoose={(moduleId) => change({ moduleId })}
            />
        </>
    )
}

/** A cycle or module of the target, or none, picked as in the open item. */
function Plan({
    kind,
    choices,
    value,
    onChoose,
}: {
    kind: "cycle" | "module"
    choices: MoveChoice[]
    value: string
    onChoose: (id: string) => void
}) {
    if (choices.length === 0) return null
    const title = kind === "cycle" ? "Cycle" : "Module"
    return (
        <>
            <span>
                {kind === "cycle" ? <RefreshCw /> : <Box />}
                {title}
            </span>
            <ItemPicker
                name={kind}
                title={title}
                search={"Find " + kind}
                busy={false}
                disabled={false}
                options={[
                    { id: "", text: "Unassigned", selected: !value },
                    ...choices.map((choice) => ({
                        id: choice.id,
                        text: choice.name,
                        selected: value === choice.id,
                    })),
                ]}
                onChoose={onChoose}
            >
                {choices.find((choice) => choice.id === value)?.name ?? "Unassigned"}
            </ItemPicker>
        </>
    )
}

/** An option of the move with what it does, and its switch. */
export function Option({
    name,
    about,
    checked,
    onChange,
}: {
    name: string
    about: string
    checked: boolean
    onChange: (checked: boolean) => void
}) {
    return (
        <label className="flex items-start gap-4 text-sm">
            <span className="min-w-0 grow">
                {name}
                <small className="mt-0.5 block text-xs font-normal text-muted">{about}</small>
            </span>
            <Switch checked={checked} onCheckedChange={onChange} />
        </label>
    )
}

/** What does not carry over to the target, and who stops following the item there. */
export function Left({
    dropped,
    unwatched,
    project,
}: {
    dropped: string[]
    unwatched: string[]
    project: string
}) {
    if (dropped.length === 0 && unwatched.length === 0) return null
    return (
        <div className="grid gap-1 rounded-lg bg-canvas px-3 py-2 text-xs text-muted">
            {dropped.length > 0 && (
                <p>
                    Not in {project}, so left behind: {dropped.join(", ")}.
                </p>
            )}
            {unwatched.length > 0 && (
                <p>
                    Can't see {project}, so they stop following it: {unwatched.join(", ")}.
                </p>
            )}
        </div>
    )
}
