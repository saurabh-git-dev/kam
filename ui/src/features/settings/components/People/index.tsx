import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { listPeopleOptions } from "../../../../shared/api/hooks/settings"
import { useMe } from "../../../../shared/lib/me"
import type { Person } from "../../hooks/useEditPerson"
import { count, useRoles } from "../../hooks/useSettings"
import { Popup } from "../Kit/Dialog"
import { Section, Summary } from "../Kit/Layout"
import { List, Listed } from "../Kit/Lists"
import { DeletedPerson } from "./AskPerson"
import { EditPerson } from "./EditPerson"
import { NewPerson } from "./NewPerson"
import { PersonRow } from "./PersonRow"
import { productName } from "../../../../shared/lib/product"

// People who are here come first, and those who left for good come last.
const place = (one: Person) => {
    if (one.deleted) return 2
    return one.active ? 0 : 1
}

/** Everyone who signs in to kam: who is here, who has access, and adding or changing them. */
export function People() {
    const people = useQuery(listPeopleOptions())
    const roles = useRoles()
    const me = useMe()
    const [search, setSearch] = useState("")
    const [deleted, setDeleted] = useState(false)
    const [role, setRole] = useState("")
    const [open, setOpen] = useState<string | null>(null)
    const close = () => setOpen(null)
    const words = search.trim().toLowerCase()
    const shown = (people.data ?? [])
        .filter(
            (one) =>
                (deleted || !one.deleted) &&
                (!role || (role === "none" ? !one.role : one.role === role)) &&
                (one.name + " " + one.email + " " + one.username).toLowerCase().includes(words),
        )
        .toSorted((a, b) => place(a) - place(b))
    const person = people.data?.find((one) => one.id === open)
    const all = people.data?.filter((one) => deleted || !one.deleted).length
    const here = people.data?.filter((one) => one.active && !one.deleted) ?? []
    return (
        <Section
            title={all === undefined ? "People" : "People · " + all}
            about={`Everyone who signs in to ${productName} themselves. Programs have sections of their own.`}
            action={
                <Button onClick={() => setOpen("new")}>
                    <Plus size={15} /> Add person
                </Button>
            }
        >
            {people.data && (
                <Summary
                    facts={[
                        { label: "Active", value: count(here.length, "person", "people") },
                        {
                            label: "Deactivated",
                            value: people.data.filter((one) => !one.active && !one.deleted).length,
                        },
                        {
                            label: "Without access",
                            value: here.filter((one) => !one.role).length,
                        },
                        {
                            label: "Never signed in",
                            value: here.filter((one) => !one.seenAt).length,
                        },
                    ]}
                />
            )}
            <div className="mb-3 flex flex-wrap items-center gap-4">
                <input
                    type="search"
                    className="mt-0 max-w-xs min-w-48 flex-1 basis-full sm:basis-auto"
                    placeholder="Find a person"
                    aria-label="Find a person"
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                />
                <select
                    aria-label="Role"
                    className="mt-0 w-auto"
                    value={role}
                    onChange={(event) => setRole(event.target.value)}
                >
                    <option value="">All roles</option>
                    {(roles.data ?? [])
                        .filter((one) => one.kind === "instance")
                        .map((one) => (
                            <option key={one.id} value={one.id}>
                                {one.name}
                            </option>
                        ))}
                    <option value="none">No access</option>
                </select>
                {people.data?.some((one) => one.deleted) && (
                    <label className="flex items-center gap-2 font-normal">
                        <input
                            type="checkbox"
                            className="m-0 w-auto"
                            checked={deleted}
                            onChange={(event) => setDeleted(event.target.checked)}
                        />
                        Show deleted accounts
                    </label>
                )}
                {(words || role) && people.data && (
                    <small className="ml-auto text-muted">
                        {count(shown.length, "person", "people") + " of " + all}
                    </small>
                )}
            </div>
            <Listed
                list={people}
                empty={!shown.length && (words ? "Nobody matches." : "No people yet.")}
            >
                {() => (
                    <List label="People">
                        {shown.map((one) => (
                            <PersonRow
                                key={one.id}
                                person={one}
                                roles={roles.data}
                                you={one.id === me.data?.id}
                                onOpen={() => setOpen(one.id)}
                            />
                        ))}
                    </List>
                )}
            </Listed>
            <Popup<Person | "new"> wide value={open === "new" ? "new" : person} onClose={close}>
                {(one) => {
                    if (one === "new") return <NewPerson onClose={close} />
                    if (one.deleted)
                        return <DeletedPerson key={one.id} person={one} onClose={close} />
                    return (
                        <EditPerson
                            key={one.id}
                            person={one}
                            others={(people.data ?? []).filter(
                                (other) => other.active && other.id !== one.id,
                            )}
                            onClose={close}
                        />
                    )
                }}
            </Popup>
        </Section>
    )
}
