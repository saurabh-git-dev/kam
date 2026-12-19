import { useState } from "react"
import { Button, Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Lock, Plus } from "@kam/ui/icons"
import { count, useRoles, type Role } from "../../hooks/useSettings"
import { Popup } from "../Kit/Dialog"
import { Section, Summary } from "../Kit/Layout"
import { Aside, List, Listed, RowButton, RowText } from "../Kit/Lists"
import { EditRole } from "./EditRole"
import { productName } from "../../../../shared/lib/product"

const kinds = [
    {
        kind: "instance",
        title: `Roles in ${productName}`,
        about: "Everyone has one of these. It counts everywhere.",
        one: "person",
        many: "people",
    },
    {
        kind: "project",
        title: "Roles in a project",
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

/** The roles of kam and of projects: how many there are, each list, and a dialog to add or change one. */
export function Roles() {
    const roles = useRoles()
    const [open, setOpen] = useState<Role | null>(null)
    const of = (kind: string) => (roles.data ?? []).filter((role) => role.kind === kind)
    return (
        <>
            {roles.data && (
                <Summary
                    facts={[
                        { label: `Roles in ${productName}`, value: of("instance").length },
                        { label: "Roles in projects", value: of("project").length },
                        {
                            label: "Made here",
                            value: roles.data.filter((role) => !role.fixed).length,
                        },
                    ]}
                />
            )}
            {kinds.map(({ kind, title, about, one, many }, i) => (
                <div key={kind} className={i ? "mt-10" : undefined}>
                    <Section
                        title={title}
                        about={about}
                        action={
                            <Button onClick={() => setOpen(newRole(kind))}>
                                <Plus size={15} /> Add role
                            </Button>
                        }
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

function Fixed() {
    const label = `Part of ${productName}: it can’t be changed`
    return (
        <Tooltip>
            <TooltipTrigger render={<span />} className="text-muted" aria-label={label}>
                <Lock size={13} aria-hidden />
            </TooltipTrigger>
            <TooltipContent>{label}</TooltipContent>
        </Tooltip>
    )
}
