import { useState } from "react"
import type { UseMutationResult } from "@tanstack/react-query"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import {
    newMachineKeyOptions,
    removeMachineKeyOptions,
    removeMachineOptions,
    saveMachineOptions,
} from "../../../../shared/api/hooks/settings"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { dayOnly } from "../../../../shared/lib/dates"
import { fieldsOf, useChange, useChanges } from "../../hooks/useSettings"
import { Fields } from "../Kit/Dialog"
import { KeyExpires, lastDay, MachinePermissions, ShownKey, type Machine } from "./MachineFields"

function keyState(machine: Machine) {
    if (!machine.keyId) return "It has no key, so nothing can use it."
    const made = `Key made by ${machine.keyCreatedBy} on ${dayOnly(machine.keyCreatedAt!)}`
    return (
        made +
        (machine.lastUsedAt ? `, last used ${dayOnly(machine.lastUsedAt)}.` : ", not used yet.")
    )
}

const ask = (title: string, about: string, action: string, then: () => void) =>
    confirm({ title, about, action, danger: true }, then)

/** A machine account in a dialog: its name, permissions and key expiry, a new key, and removing the key or it. */
export function EditMachine({ machine, onClose }: { machine: Machine; onClose: () => void }) {
    const [key, setKey] = useState("")
    const [permissions, setPermissions] = useState(machine.permissions)
    const [said, setSaid] = useState("")
    const save = useChange(saveMachineOptions())
    const renew = useChange(newMachineKeyOptions())
    const dropKey = useChange(removeMachineKeyOptions())
    const remove = useChange(removeMachineOptions())
    const change = useChanges([save, renew, dropKey, remove])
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
    return (
        <>
            <form
                onSubmit={(event) => {
                    const { name, expiresOn } = fieldsOf(event)
                    run(save, { id: machine.id, name, expiresOn, permissions }, "Saved.")
                }}
            >
                <DialogTitle>{machine.name}</DialogTitle>
                <DialogDescription>{keyState(machine)}</DialogDescription>
                <Fields>
                    <label>
                        Name
                        <input name="name" maxLength={120} defaultValue={machine.name} required />
                    </label>
                    <KeyExpires value={lastDay(machine)} />
                </Fields>
                <MachinePermissions value={permissions} onChange={setPermissions} />
                <Button
                    type="submit"
                    variant="outline"
                    className="justify-self-start"
                    disabled={change.isPending}
                >
                    Save
                </Button>
            </form>
            {key && <ShownKey value={key} />}
            <ErrorText error={change.error} />
            {said && !change.error && (
                <p role="status" className="text-sm text-muted">
                    {said}
                </p>
            )}
            <footer>
                <Button
                    type="button"
                    variant="outline"
                    disabled={change.isPending}
                    onClick={() =>
                        ask("Make a new key?", "The old key stops working now.", "New key", () =>
                            run(
                                renew,
                                { id: machine.id, expiresOn: lastDay(machine) },
                                "The old key stopped.",
                                (answer) => setKey(answer.key),
                            ),
                        )
                    }
                >
                    New key
                </Button>
                {machine.keyId && (
                    <Button
                        type="button"
                        variant="outline"
                        disabled={change.isPending}
                        onClick={() =>
                            ask(
                                "Remove the key?",
                                `${machine.name} gets no access until it has a new key.`,
                                "Remove key",
                                () => run(dropKey, { id: machine.id }, "The key stopped."),
                            )
                        }
                    >
                        Remove key
                    </Button>
                )}
                <Button
                    type="button"
                    variant="destructive"
                    disabled={change.isPending}
                    onClick={() =>
                        ask(
                            "Remove " + machine.name + "?",
                            "It loses access now. What it wrote stays and shows as a removed machine account.",
                            "Remove",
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
