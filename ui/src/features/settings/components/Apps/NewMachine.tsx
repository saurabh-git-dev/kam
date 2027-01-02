import { useState } from "react"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { saveMachineOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { productName } from "../../../../shared/lib/product"
import { fieldsOf } from "../../fieldsOf"
import { useSettingsChange } from "../../hooks/useSettingsChange"
import { Fields } from "../Kit/Dialog"
import { KeyExpires, MachinePermissions, ShownKey } from "./MachineFields"

export function NewMachine({ onClose }: { onClose: () => void }) {
    const [key, setKey] = useState("")
    const [permissions, setPermissions] = useState<string[]>([])
    const add = useSettingsChange(saveMachineOptions(), (answer) => answer && setKey(answer.key))
    if (key)
        return (
            <>
                <DialogHeader>
                    <DialogTitle>Machine account added</DialogTitle>
                </DialogHeader>
                <DialogBody>
                    <ShownKey value={key} />
                </DialogBody>
                <DialogFooter>
                    <Button onClick={onClose}>Done</Button>
                </DialogFooter>
            </>
        )
    return (
        <form
            onSubmit={(event) => {
                const { name, expiresOn } = fieldsOf(event)
                add.mutate({ name, expiresOn, permissions })
            }}
            className="contents"
        >
            <DialogHeader>
                <DialogTitle>Add a machine account</DialogTitle>
                <DialogDescription>
                    It uses the {productName} API with one key, never the web app. It can do what
                    you tick here, and nothing that you can’t do yourself.
                </DialogDescription>
            </DialogHeader>
            <DialogBody>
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
            </DialogBody>
            <DialogFooter>
                <Button type="button" variant="outline" onClick={onClose}>
                    Cancel
                </Button>
                <Button type="submit" disabled={add.isPending}>
                    Add machine account
                </Button>
            </DialogFooter>
        </form>
    )
}
