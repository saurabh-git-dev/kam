import type { WebhookChange } from "@kam/api"
import { useState } from "react"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { addWebhookOptions } from "../../../../shared/api/hooks/webhooks"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fieldsOf } from "../../fieldsOf"
import { Fields, useSave, type Choices, type Made } from "./WebhookFields"
import { productName } from "../../../../shared/lib/product"

export function AddWebhook({
    onMade,
    onClose,
}: {
    onMade: (made: Made) => void
    onClose: () => void
}) {
    const [value, setValue] = useState<Choices>({
        events: ["item.created", "item.changed"],
        texts: false,
        allProjects: false,
        projects: [],
    })
    const save = useSave(addWebhookOptions())
    return (
        <form
            className="contents"
            onSubmit={(event) => {
                const { name, url } = fieldsOf(event)
                save.mutate({ name, url, ...value } as WebhookChange, { onSuccess: onMade })
            }}
        >
            <DialogHeader>
                <DialogTitle>Add a webhook</DialogTitle>
                <DialogDescription>
                    {productName} calls this address when work changes in the projects you choose.
                </DialogDescription>
            </DialogHeader>
            <DialogBody className="gap-3">
                <label>
                    Name
                    <input name="name" required maxLength={40} placeholder="Automation" autoFocus />
                </label>
                <label>
                    Address
                    <input
                        name="url"
                        type="url"
                        required
                        maxLength={500}
                        placeholder={`https://n8n.example.com/webhook/${productName}`}
                    />
                    <small>The other tool shows it. It cannot be changed later.</small>
                </label>
                <Fields value={value} change={(next) => setValue({ ...value, ...next })} />
                <ErrorText error={save.error} />
            </DialogBody>
            <DialogFooter>
                <Button type="button" variant="outline" onClick={onClose}>
                    Cancel
                </Button>
                <Button type="submit" disabled={save.isPending}>
                    Add webhook
                </Button>
            </DialogFooter>
        </form>
    )
}
