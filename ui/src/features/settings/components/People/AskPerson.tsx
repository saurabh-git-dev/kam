import { useState } from "react"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import { anonymizePersonOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { can, useMe } from "../../../../shared/lib/me"
import type { Person, PersonEdit } from "../../hooks/useEditPerson"
import { count, useChange } from "../../hooks/useSettings"
import { Ask } from "./Ask"

/** Asks before someone is deactivated, and to whom their open items go. */
export function AskDeactivate({
    person,
    others,
    edit,
}: {
    person: Person
    others: Person[]
    edit: PersonEdit
}) {
    return (
        <Ask
            title={"Deactivate " + person.name + "?"}
            action="Deactivate"
            busy={edit.busy}
            onCancel={() => edit.setAsking(null)}
            onSubmit={({ handTo }) => edit.deactivate(handTo)}
        >
            <p>
                They are signed out and can’t sign in. Their work stays, and you can activate them
                again.
            </p>
            {person.openItems > 0 && (
                <label>
                    Give their {count(person.openItems, "open item", "open items")} to
                    <select name="handTo" defaultValue="">
                        <option value="">Nobody, leave them assigned</option>
                        {others.map((one) => (
                            <option key={one.id} value={one.id}>
                                {one.name}
                            </option>
                        ))}
                    </select>
                    <small>Only items in projects that the other person was added to move.</small>
                </label>
            )}
        </Ask>
    )
}

/** Asks before an account is deleted for good, and says what goes and what stays. */
export function AskDelete({ person, edit }: { person: Person; edit: PersonEdit }) {
    return (
        <Ask
            title={"Delete " + person.name + " for good?"}
            action="Delete for good"
            busy={edit.remove.isPending}
            onCancel={() => edit.setAsking(null)}
            onSubmit={() => edit.remove.mutate(person.id)}
        >
            <p>This can’t be undone.</p>
            <ul>
                <li>
                    Removed: email address, ways to sign in, Slack and GitHub links, inbox, Pilot
                    chats.
                </li>
                <li>Stays: their name and username, and everything they wrote.</li>
                <li>Their private wiki pages stay hidden from everyone.</li>
                <li>The email address is free for a new account.</li>
            </ul>
        </Ask>
    )
}

/** A deleted account. Its name stays on the work, unless someone removes that as well. */
export function DeletedPerson({ person, onClose }: { person: Person; onClose: () => void }) {
    const me = useMe()
    const [asking, setAsking] = useState(false)
    const change = useChange(anonymizePersonOptions(), onClose)
    return (
        <>
            <DialogTitle>{person.name}</DialogTitle>
            <DialogDescription>
                This account was deleted. Its{" "}
                {person.username ? "name and username stay" : "name stays"} on the work.
            </DialogDescription>
            {asking && (
                <Ask
                    title="Remove the name as well?"
                    action="Remove the name"
                    busy={change.isPending}
                    onCancel={() => setAsking(false)}
                    onSubmit={() => change.mutate(person.id)}
                >
                    <p>
                        Everything they wrote then shows “Former user”, and the username is gone.
                        Mentions of them change too. Names that people typed by hand stay. This
                        can’t be undone.
                    </p>
                </Ask>
            )}
            <ErrorText error={change.error} />
            <footer>
                {!asking && can(me.data, "people.delete") && (
                    <Button variant="outline" onClick={() => setAsking(true)}>
                        Remove the name…
                    </Button>
                )}
                <Button onClick={onClose}>Done</Button>
            </footer>
        </>
    )
}
