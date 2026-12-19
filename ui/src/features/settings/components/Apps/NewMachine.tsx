import type { SaveMachineInputRightsEnum } from "@kam/api"
import { useState } from "react"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import { saveMachineOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Credentials, type Made } from "../../AppCredentials"
import { fieldsOf, useChange } from "../../hooks/useSettings"
import { Fields } from "../Kit/Dialog"
import { EndsOn, MachineRights, MachineRole } from "./MachineFields"
import { productName } from "../../../../shared/lib/product"

/** Adds a machine account, then shows its client ID and secret once. */
export function NewMachine({ onClose }: { onClose: () => void }) {
    const [made, setMade] = useState<Made>()
    const [role, setRole] = useState("member")
    const [rights, setRights] = useState(["items.read"])
    const add = useChange(saveMachineOptions(), (answer) => answer && setMade(answer))
    if (made)
        return (
            <>
                <DialogTitle>Machine account added</DialogTitle>
                <Credentials made={made} machine />
                <p className="text-sm text-muted">
                    To let it work in a project, add it there under Members. A role that opens every
                    project does not need that.
                </p>
                <footer>
                    <Button onClick={onClose}>Done</Button>
                </footer>
            </>
        )
    return (
        <form
            onSubmit={(event) => {
                const { name, endsOn } = fieldsOf(event)
                add.mutate({ name, endsOn, role, rights: rights as SaveMachineInputRightsEnum[] })
            }}
        >
            <DialogTitle>Add a machine account</DialogTitle>
            <DialogDescription>
                It uses {productName} with a client ID and a secret, never on the web.
            </DialogDescription>
            <Fields>
                <label>
                    Name
                    <input
                        name="name"
                        maxLength={120}
                        placeholder="Deploy bot"
                        required
                        autoFocus
                    />
                </label>
                <MachineRole value={role} onChange={setRole} />
                <EndsOn />
                <MachineRights value={rights} onChange={setRights} />
            </Fields>
            <ErrorText error={add.error} />
            <footer>
                <Button type="button" variant="outline" onClick={onClose}>
                    Cancel
                </Button>
                <Button type="submit" disabled={add.isPending || !rights.length}>
                    Add machine account
                </Button>
            </footer>
        </form>
    )
}
