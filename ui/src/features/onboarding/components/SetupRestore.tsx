import { useState, type FormEvent } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import type { SetupRestoreInput } from "@kam/api"
import {
    setupBackupsOptions,
    setupCheckOptions,
    setupRestoreOptions,
} from "../../../shared/api/hooks/auth"
import { quiet } from "../../sign-in/AuthPage"
import { StorageFields, emptyStorage, type Storage } from "../../settings/Backups"
import {
    KeyRule,
    PassphraseField,
    RestoreCheck,
    RestoreProgress,
    mayRestore,
    size,
    when,
    type Backup,
} from "../../settings/RestoreSteps"
import { CodeField } from "./CodeField"

const noChoice = { backup: null as Backup | null, passphrase: "", otherKey: false }

const submit = (work: () => void) => (event: FormEvent) => {
    event.preventDefault()
    work()
}

export function SetupRestore({ needsCode, onEmpty }: { needsCode: boolean; onEmpty: () => void }) {
    const [code, setCode] = useState("")
    const [storage, setStorage] = useState<Storage>(emptyStorage)
    const [choice, setChoice] = useState(noChoice)
    const { backup: chosen, passphrase, otherKey } = choice
    const [started, setStarted] = useState(false)
    // Nothing is turned off on a new server: turnOff stays out, as before.
    const body = () =>
        ({ code, storage, key: chosen?.key, passphrase, otherKey }) as SetupRestoreInput
    const find = useMutation(setupBackupsOptions())
    const check = useMutation(setupCheckOptions())
    const restore = useMutation({ ...setupRestoreOptions(), onSuccess: () => setStarted(true) })
    const back = (
        <button type="button" className={quiet} onClick={onEmpty}>
            Start new instead
        </button>
    )
    if (started)
        return (
            <RestoreProgress
                enterAgain={otherKey}
                onRetry={() => (setStarted(false), restore.reset(), check.reset())}
            />
        )
    if (check.data) {
        const checked = check.data
        return (
            <form onSubmit={submit(() => restore.mutate(body()))}>
                <RestoreCheck
                    checked={checked}
                    otherKey={otherKey}
                    onOtherKey={(on) => setChoice({ ...choice, otherKey: on })}
                />
                {restore.error && <p role="alert">{restore.error.message}</p>}
                <Button
                    type="submit"
                    size="lg"
                    disabled={!mayRestore(checked, otherKey) || restore.isPending}
                >
                    {restore.isPending ? "Starting…" : "Restore this backup"}
                </Button>
                <button
                    type="button"
                    className={quiet}
                    onClick={() => (check.reset(), setChoice({ ...choice, otherKey: false }))}
                >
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
                                    onChange={() => {
                                        check.reset()
                                        setChoice({ ...noChoice, backup: one })
                                    }}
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
                <PassphraseField
                    error={check.error}
                    value={passphrase}
                    onChange={(typed) => setChoice({ ...choice, passphrase: typed })}
                />
                <KeyRule />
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
            {needsCode && <CodeField value={code} onChange={setCode} />}
            <KeyRule />
            <StorageFields value={storage} onChange={setStorage} />
            {find.error && <p role="alert">{find.error.message}</p>}
            <Button type="submit" size="lg" disabled={find.isPending}>
                {find.isPending ? "Looking…" : "Find backups"}
            </Button>
            {back}
        </form>
    )
}
