import { useState, type FormEvent } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import type { SetupRestoreInput } from "@kam/api"
import {
    setupBackupsOptions,
    setupCheckOptions,
    setupRestoreOptions,
} from "../../shared/api/hooks/auth"
import { quiet } from "./AuthPage"
import { StorageFields, emptyStorage, type Storage } from "../settings/Backups"
import {
    RestoreCheck,
    RestoreProgress,
    mayRestore,
    size,
    when,
    type Backup,
} from "../settings/RestoreSteps"
import { productName } from "../../shared/lib/product"

const submit = (work: () => void) => (event: FormEvent) => {
    event.preventDefault()
    work()
}

/** On a new server: the S3 storage of the backups, one of its backups, the check, then the restore. */
export function SetupRestore({ onEmpty }: { onEmpty: () => void }) {
    const [code, setCode] = useState("")
    const [storage, setStorage] = useState<Storage>(emptyStorage)
    const [chosen, setChosen] = useState<Backup | null>(null)
    const [passphrase, setPassphrase] = useState("")
    const [started, setStarted] = useState(false)
    // Nothing is turned off on a new server: turnOff stays out, as before.
    const body = () => ({ code, storage, key: chosen?.key, passphrase }) as SetupRestoreInput
    const find = useMutation(setupBackupsOptions())
    const check = useMutation(setupCheckOptions())
    const restore = useMutation({ ...setupRestoreOptions(), onSuccess: () => setStarted(true) })
    const back = (
        <button type="button" className={quiet} onClick={onEmpty}>
            Start empty instead
        </button>
    )
    if (started)
        return (
            <RestoreProgress onRetry={() => (setStarted(false), restore.reset(), check.reset())} />
        )
    if (check.data) {
        const checked = check.data
        return (
            <form onSubmit={submit(() => restore.mutate(body()))}>
                <RestoreCheck checked={checked} />
                {restore.error && <p role="alert">{restore.error.message}</p>}
                <Button
                    type="submit"
                    size="lg"
                    disabled={!mayRestore(checked) || restore.isPending}
                >
                    {restore.isPending ? "Starting…" : "Restore this backup"}
                </Button>
                <button type="button" className={quiet} onClick={() => check.reset()}>
                    Choose another backup
                </button>
            </form>
        )
    }
    if (find.data)
        return (
            <form onSubmit={submit(() => check.mutate(body()))}>
                {find.data.length === 0 ? (
                    <p className="text-sm">No database backups in that storage and folder.</p>
                ) : (
                    <fieldset className="grid max-h-72 gap-1 overflow-y-auto">
                        <legend className="mb-1 text-sm font-medium">Backup</legend>
                        {find.data.map((one) => (
                            <label
                                key={one.key}
                                className="flex items-center gap-2 rounded-md p-1 text-sm hover:bg-soft"
                            >
                                <input
                                    type="radio"
                                    name="backup"
                                    required
                                    checked={chosen?.key === one.key}
                                    onChange={() => setChosen(one)}
                                />
                                <span>
                                    {when(one.at)}{" "}
                                    <small className="text-muted-foreground">
                                        · {size(one.size)}
                                    </small>
                                </span>
                            </label>
                        ))}
                    </fieldset>
                )}
                <label>
                    Passphrase of the backups
                    <input
                        type="password"
                        autoComplete="off"
                        required
                        value={passphrase}
                        onChange={(e) => setPassphrase(e.target.value)}
                    />
                </label>
                {check.error && <p role="alert">{check.error.message}</p>}
                <Button type="submit" size="lg" disabled={check.isPending || !chosen}>
                    {check.isPending ? "Checking…" : "Check backup"}
                </Button>
                <button type="button" className={quiet} onClick={() => find.reset()}>
                    Change the storage
                </button>
                {back}
            </form>
        )
    return (
        <form onSubmit={submit(() => find.mutate(body()))}>
            <label>
                Setup code
                <input
                    value={code}
                    onChange={(e) => setCode(e.target.value)}
                    autoComplete="off"
                    spellCheck={false}
                    required
                    autoFocus
                />
                <small className="font-normal text-muted-foreground">
                    {productName} writes it to the server log at every start.
                </small>
            </label>
            <StorageFields value={storage} onChange={setStorage} />
            {find.error && <p role="alert">{find.error.message}</p>}
            <Button type="submit" size="lg" disabled={find.isPending}>
                {find.isPending ? "Looking…" : "Find backups"}
            </Button>
            {back}
        </form>
    )
}
