import type { Available, TaskSetting } from "@kam/api"
import { ArrowDown, ArrowUp, Trash2 } from "@kam/ui/icons"
import { IconAction, List, Row, RowText } from "../../SettingsParts"
import { EffortSelect, ModelSelect, ProviderMark } from "../../../../shared/components/ModelSelect"
import { level, saved, type Saved } from "./TaskModels"

/** The models of a task in the order Pilot tries them. */
export function TaskList({
    task,
    available,
    busy,
    onChange,
}: {
    task: TaskSetting
    available: Available[]
    busy: boolean
    onChange: (models: Saved[]) => void
}) {
    const list = saved(task.models)
    const change = (next: Saved[]) => onChange(next)
    const move = (from: number, to: number) => {
        const next = [...list]
        next.splice(to, 0, ...next.splice(from, 1))
        change(next)
    }
    const left = available.filter((one) => !list.some((has) => has.model === one.id))
    return (
        <>
            {task.models.length > 0 && (
                <List label={"Models for " + task.task}>
                    {task.models.map((one, i) => {
                        const model = available.find((m) => m.id === one.model)
                        const name = model
                            ? model.name || model.model
                            : "A model that cannot answer now"
                        return (
                            <Row key={one.model}>
                                <span className="w-4 text-muted">{i + 1}</span>
                                <RowText
                                    title={
                                        <span className="flex min-w-0 items-center gap-2">
                                            {model && <ProviderMark provider={model.provider} />}
                                            <span className="truncate">{name}</span>
                                        </span>
                                    }
                                    about={
                                        one.available ? undefined : "Off, or no account may use it."
                                    }
                                />
                                {model && (model.effortLevels?.length ?? 0) > 0 && (
                                    <EffortSelect
                                        label={"Effort for " + name}
                                        value={one.effort ?? ""}
                                        disabled={busy}
                                        levels={model.effortLevels ?? []}
                                        onChange={(effort) =>
                                            change(
                                                list.map((m, at) =>
                                                    at === i ? { ...m, effort: level(effort) } : m,
                                                ),
                                            )
                                        }
                                    />
                                )}
                                <IconAction
                                    label={"Move " + name + " up"}
                                    disabled={i === 0 || busy}
                                    onClick={() => move(i, i - 1)}
                                >
                                    <ArrowUp />
                                </IconAction>
                                <IconAction
                                    label={"Move " + name + " down"}
                                    disabled={i === list.length - 1 || busy}
                                    onClick={() => move(i, i + 1)}
                                >
                                    <ArrowDown />
                                </IconAction>
                                <IconAction
                                    label={"Remove " + name}
                                    disabled={busy}
                                    onClick={() => change(list.filter((_, at) => at !== i))}
                                >
                                    <Trash2 />
                                </IconAction>
                            </Row>
                        )
                    })}
                </List>
            )}
            {left.length > 0 && (
                <ModelSelect
                    label={"Add a model for " + task.task}
                    value=""
                    placeholder={list.length ? "Add a fallback model" : "Choose a model"}
                    disabled={busy}
                    models={left}
                    onChange={(id) => change([...list, { model: id }])}
                />
            )}
        </>
    )
}
