import type { MachinesRow } from "@kam/api"
import { productName } from "../../../../shared/lib/product"
import { CopyField, Given } from "../Kit/Inputs"
import { PermissionGrid } from "../Roles/PermissionGrid"
import { kamPermissions, projectPermissions } from "../Roles/permissions"

// The parts that adding and changing a machine account share.

export type Machine = MachinesRow

// The end is the first moment the key no longer works, so the last day is just before it.
export const lastDay = (machine: Machine) =>
    machine.expiresAt
        ? new Date(new Date(machine.expiresAt).getTime() - 1000).toISOString().slice(0, 10)
        : ""

export const expired = (machine: Machine) =>
    !!machine.expiresAt && new Date(machine.expiresAt) < new Date()

const names = new Map([...kamPermissions, ...projectPermissions].map((one) => [one.id, one.name]))

/** A short line of what a machine account may do. */
export function summary(permissions: string[]) {
    if (!permissions.length) return "No access"
    const first = permissions.slice(0, 2).map((one) => names.get(one) ?? one)
    const more = permissions.length - first.length
    return first.join(", ") + (more ? ` and ${more} more` : "")
}

export function KeyExpires({ value }: { value?: string }) {
    return (
        <label>
            Key expires <span className="font-normal text-muted">(optional)</span>
            <input name="expiresOn" type="date" defaultValue={value} />
            <small>The last day it works. Empty: never.</small>
        </label>
    )
}

export function MachinePermissions({
    value,
    onChange,
}: {
    value: string[]
    onChange: (value: string[]) => void
}) {
    return (
        <PermissionGrid
            value={value}
            onChange={onChange}
            everyProject="A key can do these in every project, without being added to it."
        />
    )
}

/** A new key, shown once. */
export function ShownKey({ value }: { value: string }) {
    return (
        <Given>
            <CopyField label="API key" value={value} />
            <p>
                {productName} shows the key only now. Keep it where the script reads its secrets,
                and send it as <code>Authorization: Bearer …</code>.
            </p>
        </Given>
    )
}
