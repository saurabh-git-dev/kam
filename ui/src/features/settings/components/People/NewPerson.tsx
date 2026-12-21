import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { Button, DialogDescription, DialogTitle, cn } from "@kam/ui"
import { signInOptionsOptions } from "../../../../shared/api/hooks/auth"
import { addPersonOptions } from "../../../../shared/api/hooks/settings"
import { productName } from "../../../../shared/lib/product"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fieldsOf, useChange } from "../../hooks/useSettings"
import { LinkToGive, RoleSelect } from "../Kit/Inputs"
import { AccountFields } from "./Ask"

export const roleRow = cn("grid grid-cols-[minmax(0,1fr)_150px] items-center gap-3")

function about(loading: boolean, canEmail: boolean, invite: boolean) {
    if (loading) return ""
    if (!canEmail) return "Email is not set up, so you get a link to give them."
    return invite ? "They get a link to choose a password." : "You get a link to give them."
}

export function NewPerson({ onClose }: { onClose: () => void }) {
    const [made, setMade] = useState<{
        link: string
        name: string
        email: string
        failed: boolean
    }>()
    const [role, setRole] = useState("member")
    const options = useQuery(signInOptionsOptions())
    const canEmail = !!options.data?.reset
    const [wanted, setWanted] = useState(true)
    const invite = canEmail && wanted
    const add = useChange(addPersonOptions())
    if (made)
        return (
            <>
                <DialogTitle>Account added</DialogTitle>
                {made.failed && (
                    <p role="alert" className="text-sm text-destructive">
                        The invitation email to {made.email} could not be sent.
                        {made.link
                            ? " Give them the link below instead."
                            : " Make a password link in their dialog and give it to them."}
                    </p>
                )}
                {made.link && <LinkToGive link={made.link} who={made.name} />}
                {!made.link && !made.failed && (
                    <DialogDescription>
                        {productName} sent an invitation to {made.email}. The link in it works for 3
                        days.
                    </DialogDescription>
                )}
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
                    { name, email, username, role, invite },
                    {
                        onSuccess: (answer) =>
                            setMade({ link: answer.link, name, email, failed: answer.emailFailed }),
                    },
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
            <label className="flex items-start gap-2.5">
                <input
                    type="checkbox"
                    className="mt-0.5"
                    checked={invite}
                    disabled={!canEmail}
                    onChange={(event) => setWanted(event.target.checked)}
                />
                <span>
                    Send invitation email to the user
                    <small className="block">{about(options.isPending, canEmail, invite)}</small>
                </span>
            </label>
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
