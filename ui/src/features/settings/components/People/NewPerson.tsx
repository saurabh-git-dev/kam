import { useState } from "react"
import { Button, DialogDescription, DialogTitle, cn } from "@kam/ui"
import { addPersonOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fieldsOf, useChange } from "../../hooks/useSettings"
import { LinkToGive, RoleSelect } from "../Kit/Inputs"
import { AccountFields } from "./Ask"

export const roleRow = cn("grid grid-cols-[minmax(0,1fr)_150px] items-center gap-3")

/** Adds an account. The person chooses a password through a link that is shown once. */
export function NewPerson({ onClose }: { onClose: () => void }) {
    const [made, setMade] = useState<{ link: string; name: string }>()
    const [role, setRole] = useState("member")
    const add = useChange(addPersonOptions())
    if (made)
        return (
            <>
                <DialogTitle>Account added</DialogTitle>
                <LinkToGive link={made.link} who={made.name} />
                <footer>
                    <Button onClick={onClose}>Done</Button>
                </footer>
            </>
        )
    return (
        <form
            onSubmit={(event) => {
                const { name, email, username } = fieldsOf(event)
                add.mutate(
                    { name, email, username, role },
                    { onSuccess: (answer) => setMade({ link: answer.link, name }) },
                )
            }}
        >
            <DialogTitle>Add a person</DialogTitle>
            <DialogDescription>They choose their own password through a link.</DialogDescription>
            <AccountFields />
            <div className={roleRow}>
                <span>Role</span>
                <RoleSelect
                    root
                    label="Role"
                    value={role}
                    none="No access yet"
                    onChange={setRole}
                />
            </div>
            <ErrorText error={add.error} />
            <footer>
                <Button type="button" variant="outline" onClick={onClose}>
                    Cancel
                </Button>
                <Button type="submit" disabled={add.isPending}>
                    Add person
                </Button>
            </footer>
        </form>
    )
}
