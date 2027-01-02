import type { RequestsByPersonRow, PilotUsageRequest } from "@kam/api"
import { useState } from "react"
import { useQuery } from "@tanstack/react-query"
import {
    Button,
    SearchInput,
    DialogBody,
    DialogDescription,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { pilotUsageByPersonOptions } from "../../../../shared/api/hooks/pilot"
import { Popup } from "../../SettingsParts"
import { Groups } from "./Tables"

type Person = RequestsByPersonRow

const fewPeople = 5

export function People({ filter }: { filter: PilotUsageRequest }) {
    const [open, setOpen] = useState<Person[] | null>(null)
    const list = useQuery(pilotUsageByPersonOptions(filter))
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
            {/* The search stays above the list that scrolls. */}
            <DialogHeader className="pb-1">
                <DialogTitle>Use by person</DialogTitle>
                <DialogDescription>
                    {people.length} people used Pilot in this time. Those who used the most tokens
                    come first.
                </DialogDescription>
                <SearchInput
                    className="mt-2"
                    aria-label="Find a person"
                    placeholder="Find a person"
                    value={words}
                    onChange={(event) => setWords(event.target.value)}
                />
            </DialogHeader>
            <DialogBody>
                {shown.length ? (
                    <Groups
                        title="Person"
                        rows={shown.map((one) => ({ ...one, kind: "person" }))}
                    />
                ) : (
                    <p className="text-ink-faint">Nobody with this name.</p>
                )}
            </DialogBody>
        </>
    )
}
