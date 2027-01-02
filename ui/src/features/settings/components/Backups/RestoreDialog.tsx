import { useState } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button, DialogBody, DialogFooter, DialogHeader, DialogTitle } from "@kam/ui"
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
import { productName } from "../../../../shared/lib/product"

export function RestoreDialog({ backup, onClose }: { backup: Backup; onClose: () => void }) {
    const [typed, setTyped] = useState("")
    const [otherKey, setOtherKey] = useState(false)
    const [started, setStarted] = useState(false)
    const check = useMutation(checkRestoreOptions())
    const restore = useMutation({ ...restoreOptions(), onSuccess: () => setStarted(true) })
    const checked: Checked | undefined = check.data
    if (started)
        return (
            <>
                <DialogHeader>
                    <DialogTitle className="leading-snug">
                        Restoring the backup of {when(backup.at)}
                    </DialogTitle>
                </DialogHeader>
                <DialogBody>
                    <RestoreProgress
                        enterAgain={otherKey}
                        onRetry={() => {
                            setStarted(false)
                            restore.reset()
                        }}
                    />
                </DialogBody>
            </>
        )
    if (!checked)
        return (
            <form
                onSubmit={(event) => {
                    event.preventDefault()
                    check.mutate({ key: backup.key })
                }}
                className="contents"
            >
                <DialogHeader>
                    <DialogTitle className="leading-snug">
                        Restore the backup of {when(backup.at)}
                    </DialogTitle>
                </DialogHeader>
                <DialogBody>
                    <p className="text-sm text-ink-faint">
                        First {productName} reads the backup and compares it with this server.
                        Nothing changes yet.
                    </p>
                    <KeyRule />
                    <ErrorText error={check.error} />
                </DialogBody>
                <DialogFooter>
                    <Button type="button" variant="outline" onClick={onClose}>
                        Cancel
                    </Button>
                    <Button type="submit" disabled={check.isPending}>
                        {check.isPending ? "Checking…" : "Check backup"}
                    </Button>
                </DialogFooter>
            </form>
        )
    return (
        <form
            onSubmit={(event) => {
                event.preventDefault()
                restore.mutate({ key: backup.key, confirm: typed, otherKey })
            }}
            className="contents"
        >
            <DialogHeader>
                <DialogTitle className="leading-snug">
                    Restore the backup of {when(backup.at)}
                </DialogTitle>
            </DialogHeader>
            <DialogBody>
                <RestoreCheck checked={checked} otherKey={otherKey} onOtherKey={setOtherKey} />
                {mayRestore(checked, otherKey) && (
                    <label>
                        <span>
                            {productName} backs up the data that is here now, then replaces all of
                            it with this backup. Everyone signs in again. Type{" "}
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
            </DialogBody>
            <DialogFooter>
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
            </DialogFooter>
        </form>
    )
}
