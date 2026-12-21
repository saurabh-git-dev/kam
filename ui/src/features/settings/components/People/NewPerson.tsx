import { useState } from "react"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import { PersonForm, PersonMade, type MadePerson } from "./PersonForm"

export function NewPerson({ onClose }: { onClose: () => void }) {
    const [made, setMade] = useState<MadePerson>()
    if (made)
        return (
            <>
                <DialogTitle>Account added</DialogTitle>
                <PersonMade person={made} />
                <footer>
                    <Button onClick={onClose}>Done</Button>
                </footer>
            </>
        )
    return (
        <PersonForm
            title={
                <>
                    <DialogTitle>Add a person</DialogTitle>
                    <DialogDescription>
                        They choose their own password through a link.
                    </DialogDescription>
                </>
            }
            onMade={setMade}
        >
            {(busy) => (
                <footer>
                    <Button type="button" variant="outline" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" disabled={busy}>
                        Add person
                    </Button>
                </footer>
            )}
        </PersonForm>
    )
}
