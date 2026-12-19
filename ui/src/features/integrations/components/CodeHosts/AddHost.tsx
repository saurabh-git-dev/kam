import type { AddCodeHostInputFamilyEnum } from "@kam/api"
import { Button, DialogTitle } from "@kam/ui"
import { addCodeHostOptions } from "../../../../shared/api/hooks/codehosts"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useCodeHostChange } from "../../hooks/useCodeHosts"
import { codeHostFamily } from "../../../../providers/registry"
import { Token } from "./Token"
import { productName } from "../../../../shared/lib/product"

/** Connecting a host of a family with the token of an account that may add webhooks there. */
export function AddHost({
    family,
    onMade,
    onClose,
}: {
    family: string
    onMade: (id: string) => void
    onClose: () => void
}) {
    const token = codeHostFamily(family)!.token!
    const save = useCodeHostChange(addCodeHostOptions())
    return (
        <form
            className="grid gap-3"
            onSubmit={(event) => {
                event.preventDefault()
                const {
                    address,
                    name,
                    token: secret,
                } = Object.fromEntries(new FormData(event.currentTarget)) as Record<string, string>
                save.mutate(
                    { address, name, token: secret, family: family as AddCodeHostInputFamilyEnum },
                    { onSuccess: ({ id }) => onMade(id) },
                )
            }}
        >
            <DialogTitle>{token.title}</DialogTitle>
            <label>
                Address
                <input
                    name="address"
                    type="url"
                    required
                    maxLength={500}
                    placeholder={token.placeholder}
                    autoFocus
                />
                <small className="text-xs text-muted">
                    The start page of {token.startPage}. It cannot be changed later.
                </small>
            </label>
            <label>
                Name
                <input
                    name="name"
                    maxLength={40}
                    placeholder="The address is used if you leave this empty"
                />
            </label>
            <Token rights="adminRights" family={family} />
            <p className="text-sm text-muted">
                Use an account that is {token.admin}. {productName} only uses this token to list
                repositories and to add webhooks.
            </p>
            <ErrorText error={save.error} />
            <footer className="flex justify-end gap-2">
                <Button type="button" variant="outline" onClick={onClose}>
                    Cancel
                </Button>
                <Button type="submit" disabled={save.isPending}>
                    {save.isPending ? "Checking…" : "Connect"}
                </Button>
            </footer>
        </form>
    )
}
