import type { AIRequestsByPersonRow } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import { numbersByPersonOptions } from "../../../../shared/api/hooks/pilot"
import { Popup } from "../../SettingsParts"
import { Groups } from "./Tables"

type Person = AIRequestsByPersonRow

// The people who use the most, and all of them in a dialog, since a large team makes a long list.
const fewPeople = 5

export function People({ days }: { days: number }) {
    const [open, setOpen] = useState<Person[] | null>(null)
    const list = useQuery(numbersByPersonOptions(days))
    if (list.error)
        return <p role="alert">The use by person could not be loaded. {list.error.message}</p>
    const people = list.data ?? []
    if (!people.length) return null
    return (
        <div className="space-y-2">
            <Groups
                title="By person"
                rows={people.slice(0, fewPeople).map((one) => ({ ...one, kind: "person" }))}
            />
            {people.length > fewPeople && (
                <Button variant="outline" onClick={() => setOpen(people)}>
                    Show all {people.length} people
                </Button>
            )}
            <Popup wide value={open} onClose={() => setOpen(null)}>
                {(all) => <AllPeople people={all} />}
            </Popup>
        </div>
    )
}

function AllPeople({ people }: { people: Person[] }) {
    const [words, setWords] = useState("")
    const shown = people.filter((one) =>
        one.name.toLowerCase().includes(words.trim().toLowerCase()),
    )
    return (
        <>
            <DialogTitle>Use by person</DialogTitle>
            <DialogDescription>
                {people.length} people used Pilot in this time. Those who used the most tokens come
                first.
            </DialogDescription>
            <input
                type="search"
                aria-label="Find a person"
                placeholder="Find a person"
                value={words}
                onChange={(event) => setWords(event.target.value)}
            />
            <div className="max-h-[min(60dvh,34rem)] overflow-y-auto">
                {shown.length ? (
                    <Groups
                        title="Person"
                        rows={shown.map((one) => ({ ...one, kind: "person" }))}
                    />
                ) : (
                    <p className="text-muted">Nobody with this name.</p>
                )}
            </div>
        </>
    )
}
