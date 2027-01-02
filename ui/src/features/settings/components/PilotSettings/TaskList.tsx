import type { Available, TaskSetting } from "@kam/api"
import { ArrowDown, ArrowUp, Trash2 } from "@kam/ui/icons"
import { IconAction, List, Row, RowText } from "../../SettingsParts"
import { ModelEffortPicker } from "../../../../shared/components/ModelEffortPicker"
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
                                <span className="w-4 text-ink-faint">{i + 1}</span>
                                <RowText
                                    title={
                                        model ? (
                                            <ModelEffortPicker
                                                label={"Model " + (i + 1) + " for " + task.task}
                                                models={[model, ...left]}
                                                value={{
                                                    model: model.id,
                                                    effort: one.effort ?? "",
                                                }}
                                                disabled={busy}
                                                onChange={(next) =>
                                                    change(
                                                        list.map((m, at) =>
                                                            at === i
                                                                ? {
                                                                      model: next.model,
                                                                      effort: level(next.effort),
                                                                  }
                                                                : m,
                                                        ),
                                                    )
                                                }
                                            />
                                        ) : (
                                            name
                                        )
                                    }
                                    about={
                                        one.available ? undefined : "Off, or no account may use it."
                                    }
                                />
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
                <ModelEffortPicker
                    label={"Add a model for " + task.task}
                    value={null}
                    placeholder={list.length ? "Add a fallback model" : "Choose a model"}
                    disabled={busy}
                    models={left}
                    onChange={(next) =>
                        change([...list, { model: next.model, effort: level(next.effort) }])
                    }
                />
            )}
        </>
    )
}
