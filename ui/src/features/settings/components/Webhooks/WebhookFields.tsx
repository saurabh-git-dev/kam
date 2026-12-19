import type { Webhook, WebhookSecret } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import type { UseMutationOptions } from "@tanstack/react-query"
import { listProjectsOptions } from "../../../../shared/api/hooks/projects"
import { webhookKeys } from "../../../../shared/api/hooks/webhooks"
import { useAction } from "../../../../shared/api/useAction"
import { CopyField, Given, SwitchRow } from "../Kit/Inputs"
import { cn } from "@kam/ui"
import { productName } from "../../../../shared/lib/product"

// What adding and changing a webhook share: the events, the projects, the secret shown once, and how a change is saved.

export const events = {
    "item.created": "A work item is created",
    "item.changed": "A work item changes",
    "comment.created": "Someone comments",
} as const
type Event = keyof typeof events

export type Made = WebhookSecret

export const stopped = {
    gone: `The address said that it no longer exists (410), so ${productName} turned this off.`,
    failing: `Nothing arrived for three days, so ${productName} turned this off.`,
}

/** A change to webhooks, after which the lists are read again. */
export const useSave = <T, V>(options: UseMutationOptions<T, Error, V>) =>
    useAction(options, [webhookKeys.all])

export type Choices = Pick<Webhook, "events" | "texts" | "allProjects" | "projects">

const toggle = <T,>(list: T[], one: T, on: boolean) =>
    on ? [...list, one] : list.filter((has) => has !== one)

const box = cn("flex items-center gap-2 font-normal [&>input]:m-0 [&>input]:w-auto")

/** When a webhook is called, whether comments send their words, and for which projects. */
export function Fields({
    value,
    change,
}: {
    value: Choices
    change: (next: Partial<Choices>) => void
}) {
    const projects = useQuery(listProjectsOptions())
    return (
        <>
            <fieldset>
                <legend>Call it when</legend>
                <div className="grid gap-2">
                    {(Object.keys(events) as Event[]).map((id) => (
                        <label key={id} className={box}>
                            <input
                                type="checkbox"
                                checked={value.events.includes(id)}
                                onChange={(event) =>
                                    change({
                                        events: toggle(value.events, id, event.target.checked),
                                    })
                                }
                            />
                            {events[id]}
                        </label>
                    ))}
                </div>
            </fieldset>
            {value.events.includes("comment.created") && (
                <SwitchRow
                    name="Send the words of comments"
                    about={`Otherwise the message only says that there is a new comment. ${productName} removes passwords and keys that it recognizes.`}
                    checked={value.texts}
                    onChange={(texts) => change({ texts })}
                />
            )}
            <fieldset>
                <legend>Projects</legend>
                <div className="grid gap-2">
                    <label className={box}>
                        <input
                            type="checkbox"
                            checked={value.allProjects}
                            onChange={(event) => change({ allProjects: event.target.checked })}
                        />
                        Every project that I can open, also new ones
                    </label>
                    {!value.allProjects &&
                        projects.data?.map((project) => (
                            <label key={project.key} className={box}>
                                <input
                                    type="checkbox"
                                    checked={value.projects.includes(project.key)}
                                    onChange={(event) =>
                                        change({
                                            projects: toggle(
                                                value.projects,
                                                project.key,
                                                event.target.checked,
                                            ),
                                        })
                                    }
                                />
                                {project.name}
                            </label>
                        ))}
                </div>
            </fieldset>
        </>
    )
}

/** The signing secret, shown once after adding a webhook or making a new secret. */
export function Secret({ secret }: { secret: string }) {
    return (
        <Given>
            <CopyField label="Signing secret" hidden value={secret} />
            <p>{productName} shows this only now. Put it where the receiver keeps its secrets.</p>
        </Given>
    )
}
