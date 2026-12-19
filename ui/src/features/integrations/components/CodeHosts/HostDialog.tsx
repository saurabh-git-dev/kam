import type { CodeHostSettings } from "@kam/api"
import { useState } from "react"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import { KeyRound, Trash2 } from "@kam/ui/icons"
import {
    removeCodeHostOptions,
    renameCodeHostOptions,
} from "../../../../shared/api/hooks/codehosts"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { fullText } from "../../../../shared/lib/dates"
import { LastError } from "../../../settings/LastError"
import { useCodeHostChange } from "../../hooks/useCodeHosts"
import { codeHost, familyOf } from "../../../../providers/registry"
import { Repositories } from "./Repositories"
import { TokenForm } from "./Token"
import { productName } from "../../../../shared/lib/product"

function Rename({ one }: { one: CodeHostSettings }) {
    const save = useCodeHostChange(renameCodeHostOptions())
    return (
        <form
            className="grid gap-2"
            onSubmit={(event) => {
                event.preventDefault()
                save.mutate({
                    host: one.id,
                    name: String(new FormData(event.currentTarget).get("name") ?? ""),
                })
            }}
        >
            <label>
                Name
                <span className="flex gap-2">
                    <input name="name" maxLength={40} defaultValue={one.name} />
                    <Button
                        type="submit"
                        variant="outline"
                        className="shrink-0"
                        disabled={save.isPending}
                    >
                        Save name
                    </Button>
                </span>
            </label>
            <ErrorText error={save.error} />
        </form>
    )
}

/** Why nothing may have arrived from a host, and what its admin can do about it. */
function NothingArrived({ one }: { one: CodeHostSettings }) {
    return (
        <p role="note" className="text-sm text-muted">
            Nothing has arrived from {one.name} yet. If that stays so after a change there, it may
            block private addresses. Its admin can allow the address of this {productName}{" "}
            {familyOf(one.kind)!
                .token!.allowAddress.split("`")
                .map((part, i) => (i % 2 ? <code key={i}>{part}</code> : part))}
        </p>
    )
}

/** One connected host: its name, repositories, token, and removing it. */
export function HostDialog({ one, onGone }: { one: CodeHostSettings; onGone: () => void }) {
    const [renewing, setRenewing] = useState(false)
    const remove = useCodeHostChange(removeCodeHostOptions())
    const last = Math.max(
        0,
        ...one.repositories.map((repo) => Date.parse(repo.lastEventAt ?? "") || 0),
    )
    return (
        <div className="grid gap-6">
            <div>
                <DialogTitle>{one.name}</DialogTitle>
                <DialogDescription className="break-all">
                    {codeHost(one.kind)!.name} · {one.address} · connected as {one.login}
                </DialogDescription>
            </div>
            {one.lastRejectedAt && Date.parse(one.lastRejectedAt) > last && (
                <p role="alert">
                    {productName} refused a message on {fullText(new Date(one.lastRejectedAt))},
                    because its signature or secret was not right. Remove the repository here and
                    add it again to make a new webhook.
                </p>
            )}
            <LastError of={"host:" + one.id} />
            <Rename one={one} />
            <Repositories one={one} />
            {one.repositories.length > 0 && !last && <NothingArrived one={one} />}
            {renewing && (
                <TokenForm
                    renew
                    rights="adminRights"
                    host={one}
                    button="Save token"
                    onSaved={() => setRenewing(false)}
                >
                    <Button type="button" variant="outline" onClick={() => setRenewing(false)}>
                        Cancel
                    </Button>
                </TokenForm>
            )}
            <ErrorText error={remove.error} />
            <footer className="flex flex-wrap justify-end gap-2">
                {!renewing && (
                    <Button variant="outline" onClick={() => setRenewing(true)}>
                        <KeyRound aria-hidden />
                        Replace token
                    </Button>
                )}
                <Button
                    variant="destructive"
                    disabled={remove.isPending}
                    onClick={() =>
                        confirm(
                            {
                                title: "Remove “" + one.name + "”?",
                                about: "Its links disappear from all items, and everyone's account there is unlinked.",
                                action: "Remove",
                                danger: true,
                            },
                            () => remove.mutate(one.id, { onSuccess: onGone }),
                        )
                    }
                >
                    <Trash2 aria-hidden />
                    Remove host
                </Button>
            </footer>
        </div>
    )
}
