import { CheckboxField, cn } from "@kam/ui"
import { can, useMe } from "../../../../shared/lib/me"
import { productName } from "../../../../shared/lib/product"
import { kamPermissions, projectPermissions, turn, type Permission } from "./permissions"

export const columns = cn("grid items-start gap-x-4 gap-y-3 md:grid-cols-2")

/** Ticking one ticks what it needs; nobody ticks what they can't do themselves. */
export function PermissionGrid({
    value,
    onChange,
    locked,
    project,
    everyProject,
}: {
    value: string[]
    onChange: (value: string[]) => void
    locked?: boolean
    project?: boolean
    everyProject: string
}) {
    const me = useMe()
    const boxes = (list: Permission[]) => (
        <div className={columns}>
            {list.map((one) => (
                <CheckboxField
                    key={one.id}
                    label={one.name}
                    hint={one.about}
                    checked={value.includes("*") || value.includes(one.id)}
                    disabled={locked || !can(me.data, one.id)}
                    onCheckedChange={(checked) => onChange(turn(value, one.id, checked))}
                />
            ))}
        </div>
    )
    return (
        <>
            {!project && (
                <fieldset>
                    <legend>In {productName}</legend>
                    {boxes(kamPermissions)}
                </fieldset>
            )}
            <fieldset>
                <legend>{project ? "In the project" : "In every project"}</legend>
                {!project && <p className="text-ink-faint">{everyProject}</p>}
                {boxes(projectPermissions)}
            </fieldset>
        </>
    )
}
