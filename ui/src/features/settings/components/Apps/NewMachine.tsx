import { useState } from "react"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import { saveMachineOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { productName } from "../../../../shared/lib/product"
import { fieldsOf, useChange } from "../../hooks/useSettings"
import { Fields } from "../Kit/Dialog"
import { KeyExpires, MachinePermissions, ShownKey } from "./MachineFields"

/** Adds a machine account, then shows its key once. */
export function NewMachine({ onClose }: { onClose: () => void }) {
    const [key, setKey] = useState("")
    const [permissions, setPermissions] = useState<string[]>([])
    const add = useChange(saveMachineOptions(), (answer) => answer && setKey(answer.key))
    if (key)
        return (
            <>
                <DialogTitle>Machine account added</DialogTitle>
                <ShownKey value={key} />
                <footer>
                    <Button onClick={onClose}>Done</Button>
                </footer>
            </>
        )
    return (
        <form
            onSubmit={(event) => {
                const { name, expiresOn } = fieldsOf(event)
                add.mutate({ name, expiresOn, permissions })
            }}
        >
            <DialogTitle>Add a machine account</DialogTitle>
            <DialogDescription>
                It uses the {productName} API with one key, never the web app. It can do what you
                tick here, and nothing that you can’t do yourself.
            </DialogDescription>
            <Fields>
                <label>
                    Name
                    <input
                        name="name"
                        maxLength={120}
                        placeholder="Deploy bot"
                        required
                        autoFocus
                    />
                </label>
                <KeyExpires />
            </Fields>
            <MachinePermissions value={permissions} onChange={setPermissions} />
            <ErrorText error={add.error} />
            <footer>
                <Button type="button" variant="outline" onClick={onClose}>
                    Cancel
                </Button>
                <Button type="submit" disabled={add.isPending}>
                    Add machine account
                </Button>
            </footer>
        </form>
    )
}
