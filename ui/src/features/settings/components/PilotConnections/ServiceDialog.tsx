import type { Connection, ConnectionInput, ConnectionsAnswer } from "@kam/api"
import { Button, DialogBody, DialogFooter, DialogHeader, DialogTitle } from "@kam/ui"
import { Trash2 } from "@kam/ui/icons"
import {
    changeConnectionOptions,
    removeConnectionOptions,
} from "../../../../shared/api/hooks/pilot"
import { confirm } from "../../../../shared/lib/confirm"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { LastError } from "../../LastError"
import { usePilotConnectionSave } from "../../hooks/usePilotConnectionSave"
import { Access, Where } from "./Access"
import { NewCredentials } from "./NewCredentials"
import { Tools, useToolChanges } from "./Tools"
import { signIns } from "./signIns"

export function ServiceDialog({
    one,
    about,
    onGone,
}: {
    one: Connection
    about: ConnectionsAnswer
    onGone: () => void
}) {
    const save = usePilotConnectionSave(changeConnectionOptions(one.id))
    const remove = usePilotConnectionSave(removeConnectionOptions(one.id), onGone)
    const tools = useToolChanges(one)
    // The address is left out: it cannot be changed.
    const body = (next: object) =>
        ({
            name: one.name,
            enabled: one.enabled,
            forEveryone: one.forEveryone,
            allProjects: one.allProjects,
            projects: one.projects,
            roles: one.roles,
            people: one.people,
            scopes: one.scopes,
            ...next,
        }) as ConnectionInput
    const change = (next: Partial<Connection>) => save.mutate(body(next))
    const busy = save.isPending || tools.allow.isPending || tools.load.isPending || remove.isPending
    const problem =
        save.error ?? tools.allow.error ?? tools.load.error ?? tools.signIn.error ?? remove.error
    return (
        <>
            <DialogHeader>
                <DialogTitle>{one.name}</DialogTitle>
                <small className="text-xs break-all text-ink-faint">
                    {one.url} · {signIns[one.signIn][0]}
                </small>
            </DialogHeader>
            <DialogBody className="gap-5">
                <ErrorText error={problem} />
                <LastError of={"service:" + one.id} />
                <Tools one={one} roles={about.roles} busy={busy} changes={tools} />
                <Access one={one} about={about} busy={busy} change={change} />
                <Where one={one} busy={busy} change={change} />
                <NewCredentials
                    one={one}
                    busy={busy}
                    save={(next, done) => save.mutate(body(next), { onSuccess: done })}
                />
                <form
                    className="flex flex-wrap items-end gap-2"
                    onSubmit={(event) => {
                        event.preventDefault()
                        change({ name: String(new FormData(event.currentTarget).get("name")) })
                    }}
                >
                    <label className="min-w-48 flex-1">
                        Name
                        <input name="name" required maxLength={40} defaultValue={one.name} />
                    </label>
                    <Button type="submit" variant="outline" disabled={busy}>
                        Save
                    </Button>
                </form>
            </DialogBody>
            <DialogFooter>
                <Button
                    variant="destructive"
                    disabled={busy}
                    onClick={() =>
                        confirm(
                            {
                                title: "Remove " + one.name + "?",
                                about: "Its key and everyone's sign-ins are deleted.",
                                action: "Remove",
                                danger: true,
                            },
                            () => remove.mutate(),
                        )
                    }
                >
                    <Trash2 aria-hidden />
                    Remove
                </Button>
            </DialogFooter>
        </>
    )
}
