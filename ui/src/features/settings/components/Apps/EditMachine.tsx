import type { SaveMachineInputRightsEnum } from "@kam/api"
import { useState } from "react"
import type { UseMutationResult } from "@tanstack/react-query"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import {
    newMachineSecretOptions,
    removeMachineOptions,
    saveMachineOptions,
} from "../../../../shared/api/hooks/settings"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { dayOnly } from "../../../../shared/lib/dates"
import { AppSecrets, Credentials, type Made } from "../../AppCredentials"
import { fieldsOf, useChange, useChanges } from "../../hooks/useSettings"
import { Fields } from "../Kit/Dialog"
import { EndsOn, MachineRights, MachineRole, type Machine } from "./MachineFields"

// The end date is the first moment it no longer works, so the last day is just before it.
const lastDay = (machine: Machine) =>
    machine.endsAt
        ? new Date(new Date(machine.endsAt).getTime() - 1000).toISOString().slice(0, 10)
        : ""

/** A machine account in a dialog: its name, role, last day and rights, its secrets, and removing it. */
export function EditMachine({ machine, onClose }: { machine: Machine; onClose: () => void }) {
    const [made, setMade] = useState<Made>()
    const [rights, setRights] = useState(machine.rights)
    const [role, setRole] = useState(machine.role)
    const [said, setSaid] = useState("")
    const save = useChange(saveMachineOptions())
    const renew = useChange(newMachineSecretOptions())
    const remove = useChange(removeMachineOptions())
    const change = useChanges([save, renew, remove])
    const run = <T, V>(
        one: UseMutationResult<T, Error, V>,
        variables: V,
        done: string,
        after?: (answer: T) => void,
    ) => {
        setSaid("")
        change.run(one, variables, {
            onSuccess: (answer) => {
                setSaid(done)
                after?.(answer)
            },
        })
    }
    const secret = (now: boolean) =>
        run(
            renew,
            { id: machine.id, now },
            now ? "The old secret stopped." : "The old secret works for one more day.",
            setMade,
        )
    return (
        <>
            <form
                onSubmit={(event) => {
                    const { name, endsOn } = fieldsOf(event)
                    run(
                        save,
                        {
                            name,
                            endsOn,
                            id: machine.id,
                            rights: rights as SaveMachineInputRightsEnum[],
                            role,
                        },
                        "Saved.",
                    )
                }}
            >
                <DialogTitle>{machine.name}</DialogTitle>
                <DialogDescription className="break-all">{machine.id}</DialogDescription>
                <Fields>
                    <label>
                        Name
                        <input name="name" maxLength={120} defaultValue={machine.name} required />
                    </label>
                    <MachineRole value={role} onChange={setRole} />
                    <small>To let it work in one project, add it there under Members.</small>
                    <EndsOn value={lastDay(machine)} />
                    <MachineRights value={rights} onChange={setRights} />
                </Fields>
                <Button
                    type="submit"
                    variant="outline"
                    className="justify-self-start"
                    disabled={change.isPending || !rights.length}
                >
                    Save
                </Button>
            </form>
            {made && <Credentials made={made} machine />}
            <ErrorText error={change.error} />
            {said && !change.error && (
                <p role="status" className="text-sm text-muted">
                    {said}
                </p>
            )}
            <small>
                Added by {machine.createdBy} on {dayOnly(machine.createdAt)}
                {machine.secrets > 1 && ". Two secrets work now"}.
            </small>
            <footer>
                <AppSecrets name={machine.name} disabled={change.isPending} onRenew={secret} />
                <Button
                    type="button"
                    variant="destructive"
                    disabled={change.isPending}
                    onClick={() =>
                        confirm(
                            {
                                title: "Remove " + machine.name + "?",
                                about: "It loses access now. What it wrote stays and shows as a removed machine account.",
                                action: "Remove",
                                danger: true,
                            },
                            () => change.run(remove, { id: machine.id }, { onSuccess: onClose }),
                        )
                    }
                >
                    Remove
                </Button>
                <Button onClick={onClose}>Done</Button>
            </footer>
        </>
    )
}
