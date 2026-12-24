import type { Available, TaskSetting } from "@kam/api"
import { ArrowDown, ArrowUp, Trash2 } from "@kam/ui/icons"
import { IconAction, List, Row, RowText } from "../../SettingsParts"
import { Picker } from "./Picker"
import { effortItems, level, modelLabel, saved, type Saved } from "./TaskModels"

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
                        const name = model ? modelLabel(model) : "A model that cannot answer now"
                        return (
                            <Row key={one.model}>
                                <span className="w-4 text-muted">{i + 1}</span>
                                <RowText
                                    title={name}
                                    about={
                                        one.available ? undefined : "Off, or no account may use it."
                                    }
                                />
                                {model && (model.effortLevels?.length ?? 0) > 0 && (
                                    <Picker
                                        label={"Effort for " + name}
                                        value={one.effort}
                                        disabled={busy}
                                        items={effortItems(model)}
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
                <Picker
                    label={"Add a model for " + task.task}
                    value=""
                    placeholder={list.length ? "Add a fallback model" : "Choose a model"}
                    disabled={busy}
                    items={left.map((one) => ({ value: one.id, label: modelLabel(one) }))}
                    onChange={(id) => change([...list, { model: id }])}
                />
            )}
        </>
    )
}
