import type { Webhook, WebhookSecret } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import type { UseMutationOptions } from "@tanstack/react-query"
import { listProjectsOptions } from "../../../../shared/api/hooks/projects"
import { webhookKeys } from "../../../../shared/api/hooks/webhooks"
import { useAction } from "../../../../shared/api/useAction"
import { CopyField, Given, SwitchRow } from "../Kit/Inputs"
import { CheckboxField } from "@kam/ui"
import { productName } from "../../../../shared/lib/product"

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

export const useSave = <T, V>(options: UseMutationOptions<T, Error, V>) =>
    useAction(options, [webhookKeys.all])

export type Choices = Pick<Webhook, "events" | "texts" | "allProjects" | "projects">

const toggle = <T,>(list: T[], one: T, on: boolean) =>
    on ? [...list, one] : list.filter((has) => has !== one)

export function Fields({
    value,
    change,
}: {
    value: Choices
    change: (next: Partial<Choices>) => void
}) {
    const projects = useQuery(listProjectsOptions())
    // Archived projects send nothing, so they are left out, except one the webhook already has.
    const shown = (projects.data ?? []).filter(
        (project) => !project.archivedAt || value.projects.includes(project.key),
    )
    const twice = (name: string) => shown.filter((project) => project.name === name).length > 1
    return (
        <>
            <fieldset>
                <legend>Call it when</legend>
                <div className="grid gap-2">
                    {(Object.keys(events) as Event[]).map((id) => (
                        <CheckboxField
                            key={id}
                            label={events[id]}
                            className="font-normal"
                            checked={value.events.includes(id)}
                            onCheckedChange={(checked) =>
                                change({ events: toggle(value.events, id, checked) })
                            }
                        />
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
                    <CheckboxField
                        label="Every project that I can open, also new ones"
                        className="font-normal"
                        checked={value.allProjects}
                        onCheckedChange={(checked) => change({ allProjects: checked })}
                    />
                    {!value.allProjects &&
                        shown.map((project) => (
                            <CheckboxField
                                key={project.key}
                                label={
                                    project.name +
                                    (twice(project.name) ? " (" + project.key + ")" : "") +
                                    (project.archivedAt ? ", archived" : "")
                                }
                                className="font-normal"
                                checked={value.projects.includes(project.key)}
                                onCheckedChange={(checked) =>
                                    change({
                                        projects: toggle(value.projects, project.key, checked),
                                    })
                                }
                            />
                        ))}
                </div>
            </fieldset>
        </>
    )
}

export function Secret({ secret }: { secret: string }) {
    return (
        <Given>
            <CopyField label="Signing secret" hidden value={secret} />
            <p>{productName} shows this only now. Put it where the receiver keeps its secrets.</p>
        </Given>
    )
}
