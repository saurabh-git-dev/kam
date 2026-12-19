import { ExternalLink, Plus } from "@kam/ui/icons"
import { ItemPicker, personOption } from "./ItemPickers"
import { choosing, fieldText, type Field, type Rows } from "./Fields"

/** What a field holds after a choice: one choice replaces the last, several add or take it away. */
function chosen(value: string[], id: string, several: boolean) {
    if (!several) return id ? [id] : []
    return value.includes(id) ? value.filter((one) => one !== id) : [...value, id]
}

/** The value of one field on a work item, as the picker, box or link that changes it. */
export function FieldInput({
    field,
    value,
    people,
    busy,
    canEdit,
    save,
}: Omit<Rows, "fields" | "values" | "save"> & {
    field: Field
    value: string[]
    save: (value: string[]) => void
}) {
    const text = fieldText(field, value, people)
    if (choosing(field) || field.kind === "person") {
        const several = field.kind === "choices"
        const list =
            field.kind === "person"
                ? people
                      .filter((one) => one.assignable || value.includes(one.id))
                      .map((one) => ({
                          id: one.id,
                          text: one.name || one.email,
                          display: personOption(one, false).display,
                      }))
                : field.options
                      .filter((one) => !one.archived || value.includes(one.id))
                      .map((one) => ({ id: one.id, text: one.name }))
        return (
            <ItemPicker
                name="field"
                title={field.name}
                busy={busy}
                disabled={!canEdit}
                multiple={several}
                search={list.length > 8 ? "Find" : undefined}
                options={[
                    ...(several ? [] : [{ id: "", text: "Empty", selected: !value.length }]),
                    ...list.map((one) => ({ ...one, selected: value.includes(one.id) })),
                ]}
                onChoose={(id) => save(chosen(value, id, several))}
            >
                <span className={"truncate " + (text ? "" : "text-muted")}>{text || "Empty"}</span>
                {several && canEdit && <Plus size={15} />}
            </ItemPicker>
        )
    }
    if (field.kind === "checkbox")
        return (
            <input
                type="checkbox"
                className="w-auto justify-self-start"
                aria-label={field.name}
                checked={!!value.length}
                disabled={busy || !canEdit}
                onChange={(event) => save(event.target.checked ? ["yes"] : [])}
            />
        )
    const now = value[0] ?? ""
    if (!canEdit && field.kind !== "link")
        return (
            <span className={"wrap-break-word " + (text ? "" : "text-muted")}>
                {text || "Empty"}
            </span>
        )
    const done = (input: HTMLInputElement) => {
        if (input.value.trim() !== now && input.reportValidity())
            save([input.value.trim()].filter(Boolean))
    }
    return (
        <span className="flex w-full min-w-0 items-center gap-1">
            {canEdit && (
                <input
                    key={now}
                    className="m-0 w-full min-w-0 border-transparent bg-transparent p-1 hover:border-input focus:border-input"
                    aria-label={field.name}
                    type={field.kind === "link" ? "url" : field.kind}
                    step={field.kind === "number" ? "any" : undefined}
                    maxLength={2000}
                    placeholder="Empty"
                    defaultValue={now}
                    disabled={busy}
                    onChange={(event) => {
                        if (field.kind === "date" && event.target.validity.valid) done(event.target)
                    }}
                    onBlur={(event) => done(event.target)}
                    onKeyDown={(event) => {
                        if (event.key === "Enter" && !event.nativeEvent.isComposing)
                            event.currentTarget.blur()
                        if (event.key === "Escape" && event.currentTarget.value !== now) {
                            // Only the typed text goes away, not the whole item.
                            event.stopPropagation()
                            event.currentTarget.value = now
                        }
                    }}
                />
            )}
            {field.kind === "link" &&
                (now ? (
                    <a
                        href={now}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="inline-flex min-w-0 items-center gap-1 text-accent"
                        aria-label={"Open " + field.name}
                    >
                        {!canEdit && <span className="truncate">{now}</span>}
                        <ExternalLink size={14} />
                    </a>
                ) : (
                    !canEdit && <span className="text-muted">Empty</span>
                ))}
        </span>
    )
}
