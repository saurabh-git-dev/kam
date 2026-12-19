import { useState } from "react"
import type { SaveRoleInputKindEnum } from "@kam/api"
import { Button, DialogDescription, DialogTitle, cn } from "@kam/ui"
import { removeRoleOptions, saveRoleOptions } from "../../../../shared/api/hooks/settings"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { can, covers, useMe } from "../../../../shared/lib/me"
import { fieldsOf, useChange, useChanges, type Role } from "../../hooks/useSettings"
import { kamPermissions, projectPermissions, turn, type Permission } from "./permissions"
import { productName } from "../../../../shared/lib/product"

const columns = cn("grid items-start gap-x-4 gap-y-3 md:grid-cols-2")

function describe(role: Role, strong: boolean) {
    if (role.fixed) return `This role is part of ${productName}. It can’t be changed or removed.`
    if (strong) return "This role allows things that you can’t do yourself, so you can’t change it."
    return "A change counts at once for everyone who has this role."
}

/** A role in a dialog: its name and the permissions it gives, in kam and in projects. */
export function EditRole({ role, onClose }: { role: Role; onClose: () => void }) {
    const me = useMe()
    const [permissions, setPermissions] = useState(role.permissions)
    const save = useChange(saveRoleOptions(), onClose)
    const remove = useChange(removeRoleOptions(), onClose)
    const change = useChanges([save, remove])
    const strong = !covers(me.data, role.permissions)
    const locked = role.fixed || strong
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
                        checked={permissions.includes("*") || permissions.includes(one.id)}
                        disabled={locked || !can(me.data, one.id)}
                        onChange={(event) =>
                            setPermissions(turn(permissions, one.id, event.target.checked))
                        }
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
        <form
            onSubmit={(event) => {
                const { name, about } = fieldsOf(event)
                change.run(save, {
                    name,
                    about,
                    kind: role.kind as SaveRoleInputKindEnum,
                    id: role.id,
                    permissions,
                })
            }}
        >
            <DialogTitle>
                {role.name || (role.kind === "instance" ? "Add a role" : "Add a project role")}
            </DialogTitle>
            <DialogDescription>{describe(role, strong)}</DialogDescription>
            {!locked && (
                <div className={columns}>
                    <label>
                        Name
                        <input
                            name="name"
                            maxLength={60}
                            defaultValue={role.name}
                            required
                            autoFocus={!role.id}
                        />
                    </label>
                    <label>
                        Note <span className="font-normal text-muted">(optional)</span>
                        <input name="about" maxLength={200} defaultValue={role.about} />
                    </label>
                </div>
            )}
            {role.kind === "instance" && (
                <fieldset>
                    <legend>In {productName}</legend>
                    {boxes(kamPermissions)}
                </fieldset>
            )}
            <fieldset>
                <legend>{role.kind === "instance" ? "In every project" : "In the project"}</legend>
                {role.kind === "instance" && (
                    <p className="text-muted">
                        Without these, people open only the projects they were added to.
                    </p>
                )}
                {boxes(projectPermissions)}
            </fieldset>
            <ErrorText error={change.error} />
            <footer>
                {role.id && !locked && (
                    <Button
                        type="button"
                        variant="destructive"
                        className="mr-auto"
                        disabled={change.isPending}
                        onClick={() =>
                            confirm(
                                {
                                    title: "Remove the role " + role.name + "?",
                                    action: "Remove",
                                    danger: true,
                                },
                                () => change.run(remove, { kind: role.kind, id: role.id }),
                            )
                        }
                    >
                        Remove
                    </Button>
                )}
                <Button type="button" variant="outline" onClick={onClose}>
                    {locked ? "Close" : "Cancel"}
                </Button>
                {!locked && (
                    <Button type="submit" disabled={change.isPending}>
                        {role.id ? "Save" : "Add role"}
                    </Button>
                )}
            </footer>
        </form>
    )
}
