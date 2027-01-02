import { useQuery } from "@tanstack/react-query"
import { useState, type ReactNode } from "react"
import { DialogBody, cn } from "@kam/ui"
import { signInOptionsOptions } from "../../../../shared/api/hooks/auth"
import { addPersonOptions } from "../../../../shared/api/hooks/settings"
import { productName } from "../../../../shared/lib/product"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fieldsOf } from "../../fieldsOf"
import { useSettingsChange } from "../../hooks/useSettingsChange"
import { LinkToGive, RoleSelect } from "../Kit/Inputs"
import { AccountFields } from "./Ask"

export const roleRow = cn("grid grid-cols-[minmax(0,1fr)_150px] items-center gap-3")

export type MadePerson = { link: string; name: string; email: string; failed: boolean }

function about(loading: boolean, canEmail: boolean, invite: boolean) {
    if (loading) return ""
    if (!canEmail) return "Email is not set up, so you get a link to give them."
    return invite ? "They get a link to choose a password." : "You get a link to give them."
}

const Body = ({ dialog, children }: { dialog: boolean; children: ReactNode }) =>
    dialog ? <DialogBody>{children}</DialogBody> : children

export function PersonForm({
    title,
    short,
    children,
    onMade,
}: {
    /** The dialog's header. With it, the fields are the dialog's body and `children` its footer. */
    title?: ReactNode
    short?: boolean
    children: (busy: boolean) => ReactNode
    onMade: (person: MadePerson) => void
}) {
    const [role, setRole] = useState("member")
    const options = useQuery(signInOptionsOptions())
    const canEmail = !!options.data?.reset
    const [wanted, setWanted] = useState(true)
    const invite = canEmail && wanted
    const add = useSettingsChange(addPersonOptions())
    return (
        <form
            onSubmit={(event) => {
                const { name, email, username } = fieldsOf(event)
                add.mutate(
                    { name, email, username, role, invite },
                    {
                        onSuccess: (answer) =>
                            onMade({ link: answer.link, name, email, failed: answer.emailFailed }),
                    },
                )
            }}
            className={title ? "contents" : undefined}
        >
            {title}
            <Body dialog={!!title}>
                <AccountFields short={short} />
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
                        <small className="block">
                            {about(options.isPending, canEmail, invite)}
                        </small>
                    </span>
                </label>
                <ErrorText error={add.error} />
            </Body>
            {children(add.isPending)}
        </form>
    )
}

/** What a new person was sent, or the link to give them. */
export function PersonMade({ person }: { person: MadePerson }) {
    return (
        <>
            {person.failed && (
                <p role="alert" className="text-sm text-destructive">
                    The invitation email to {person.email} could not be sent.
                    {person.link
                        ? " Give them the link below instead."
                        : " Make a password link in their dialog and give it to them."}
                </p>
            )}
            {person.link && <LinkToGive link={person.link} who={person.name} />}
            {!person.link && !person.failed && (
                <p role="status" className="text-sm text-muted-foreground">
                    {productName} sent an invitation to {person.email}. The link in it works for 3
                    days.
                </p>
            )}
        </>
    )
}
