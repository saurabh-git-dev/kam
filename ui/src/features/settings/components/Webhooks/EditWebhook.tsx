import type { Webhook, WebhookChange } from "@kam/api"
import { useState } from "react"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import {
    changeWebhookOptions,
    renewWebhookSecretOptions,
} from "../../../../shared/api/hooks/webhooks"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fieldsOf } from "../../fieldsOf"
import { useChangeGroup } from "../../hooks/useSettingsChange"
import { SwitchRow } from "../Kit/Inputs"
import { Deliveries } from "./Deliveries"
import { RemoveWebhook } from "./OtherWebhook"
import { Fields, Secret, stopped, useSave, type Choices, type Made } from "./WebhookFields"

export function EditWebhook({
    one,
    made,
    onMade,
    onGone,
}: {
    one: Webhook
    made?: Made
    onMade: (made: Made) => void
    onGone: () => void
}) {
    const [value, setValue] = useState<Choices>(one)
    const [said, setSaid] = useState("")
    const change = useSave(changeWebhookOptions())
    const renew = useSave(renewWebhookSecretOptions())
    const save = useChangeGroup([change, renew])
    const run = (body: WebhookChange) => {
        setSaid("")
        change.mutate({ webhook: one.id, body }, { onSuccess: () => setSaid("Saved.") })
    }
    return (
        <>
            <DialogHeader>
                <DialogTitle>{one.name}</DialogTitle>
                <DialogDescription className="break-all">{one.url}</DialogDescription>
            </DialogHeader>
            <DialogBody className="gap-6">
                {made?.id === one.id && <Secret key={made.secret} secret={made.secret} />}
                {one.stopped && <p role="alert">{stopped[one.stopped]}</p>}
                <SwitchRow
                    name="In use"
                    about="While this is off, changes are not kept for later."
                    checked={one.enabled}
                    disabled={save.isPending}
                    onChange={(enabled) =>
                        run({
                            name: one.name,
                            events: one.events,
                            texts: one.texts,
                            allProjects: one.allProjects,
                            projects: one.projects,
                            enabled,
                        } as WebhookChange)
                    }
                />
                <form
                    className="grid gap-4"
                    onSubmit={(event) =>
                        run({
                            ...value,
                            enabled: one.enabled,
                            name: fieldsOf(event).name,
                        } as WebhookChange)
                    }
                >
                    <label>
                        Name
                        <input name="name" required maxLength={40} defaultValue={one.name} />
                    </label>
                    <Fields value={value} change={(next) => setValue({ ...value, ...next })} />
                    <div className="flex items-center gap-3">
                        <Button type="submit" disabled={save.isPending}>
                            Save
                        </Button>
                        {said && <span role="status">{said}</span>}
                    </div>
                </form>
                <ErrorText error={save.error} />
                <Deliveries one={one} />
            </DialogBody>
            <DialogFooter>
                <Button
                    type="button"
                    variant="outline"
                    disabled={save.isPending}
                    onClick={() =>
                        confirm(
                            {
                                title: "Make a new signing secret?",
                                about: "The old one stops now.",
                                action: "New secret",
                                danger: true,
                            },
                            () => renew.mutate(one.id, { onSuccess: onMade }),
                        )
                    }
                >
                    New secret
                </Button>
                <RemoveWebhook one={one} onGone={onGone} />
            </DialogFooter>
        </>
    )
}
