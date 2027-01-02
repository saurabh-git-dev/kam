import { useState } from "react"
import type { SaveRoleInputKindEnum } from "@kam/api"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { removeRoleOptions, saveRoleOptions } from "../../../../shared/api/hooks/settings"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { covers, useMe } from "../../../../shared/lib/me"
import { fieldsOf } from "../../fieldsOf"
import { useSettingsChange, useChangeGroup } from "../../hooks/useSettingsChange"
import { type Role } from "../../hooks/useRoles"
import { columns, PermissionGrid } from "./PermissionGrid"
import { productName } from "../../../../shared/lib/product"

function describe(role: Role, strong: boolean) {
    if (role.fixed) return `This role is part of ${productName}. It can’t be changed or removed.`
    if (strong) return "This role allows things that you can’t do yourself, so you can’t change it."
    return "A change counts at once for everyone who has this role."
}

export function EditRole({ role, onClose }: { role: Role; onClose: () => void }) {
    const me = useMe()
    const [permissions, setPermissions] = useState(role.permissions)
    const save = useSettingsChange(saveRoleOptions(), onClose)
    const remove = useSettingsChange(removeRoleOptions(), onClose)
    const change = useChangeGroup([save, remove])
    const strong = !covers(me.data, role.permissions)
    const locked = role.fixed || strong
    return (
        <form
            className="contents"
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
            <DialogHeader>
                <DialogTitle>
                    {role.name || (role.kind === "instance" ? "Add a role" : "Add a project role")}
                </DialogTitle>
                <DialogDescription>{describe(role, strong)}</DialogDescription>
            </DialogHeader>
            <DialogBody className="gap-3">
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
                            Note <span className="font-normal text-ink-faint">(optional)</span>
                            <input name="about" maxLength={200} defaultValue={role.about} />
                        </label>
                    </div>
                )}
                <PermissionGrid
                    value={permissions}
                    onChange={setPermissions}
                    locked={locked}
                    project={role.kind !== "instance"}
                    everyProject="Without these, people open only the projects they were added to."
                />
                <ErrorText error={change.error} />
            </DialogBody>
            <DialogFooter>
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
            </DialogFooter>
        </form>
    )
}
