import { PickField } from "../../../../shared/components/PickField"
import { useState } from "react"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { anonymizePersonOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { can, useMe } from "../../../../shared/lib/me"
import type { Person, PersonEdit } from "../../hooks/useEditPerson"
import { count } from "../../count"
import { useSettingsChange } from "../../hooks/useSettingsChange"
import { Ask } from "./Ask"

export function AskDeactivate({
    person,
    others,
    edit,
}: {
    person: Person
    others: Person[]
    edit: PersonEdit
}) {
    const [handTo, setHandTo] = useState("")
    return (
        <Ask
            title={"Deactivate " + person.name + "?"}
            action="Deactivate"
            busy={edit.busy}
            onCancel={() => edit.setAsking(null)}
            onSubmit={() => edit.deactivate(handTo)}
        >
            <p>
                They are signed out and can’t sign in. Their work stays, and you can activate them
                again.
            </p>
            {person.openItems > 0 && (
                <label>
                    Give their {count(person.openItems, "open item", "open items")} to
                    <PickField
                        label="Give their open items to"
                        value={handTo}
                        options={[
                            { value: "", label: "Nobody, leave them assigned" },
                            ...others.map((one) => ({ value: one.id, label: one.name })),
                        ]}
                        onChange={setHandTo}
                    />
                    <small className="mt-1 block">
                        Only items in projects that the other person was added to move.
                    </small>
                </label>
            )}
        </Ask>
    )
}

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

export function DeletedPerson({ person, onClose }: { person: Person; onClose: () => void }) {
    const me = useMe()
    const [asking, setAsking] = useState(false)
    const change = useSettingsChange(anonymizePersonOptions(), onClose)
    return (
        <>
            <DialogHeader>
                <DialogTitle>{person.name}</DialogTitle>
                <DialogDescription>
                    This account was deleted. Its{" "}
                    {person.username ? "name and username stay" : "name stays"} on the work.
                </DialogDescription>
            </DialogHeader>
            <DialogBody>
                {asking && (
                    <Ask
                        title="Remove the name as well?"
                        action="Remove the name"
                        busy={change.isPending}
                        onCancel={() => setAsking(false)}
                        onSubmit={() => change.mutate(person.id)}
                    >
                        <p>
                            Everything they wrote then shows “Former user”, and the username is
                            gone. Mentions of them change too. Names that people typed by hand stay.
                            This can’t be undone.
                        </p>
                    </Ask>
                )}
                <ErrorText error={change.error} />
            </DialogBody>
            <DialogFooter>
                {!asking && can(me.data, "people.delete") && (
                    <Button variant="outline" onClick={() => setAsking(true)}>
                        Remove the name…
                    </Button>
                )}
                <Button onClick={onClose}>Done</Button>
            </DialogFooter>
        </>
    )
}
