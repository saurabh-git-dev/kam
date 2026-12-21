import { useState } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button, DialogTitle } from "@kam/ui"
import { checkRestoreOptions, restoreOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import {
    KeyRule,
    mayRestore,
    RestoreCheck,
    RestoreProgress,
    when,
    type Backup,
    type Checked,
} from "../../RestoreSteps"
import { More } from "../Kit/Layout"
import { productName } from "../../../../shared/lib/product"

export function RestoreDialog({ backup, onClose }: { backup: Backup; onClose: () => void }) {
    const [passphrase, setPassphrase] = useState("")
    const [typed, setTyped] = useState("")
    const [otherKey, setOtherKey] = useState(false)
    const [started, setStarted] = useState(false)
    const check = useMutation(checkRestoreOptions())
    const restore = useMutation({ ...restoreOptions(), onSuccess: () => setStarted(true) })
    const checked: Checked | undefined = check.data
    if (started)
        return (
            <div className="grid gap-3">
                <DialogTitle>Restoring the backup of {when(backup.at)}</DialogTitle>
                <RestoreProgress
                    enterAgain={otherKey}
                    onRetry={() => {
                        setStarted(false)
                        restore.reset()
                    }}
                />
            </div>
        )
    if (!checked)
        return (
            <form
                onSubmit={(event) => {
                    event.preventDefault()
                    check.mutate({ key: backup.key, passphrase })
                }}
            >
                <DialogTitle>Restore the backup of {when(backup.at)}</DialogTitle>
                <p className="text-sm text-muted">
                    First {productName} reads the backup and compares it with this server. Nothing
                    changes yet.
                </p>
                <KeyRule />
                <More title="It was made with another passphrase">
                    <label>
                        Passphrase
                        <input
                            type="password"
                            autoComplete="off"
                            value={passphrase}
                            onChange={(event) => setPassphrase(event.target.value)}
                        />
                    </label>
                </More>
                <ErrorText error={check.error} />
                <footer>
                    <Button type="button" variant="outline" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" disabled={check.isPending}>
                        {check.isPending ? "Checking…" : "Check backup"}
                    </Button>
                </footer>
            </form>
        )
    return (
        <form
            onSubmit={(event) => {
                event.preventDefault()
                restore.mutate({ key: backup.key, passphrase, confirm: typed, otherKey })
            }}
        >
            <DialogTitle>Restore the backup of {when(backup.at)}</DialogTitle>
            <div className="-mx-4 max-h-[min(55dvh,32rem)] overflow-y-auto px-4">
                <RestoreCheck checked={checked} otherKey={otherKey} onOtherKey={setOtherKey} />
            </div>
            {mayRestore(checked, otherKey) && (
                <label>
                    <span>
                        {productName} backs up the data that is here now, then replaces all of it
                        with this backup. Everyone signs in again. Type{" "}
                        <strong>{checked.instance}</strong> to confirm.
                    </span>
                    <input
                        value={typed}
                        autoComplete="off"
                        onChange={(event) => setTyped(event.target.value)}
                    />
                </label>
            )}
            <ErrorText error={restore.error} />
            <footer>
                <Button type="button" variant="outline" onClick={onClose}>
                    Cancel
                </Button>
                <Button
                    type="submit"
                    variant="destructive"
                    disabled={
                        !mayRestore(checked, otherKey) ||
                        typed.trim() !== checked.instance ||
                        restore.isPending
                    }
                >
                    {restore.isPending ? "Starting…" : "Replace all data"}
                </Button>
            </footer>
        </form>
    )
}
