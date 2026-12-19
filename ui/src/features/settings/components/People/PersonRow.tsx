import { Badge, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { KeyRound, Smartphone } from "@kam/ui/icons"
import { Faces } from "../../../../shared/components/People"
import { signInMark } from "../../../../providers/registry"
import { dayOnly } from "../../../../shared/lib/dates"
import type { Person } from "../../hooks/useEditPerson"
import { roleName, type Role } from "../../hooks/useSettings"
import { Aside, RowButton } from "../Kit/Lists"

// Roles that can change everyone's access, so their chips stand out in the list.
const strongRoles = new Set(["root", "admin"])

/** One person in the list: name and address, how they sign in, their role and last visit. */
export function PersonRow({
    person,
    roles,
    you,
    onOpen,
}: {
    person: Person
    roles: Role[] | undefined
    you: boolean
    onOpen: () => void
}) {
    const strong = strongRoles.has(person.role)
    return (
        <RowButton onClick={onOpen} dim={!person.active}>
            {/* On a phone the name takes the first line, and the marks, role and last visit the second. */}
            <span className="flex min-w-0 flex-1 items-center gap-3.5 max-md:basis-full">
                <Faces people={[person]} />
                <span className="min-w-0 flex-1">
                    <strong className="block font-medium">
                        {person.name}
                        {you && <span className="font-normal text-muted"> (you)</span>}
                    </strong>
                    <small className="block truncate text-xs text-muted">
                        {[person.email, person.username].filter(Boolean).join(" · ")}
                    </small>
                </span>
            </span>
            <span className="flex shrink-0 items-center gap-3.5 max-md:w-full max-md:pl-10">
                <State person={person} />
                {!person.deleted && (
                    <>
                        <Badge
                            variant={strong ? "outline" : "secondary"}
                            className={
                                strong
                                    ? "w-24 justify-center border-accent text-accent"
                                    : "w-24 justify-center"
                            }
                        >
                            {person.role ? roleName(roles, person.role) : "No access"}
                        </Badge>
                        <Aside className="w-36 text-right max-md:ml-auto max-md:w-auto">
                            {person.seenAt ? "Active " + dayOnly(person.seenAt) : "Not signed in"}
                        </Aside>
                    </>
                )}
            </span>
        </RowButton>
    )
}

function State({ person }: { person: Person }) {
    if (person.deleted) return <Badge variant="destructive">Deleted</Badge>
    if (!person.active) return <Badge variant="outline">Deactivated</Badge>
    return <WaysIn person={person} />
}

/** How someone can sign in, as small marks: their providers, a password, and two-step sign-in. */
function WaysIn({ person }: { person: Person }) {
    const ways = [
        ...person.providers.map((one) => one.name + (one.account ? " as " + one.account : "")),
        person.hasPassword && person.passwordAllowed ? "Password" : "",
        person.twoStep ? "Two-step sign-in" : "",
    ].filter(Boolean)
    if (!ways.length)
        return (
            <Badge variant="outline">
                {person.passwordAllowed ? "No password yet" : "No way to sign in"}
            </Badge>
        )
    return (
        <Tooltip>
            <TooltipTrigger
                render={<span />}
                className="flex items-center gap-1.5 text-muted"
                aria-label={ways.join(", ")}
            >
                {person.providers.map((one) => {
                    const Mark = signInMark(one.kind)
                    return <Mark key={one.id} size={14} />
                })}
                {person.hasPassword && person.passwordAllowed && <KeyRound size={14} aria-hidden />}
                {person.twoStep && <Smartphone size={14} aria-hidden />}
            </TooltipTrigger>
            <TooltipContent>{ways.join(", ")}</TooltipContent>
        </Tooltip>
    )
}
