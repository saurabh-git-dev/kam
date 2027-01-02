import { useState } from "react"
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
    Tooltip,
    TooltipContent,
    TooltipTrigger,
    buttonVariants,
} from "@kam/ui"
import { Lock, Plus } from "@kam/ui/icons"
import { count } from "../../count"
import { useRoles, type Role } from "../../hooks/useRoles"
import { Popup } from "../Kit/Dialog"
import { Section } from "../Kit/Layout"
import { Aside, List, Listed, RowButton, RowText } from "../Kit/Lists"
import { EditRole } from "./EditRole"
import { productName } from "../../../../shared/lib/product"

const kinds = [
    {
        kind: "instance",
        title: `Roles in ${productName}`,
        adds: `A role in ${productName}`,
        about: "Everyone has one of these. It counts everywhere.",
        one: "person",
        many: "people",
    },
    {
        kind: "project",
        title: "Roles in a project",
        adds: "A role in a project",
        about: "What someone may do in a project they were added to.",
        one: "membership",
        many: "memberships",
    },
] as const

const newRole = (kind: string): Role => ({
    kind,
    id: "",
    name: "",
    about: "",
    fixed: false,
    permissions: [],
    people: 0,
})

export function Roles() {
    const roles = useRoles()
    const [open, setOpen] = useState<Role | null>(null)
    const of = (kind: string) => (roles.data ?? []).filter((role) => role.kind === kind)
    return (
        <>
            {kinds.map(({ kind, title, about, one, many }, i) => (
                <div key={kind} className={i ? "mt-10" : undefined}>
                    <Section
                        title={title}
                        about={about}
                        action={!i && <AddRole onAdd={(chosen) => setOpen(newRole(chosen))} />}
                    >
                        <Listed list={roles}>
                            {() => (
                                <List label={title}>
                                    {of(kind).map((role) => (
                                        <RowButton key={role.id} onClick={() => setOpen(role)}>
                                            <RowText title={role.name} about={role.about} />
                                            {role.fixed && <Fixed />}
                                            <Aside>{count(role.people, one, many)}</Aside>
                                        </RowButton>
                                    ))}
                                </List>
                            )}
                        </Listed>
                    </Section>
                </div>
            ))}
            <Popup wide value={open} onClose={() => setOpen(null)}>
                {(role) => <EditRole role={role} onClose={() => setOpen(null)} />}
            </Popup>
        </>
    )
}

// One Add role for both lists, so only one primary button is in view.
function AddRole({ onAdd }: { onAdd: (kind: string) => void }) {
    return (
        <DropdownMenu>
            <DropdownMenuTrigger className={buttonVariants()}>
                <Plus size={15} /> Add role
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-52">
                {kinds.map((one) => (
                    <DropdownMenuItem key={one.kind} onClick={() => onAdd(one.kind)}>
                        {one.adds}
                    </DropdownMenuItem>
                ))}
            </DropdownMenuContent>
        </DropdownMenu>
    )
}

function Fixed() {
    const label = `Part of ${productName}: it can’t be changed`
    return (
        <Tooltip>
            <TooltipTrigger render={<span />} className="text-ink-faint" aria-label={label}>
                <Lock size={13} aria-hidden />
            </TooltipTrigger>
            <TooltipContent>{label}</TooltipContent>
        </Tooltip>
    )
}
