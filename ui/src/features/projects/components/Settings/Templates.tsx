import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { useState } from "react"
import { confirm } from "../../../../shared/lib/confirm"
import { EmptyNote, List, Row, RowText, Section } from "../../../settings/SettingsParts"
import type { Template, TemplateChange } from "../../Templates"
import { RowActions } from "../Workflow/RowActions"
import { TemplateForm, type TemplateLabel } from "./TemplateForm"

export function Templates({
    templates,
    labels,
    pending,
    save,
}: {
    templates: Template[]
    labels: TemplateLabel[]
    pending: boolean
    save: (change: TemplateChange, onSuccess?: () => void) => void
}) {
    // undefined: no dialog; null: a new template.
    const [editing, setEditing] = useState<Template | null>()
    const remove = (template: Template) =>
        confirm(
            { title: "Remove the template " + template.name + "?", action: "Remove", danger: true },
            () => save({ id: template.id }),
        )
    return (
        <Section
            title="Templates"
            about="Work items that start with a title, a text and labels."
            action={
                <Button variant="secondary" onClick={() => setEditing(null)}>
                    <Plus /> New template
                </Button>
            }
        >
            {templates.length ? (
                <List label="Templates">
                    {templates.map((template) => (
                        <Row key={template.id}>
                            <RowText title={template.name} about={template.title || undefined} />
                            <RowActions
                                name={template.name}
                                actions={[
                                    {
                                        kind: "edit",
                                        disabled: pending,
                                        run: () => setEditing(template),
                                    },
                                    {
                                        kind: "delete",
                                        disabled: pending,
                                        run: () => remove(template),
                                    },
                                ]}
                            />
                        </Row>
                    ))}
                </List>
            ) : (
                <EmptyNote>
                    <p>No templates yet.</p>
                </EmptyNote>
            )}
            {editing !== undefined && (
                <TemplateForm
                    key={editing?.id ?? "new"}
                    template={editing ?? undefined}
                    labels={labels}
                    pending={pending}
                    save={save}
                    close={() => setEditing(undefined)}
                />
            )}
        </Section>
    )
}
