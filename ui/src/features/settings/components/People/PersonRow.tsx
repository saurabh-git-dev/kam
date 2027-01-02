import { Badge, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Faces } from "../../../../shared/components/People"
import { signInMark } from "../../../../providers/registry"
import { DateText } from "../../../../shared/components/DateText"
import type { Person } from "../../hooks/useEditPerson"
import { roleName, type Role } from "../../hooks/useRoles"
import { Aside, RowButton } from "../Kit/Lists"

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
    return (
        <RowButton onClick={onOpen} dim={!person.active}>
            <span className="flex min-w-0 flex-1 items-center gap-3.5 max-md:basis-full">
                <Faces people={[person]} />
                <span className="min-w-0 flex-1">
                    <strong className="block font-medium">
                        {person.name}
                        {you && <span className="font-normal text-ink-faint"> (you)</span>}
                    </strong>
                    <small className="block truncate text-xs text-ink-faint">
                        {[person.email, person.username].filter(Boolean).join(" · ")}
                    </small>
                </span>
            </span>
            <span className="flex shrink-0 items-center gap-3.5 max-md:w-full max-md:pl-10">
                <State person={person} />
                {!person.deleted && (
                    <>
                        <Badge variant="secondary" className="w-24 justify-center">
                            {person.role ? roleName(roles, person.role) : "No access"}
                        </Badge>
                        <Aside className="w-36 text-right max-md:ml-auto max-md:w-auto">
                            {person.seenAt ? (
                                <>
                                    Active <DateText at={person.seenAt} />
                                </>
                            ) : (
                                "Not signed in"
                            )}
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

// The ways in, in words, so the row says them without a tooltip: the providers' marks and names, then the rest.
function WaysIn({ person }: { person: Person }) {
    const ways = [
        ...person.providers.map((one) => one.name),
        person.hasPassword && person.passwordAllowed ? "Password" : "",
        person.twoStep ? "2FA" : "",
    ].filter(Boolean)
    if (!ways.length)
        return (
            <Badge variant="outline">
                {person.passwordAllowed ? "No password yet" : "No way to sign in"}
            </Badge>
        )
    const full = [
        ...person.providers.map((one) => one.name + (one.account ? " as " + one.account : "")),
        person.hasPassword && person.passwordAllowed ? "Password" : "",
        person.twoStep ? "Two-step sign-in" : "",
    ].filter(Boolean)
    return (
        <Tooltip>
            <TooltipTrigger
                render={<span />}
                className="flex max-w-44 min-w-0 items-center gap-1.5 text-xs text-ink-faint"
            >
                {person.providers.map((one) => {
                    const Mark = signInMark(one.kind)
                    return <Mark key={one.id} size={14} />
                })}
                <span className="truncate">{ways.join(" · ")}</span>
            </TooltipTrigger>
            <TooltipContent>{full.join(", ")}</TooltipContent>
        </Tooltip>
    )
}
