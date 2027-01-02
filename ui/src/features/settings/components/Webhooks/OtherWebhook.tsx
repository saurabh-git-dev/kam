import type { Webhook } from "@kam/api"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { removeWebhookOptions, stopWebhookOptions } from "../../../../shared/api/hooks/webhooks"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { stopped, useSave } from "./WebhookFields"
import { productName } from "../../../../shared/lib/product"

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

/** Changing it could send projects that only they can open. */
export function OtherWebhook({ one, onGone }: { one: Webhook; onGone: () => void }) {
    const save = useSave(stopWebhookOptions())
    return (
        <>
            <DialogHeader>
                <DialogTitle>{one.name}</DialogTitle>
                <DialogDescription>{one.url}</DialogDescription>
            </DialogHeader>
            <DialogBody className="gap-5">
                <p>
                    {one.owner} added this. It sends what they can open, so only they can change it.
                    {!one.ownerActive && " Their account is not active, so it sends nothing."}
                </p>
                {one.stopped && <p role="alert">{stopped[one.stopped]}</p>}
                <ErrorText error={save.error} />
            </DialogBody>
            <DialogFooter>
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
            </DialogFooter>
        </>
    )
}
