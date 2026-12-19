import type { Webhook } from "@kam/api"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import { removeWebhookOptions, stopWebhookOptions } from "../../../../shared/api/hooks/webhooks"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { stopped, useSave } from "./WebhookFields"
import { productName } from "../../../../shared/lib/product"

/** Removes a webhook, after asking. */
export function RemoveWebhook({ one, onGone }: { one: Webhook; onGone: () => void }) {
    const save = useSave(removeWebhookOptions())
    return (
        <Button
            type="button"
            variant="destructive"
            disabled={save.isPending}
            onClick={() =>
                confirm(
                    {
                        title: "Remove “" + one.name + "”?",
                        about: `${productName} stops calling this address.`,
                        action: "Remove",
                        danger: true,
                    },
                    () => save.mutate(one.id, { onSuccess: onGone }),
                )
            }
        >
            Remove
        </Button>
    )
}

/** A webhook of someone else. Changing it could send projects that only they can open. */
export function OtherWebhook({ one, onGone }: { one: Webhook; onGone: () => void }) {
    const save = useSave(stopWebhookOptions())
    return (
        <div className="grid gap-5">
            <div>
                <DialogTitle>{one.name}</DialogTitle>
                <DialogDescription>{one.url}</DialogDescription>
            </div>
            <p>
                {one.owner} added this. It sends what they can open, so only they can change it.
                {!one.ownerActive && " Their account is not active, so it sends nothing."}
            </p>
            {one.stopped && <p role="alert">{stopped[one.stopped]}</p>}
            <div className="flex gap-2">
                {one.enabled && (
                    <Button
                        type="button"
                        variant="outline"
                        disabled={save.isPending}
                        onClick={() => save.mutate(one.id)}
                    >
                        Turn off
                    </Button>
                )}
                <RemoveWebhook one={one} onGone={onGone} />
            </div>
            <ErrorText error={save.error} />
        </div>
    )
}
