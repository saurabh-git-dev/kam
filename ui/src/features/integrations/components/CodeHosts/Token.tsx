import type { CodeHostLogin } from "@kam/api"
import type { ReactNode } from "react"
import { Button } from "@kam/ui"
import {
    linkCodeHostAccountOptions,
    renewCodeHostTokenOptions,
} from "../../../../shared/api/hooks/codehosts"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useCodeHostChange } from "../../hooks/useCodeHostAccounts"
import { codeHostFamily, familyOf } from "../../../../providers/registry"

type Rights = "adminRights" | "personRights"

export function Token({
    rights,
    family,
    host,
}: {
    rights: Rights
    family: string
    host?: CodeHostLogin
}) {
    const token = codeHostFamily(family)!.token!
    return (
        <label>
            Access token
            <input name="token" type="password" autoComplete="off" required maxLength={500} />
            <small className="text-xs text-ink-faint">
                {host ? (
                    <>
                        <a
                            className="underline"
                            href={host.address + token.path}
                            target="_blank"
                            rel="noreferrer"
                        >
                            Make one in your settings there
                        </a>
                        , {token[rights]}.
                    </>
                ) : (
                    <>
                        A {token.name} {token[rights]}.
                    </>
                )}
            </small>
        </label>
    )
}

export function TokenForm({
    renew,
    rights,
    host,
    button,
    children,
    onSaved,
}: {
    renew?: boolean
    rights: Rights
    host: CodeHostLogin
    button: string
    children?: ReactNode
    onSaved: () => void
}) {
    const save = useCodeHostChange(
        renew ? renewCodeHostTokenOptions() : linkCodeHostAccountOptions(),
    )
    return (
        <form
            className="grid gap-3"
            onSubmit={(event) => {
                event.preventDefault()
                const token = String(new FormData(event.currentTarget).get("token") ?? "")
                save.mutate({ host: host.id, token }, { onSuccess: onSaved })
            }}
        >
            <Token rights={rights} family={familyOf(host.kind)!.id} host={host} />
            <ErrorText error={save.error} />
            <div className="flex gap-2">
                <Button type="submit" disabled={save.isPending}>
                    {save.isPending ? "Checking…" : button}
                </Button>
                {children}
            </div>
        </form>
    )
}
