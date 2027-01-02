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
    main: {
        title: "Main models",
        text: "Every other question, such as those from Slack: they read it, answer simple ones, make every change and decide when to collect or ask the advisor. Pilot asks the first model, and the next when one cannot answer. Summaries always use the first.",
    },
    collector: {
        title: "Collector models",
        text: "Read-only helpers that the main model sends to gather work items, history, wiki pages and code, a few at once. They return facts with their sources and change nothing. Empty uses the main models.",
    },
    advisor: {
        title: "Advisor models",
        text: "Asked by the main model, without tools, for a plan or a judgement on a hard question. Empty means the main model decides alone.",
    },
}

/** Lists that may stay empty: another list or the main model stands in. */
export const optional = ["collector", "advisor"]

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
                    <p className="text-ink-faint">
                        No model can answer yet. A model needs to be on in a provider's models
                        registry, and an account that is on needs to be allowed to use it.{" "}
                        <AppLink className="text-primary-text" href="/settings/integrations">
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
            <p className="text-ink-faint">{text}</p>
            {task.task === "chat" ? (
                <ChatModel task={task} available={available} busy={save.isPending} onChange={set} />
            ) : (
                <TaskList task={task} available={available} busy={save.isPending} onChange={set} />
            )}
            {task.uses.length === 0 && !optional.includes(task.task) && (
                <p role="status" className="text-bad">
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
                <span className="text-ink-faint">The chosen model cannot answer now.</span>
            )}
        </div>
    )
}
