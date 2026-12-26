import { ItemPicker } from "../../../items/components/Pickers/ItemPicker"

type Role = { id: string; name: string }

/** What someone may do in the project: on a member's row, or as a field of the Add member dialog. */
export function RolePicker({
    title,
    roles,
    value,
    onChoose,
    busy,
    fieldId,
}: {
    title: string
    roles: Role[]
    value: string
    onChoose: (role: string) => void
    busy: boolean
    fieldId?: string
}) {
    const chosen = roles.find((one) => one.id === value)
    return (
        <ItemPicker
            title={title}
            name="role"
            fieldId={fieldId}
            narrow={!fieldId}
            options={roles.map((one) => ({
                id: one.id,
                text: one.name,
                selected: one.id === value,
            }))}
            onChoose={onChoose}
            busy={busy}
            disabled={busy}
        >
            <span className={chosen ? "truncate" : "text-muted"}>{chosen?.name ?? "Role"}</span>
        </ItemPicker>
    )
}
