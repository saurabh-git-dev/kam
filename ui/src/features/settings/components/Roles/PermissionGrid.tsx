import { cn } from "@kam/ui"
import { can, useMe } from "../../../../shared/lib/me"
import { productName } from "../../../../shared/lib/product"
import { kamPermissions, projectPermissions, turn, type Permission } from "./permissions"

export const columns = cn("grid items-start gap-x-4 gap-y-3 md:grid-cols-2")

/**
 * The permissions of a role, in kam and in projects: for an instance role or a machine account both lists, for a
 * project role only the second. Ticking one ticks what it needs; nobody ticks what they can't do themselves.
 */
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
                <label
                    key={one.id}
                    className="flex items-start gap-2.5 font-medium has-disabled:opacity-65"
                >
                    <input
                        type="checkbox"
                        className="m-0 mt-0.75 w-auto"
                        checked={value.includes("*") || value.includes(one.id)}
                        disabled={locked || !can(me.data, one.id)}
                        onChange={(event) => onChange(turn(value, one.id, event.target.checked))}
                    />
                    <span>
                        {one.name}
                        <small className="block">{one.about}</small>
                    </span>
                </label>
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
                {!project && <p className="text-muted">{everyProject}</p>}
                {boxes(projectPermissions)}
            </fieldset>
        </>
    )
}
