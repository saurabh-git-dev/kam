import type { Available, ChosenModel, ChosenModelInput, TaskSetting } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { saveTaskModelsOptions, taskModelsOptions } from "../../../../shared/api/hooks/pilot"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Listed } from "../../SettingsParts"
import { usePilotSettingsSave } from "../../hooks/usePilotSettingsSave"
import { Picker } from "./Picker"
import { nameOf } from "./providers"
import { TaskList } from "./TaskList"

const about = {
    chat: {
        title: "Chats",
        text: "The model a new chat starts with. People can choose another one in the chat. Answers in comments use it too.",
    },
    summary: {
        title: "Summaries",
        text: "Summaries of work items and projects. Pilot asks the first model, and the next when one cannot answer.",
    },
    general: {
        title: "Other questions",
        text: "Short questions, such as /pilot ask in Slack. Pilot asks the first model, and the next when one cannot answer.",
    },
}

export type Saved = ChosenModelInput

/** A model as it is chosen from: its name and provider. */
export const modelLabel = (one: Available) => (one.name || one.model) + " · " + nameOf(one.provider)

/** An effort level from a picker, where the empty one is the model's default. */
export const level = (value: string) => (value || undefined) as Saved["effort"]

/** The levels a model has, with "Default" first. */
export const effortItems = (one?: Available) => [
    { value: "", label: "Default effort" },
    ...(one?.effortLevels ?? []).map((each) => ({ value: each, label: each })),
]

export const saved = (models: ChosenModel[]): Saved[] =>
    models.map(({ model, effort }) => ({ model, effort: effort || undefined }))

export function TaskModels() {
    const tasks = useQuery(taskModelsOptions())
    return (
        <Listed list={tasks}>
            {(d) =>
                d.available.length === 0 ? (
                    <p className="text-muted">
                        No model can answer yet. A model needs to be on in a provider's models
                        registry, and an account that is on needs to be allowed to use it.{" "}
                        <AppLink className="text-accent" href="/settings/integrations">
                            Open Integrations →
                        </AppLink>
                    </p>
                ) : (
                    <div className="grid gap-8 text-sm">
                        {d.tasks.map((task) => (
                            <Task key={task.task} task={task} available={d.available} />
                        ))}
                    </div>
                )
            }
        </Listed>
    )
}

function Task({ task, available }: { task: TaskSetting; available: Available[] }) {
    const save = usePilotSettingsSave(saveTaskModelsOptions(task.task))
    const set = (models: Saved[]) => save.mutate({ models })
    const { title, text } = about[task.task]
    return (
        <section aria-labelledby={"task-" + task.task} className="grid gap-2">
            <h3 id={"task-" + task.task} className="font-semibold">
                {title}
            </h3>
            <p className="text-muted">{text}</p>
            {task.task === "chat" ? (
                <ChatModel task={task} available={available} busy={save.isPending} onChange={set} />
            ) : (
                <TaskList task={task} available={available} busy={save.isPending} onChange={set} />
            )}
            {task.uses.length === 0 && (
                <p role="status" className="text-destructive">
                    No model can answer these now: they get “No model is available right now.”
                </p>
            )}
            <ErrorText error={save.error} />
        </section>
    )
}

function ChatModel({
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
    const chosen = task.models[0]
    const model = available.find((one) => one.id === chosen?.model)
    return (
        <div className="flex flex-wrap items-center gap-2">
            <Picker
                label="Model for chats"
                value={model ? model.id : ""}
                placeholder="Choose a model"
                disabled={busy}
                items={available.map((one) => ({ value: one.id, label: modelLabel(one) }))}
                onChange={(id) => onChange([{ model: id }])}
            />
            {model && (model.effortLevels?.length ?? 0) > 0 && (
                <Picker
                    label="Effort for chats"
                    value={chosen.effort}
                    disabled={busy}
                    items={effortItems(model)}
                    onChange={(effort) => onChange([{ model: model.id, effort: level(effort) }])}
                />
            )}
            {chosen && !model && (
                <span className="text-muted">The chosen model cannot answer now.</span>
            )}
        </div>
    )
}
