import type { MachinesRow } from "@kam/api"
import { allRights, RightsPicker } from "../../AppRights"
import { RoleSelect } from "../Kit/Inputs"
import { roleRow } from "../People/NewPerson"

// The fields that adding and changing a machine account share.

export type Machine = MachinesRow

export function MachineRole({
    value,
    onChange,
}: {
    value: string
    onChange: (role: string) => void
}) {
    return (
        <div className={roleRow}>
            <span>Role</span>
            <RoleSelect label="Role" value={value} onChange={onChange} />
        </div>
    )
}

export function EndsOn({ value }: { value?: string }) {
    return (
        <label>
            Last day <span className="font-normal text-muted">(optional)</span>
            <input name="endsOn" type="date" defaultValue={value} />
        </label>
    )
}

export function MachineRights({
    value,
    onChange,
}: {
    value: string[]
    onChange: (value: string[]) => void
}) {
    return (
        <div className="grid gap-2">
            <span className="font-medium">What it may do</span>
            <RightsPicker wide machine value={value} can={allRights} onChange={onChange} />
            <small>Its role has to allow it too.</small>
        </div>
    )
}
