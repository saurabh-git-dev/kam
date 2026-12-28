import type { Available, ChosenModel, ChosenModelInput, TaskSetting } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { saveTaskModelsOptions, taskModelsOptions } from "../../../../shared/api/hooks/pilot"
import { AppLink } from "../../../../shared/components/AppLink"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Listed } from "../../SettingsParts"
import { usePilotSettingsSave } from "../../hooks/usePilotSettingsSave"
import { ModelEffortPicker } from "../../../../shared/components/ModelEffortPicker"
import { TaskList } from "./TaskList"

const about = {
    chat: {
        title: "Chat",
        text: "The model a new chat starts with. People can choose another one in the chat. Answers in comments use it too.",
    },
    general: {
        title: "General: query models",
        text: "Everything else, such as questions from Slack. Pilot asks the first model, and the next when one cannot answer. Summaries always use the first.",
    },
    reasoning: {
        title: "General: reasoning models",
        text: "Lookups that need to think hard, in a sub session. Empty uses the query models.",
    },
}

export type Saved = ChosenModelInput

/** A model as it is chosen from: its name and provider. */
/** An effort level from a picker, where the empty one is the model's default. */
export const level = (value: string) => (value || undefined) as Saved["effort"]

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
            <ModelEffortPicker
                label="Model for chats"
                value={model ? { model: model.id, effort: chosen.effort ?? "" } : null}
                disabled={busy}
                models={available}
                onChange={(next) => onChange([{ model: next.model, effort: level(next.effort) }])}
            />
            {chosen && !model && (
                <span className="text-muted">The chosen model cannot answer now.</span>
            )}
        </div>
    )
}
