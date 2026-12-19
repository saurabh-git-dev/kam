import type { SaveFieldInput } from "@kam/api"
import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { useMutation, useQueryClient, type QueryKey } from "@tanstack/react-query"
import { useState } from "react"
import { projectsApi } from "../../../../shared/api/hooks/projects"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fieldKinds, type Field } from "../../../items/Fields"
import { More, PageOrCard } from "../../../settings/SettingsParts"
import { FieldForm, type FieldBody } from "./FieldForm"
import { RowActions } from "./RowActions"
import { itemCount, RowName } from "./RowName"
import { row } from "./styles"

type Step = { id?: string; body: Partial<SaveFieldInput> }

/** Saves a field as it is with the change. Choices stay out of the body, so they are left as they are. */
const keep = (field: Field, next: Partial<SaveFieldInput>): Step => ({
    id: field.id,
    body: {
        name: field.name,
        hint: field.hint,
        position: field.position,
        archived: field.archived,
        ...next,
    },
})

const about = (field: Field) => fieldKinds[field.kind] + " · " + itemCount(field.used)

/** The fields a project adds to its work items: the ones in use, and the archived ones behind Advanced. */
export function FieldSettings({
    projectKey,
    boardKey,
    fields,
    canManage,
    page,
}: {
    projectKey: string
    boardKey: QueryKey
    fields: Field[]
    canManage: boolean
    page?: boolean
}) {
    const client = useQueryClient()
    const [editing, setEditing] = useState<{ field?: Field }>()
    const write = useMutation({
        mutationFn: async (steps: Step[]) => {
            // One after the other, as the order of the fields depends on it.
            for (const { id, body } of steps) {
                const input = body as SaveFieldInput
                await (id
                    ? projectsApi.updateField({ key: projectKey, id, body: input })
                    : projectsApi.addField({ key: projectKey, body: input }))
            }
        },
        // Also after a failure: the steps before it were saved.
        onSettled: () => client.invalidateQueries({ queryKey: boardKey }),
        onSuccess: () => setEditing(undefined),
    })
    const shown = fields.filter((field) => !field.archived)
    const archived = fields.filter((field) => field.archived)
    const start = (open: () => void) => {
        write.reset()
        open()
    }
    function reorder(from: number, to: number) {
        const order = [...shown]
        order.splice(to, 0, ...order.splice(from, 1))
        write.mutate(
            order.flatMap((field, position) =>
                field.position === position ? [] : [keep(field, { position })],
            ),
        )
    }
    const busy = write.isPending
    return (
        <>
            <PageOrCard
                page={page}
                title="Fields"
                about="Your own details on the work items of this project. They are never required."
                action={
                    canManage && (
                        <Button size="sm" onClick={() => start(() => setEditing({}))}>
                            <Plus /> New field
                        </Button>
                    )
                }
            >
                {!editing && <ErrorText error={write.error} />}
                {!shown.length && <p className="p-4 text-muted">No fields of your own yet.</p>}
                <ul>
                    {shown.map((field, i) => (
                        <li key={field.id} className={row}>
                            <RowName name={field.name} about={about(field)} />
                            {canManage && (
                                <RowActions
                                    name={field.name}
                                    actions={[
                                        {
                                            kind: "up",
                                            disabled: !i || busy,
                                            run: () => start(() => reorder(i, i - 1)),
                                        },
                                        {
                                            kind: "down",
                                            disabled: i === shown.length - 1 || busy,
                                            run: () => start(() => reorder(i, i + 1)),
                                        },
                                        {
                                            kind: "edit",
                                            disabled: busy,
                                            run: () => start(() => setEditing({ field })),
                                        },
                                        {
                                            kind: "archive",
                                            disabled: busy,
                                            run: () =>
                                                start(() =>
                                                    write.mutate([keep(field, { archived: true })]),
                                                ),
                                        },
                                    ]}
                                />
                            )}
                        </li>
                    ))}
                </ul>
            </PageOrCard>
            {archived.length > 0 && (
                <More className="mt-6" title={"Archived fields (" + archived.length + ")"}>
                    <p className="text-sm text-muted">
                        They are hidden, and items keep what was filled in.
                    </p>
                    <ul className="overflow-hidden rounded-xl border bg-panel">
                        {archived.map((field) => (
                            <li key={field.id} className={row}>
                                <RowName name={field.name} about={about(field)} />
                                {canManage && (
                                    <Button
                                        size="sm"
                                        variant="outline"
                                        disabled={busy}
                                        onClick={() =>
                                            start(() =>
                                                write.mutate([keep(field, { archived: false })]),
                                            )
                                        }
                                    >
                                        Restore
                                    </Button>
                                )}
                            </li>
                        ))}
                    </ul>
                </More>
            )}
            {editing && (
                <FieldForm
                    field={editing.field}
                    busy={busy}
                    error={write.error}
                    close={() => setEditing(undefined)}
                    save={(body: FieldBody) =>
                        write.mutate([editing.field ? keep(editing.field, body) : { body }])
                    }
                />
            )}
        </>
    )
}
