import { PickField } from "../../../../shared/components/PickField"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button, CheckboxField } from "@kam/ui"
import { Plus } from "@kam/ui/icons"
import { listPeopleOptions } from "../../../../shared/api/hooks/settings"
import { useMe } from "../../../../shared/lib/me"
import type { Person } from "../../hooks/useEditPerson"
import { count } from "../../count"
import { useRoles } from "../../hooks/useRoles"
import { Popup } from "../Kit/Dialog"
import { Section } from "../Kit/Layout"
import { List, Listed } from "../Kit/Lists"
import { DeletedPerson } from "./AskPerson"
import { EditPerson } from "./EditPerson"
import { NewPerson } from "./NewPerson"
import { PersonRow } from "./PersonRow"
import { productName } from "../../../../shared/lib/product"

const place = (one: Person) => {
    if (one.deleted) return 2
    return one.active ? 0 : 1
}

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
            <div className="mb-3 flex flex-wrap items-center gap-4">
                <input
                    type="search"
                    className="mt-0 max-w-xs min-w-48 flex-1 basis-full sm:basis-auto"
                    placeholder="Find a person"
                    aria-label="Find a person"
                    value={search}
                    onChange={(event) => setSearch(event.target.value)}
                />
                <PickField
                    label="Role"
                    className="w-auto"
                    value={role}
                    options={[
                        { value: "", label: "All roles" },
                        ...(roles.data ?? [])
                            .filter((one) => one.kind === "instance")
                            .map((one) => ({ value: one.id, label: one.name })),
                        { value: "none", label: "No access" },
                    ]}
                    onChange={setRole}
                />
                {people.data?.some((one) => one.deleted) && (
                    <CheckboxField
                        label="Show deleted accounts"
                        className="font-normal"
                        checked={deleted}
                        onCheckedChange={setDeleted}
                    />
                )}
                {(words || role) && people.data && (
                    <small className="ml-auto text-ink-faint">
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
            <Popup<Person | "new">
                wide
                size={(one) => (one === "new" || one.deleted ? "md" : "lg")}
                value={open === "new" ? "new" : person}
                onClose={close}
            >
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
