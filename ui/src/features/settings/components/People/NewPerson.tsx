import { useState } from "react"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { PersonForm, PersonMade, type MadePerson } from "./PersonForm"

export function NewPerson({ onClose }: { onClose: () => void }) {
    const [made, setMade] = useState<MadePerson>()
    if (made)
        return (
            <>
                <DialogHeader>
                    <DialogTitle>Account added</DialogTitle>
                </DialogHeader>
                <DialogBody>
                    <PersonMade person={made} />
                </DialogBody>
                <DialogFooter>
                    <Button onClick={onClose}>Done</Button>
                </DialogFooter>
            </>
        )
    return (
        <PersonForm
            title={
                <DialogHeader>
                    <DialogTitle>Add a person</DialogTitle>
                    <DialogDescription>
                        They choose their own password through a link.
                    </DialogDescription>
                </DialogHeader>
            }
            onMade={setMade}
        >
            {(busy) => (
                <DialogFooter>
                    <Button type="button" variant="outline" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" disabled={busy}>
                        Add person
                    </Button>
                </DialogFooter>
            )}
        </PersonForm>
    )
}
