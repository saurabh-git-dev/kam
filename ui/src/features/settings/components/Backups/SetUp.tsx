import type { Settings, StorageInput } from "@kam/api"
import { useState, type FormEvent } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button, DialogDescription, DialogTitle } from "@kam/ui"
import { saveBackupsOptions, testBackupStorageOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useChange } from "../../hooks/useSettings"
import { Fields } from "../Kit/Dialog"
import { SwitchRow } from "../Kit/Inputs"
import { saving } from "./runs"
import { emptyStorage, Permissions, StorageFields, type Storage } from "./StorageFields"
import { productName } from "../../../../shared/lib/product"

export function SetUp({ saved, onClose }: { saved: Settings; onClose: () => void }) {
    const [step, setStep] = useState<"where" | "passphrase">("where")
    const [storage, setStorage] = useState<Storage>(emptyStorage)
    const [passphrase, setPassphrase] = useState("")
    const [again, setAgain] = useState("")
    const [files, setFiles] = useState(!!saved.fileStorage)
    const tried = useMutation({
        ...testBackupStorageOptions(),
        onSuccess: () => setStep("passphrase"),
    })
    const save = useChange(saveBackupsOptions(), onClose)
    const submit = (event: FormEvent) => {
        event.preventDefault()
        if (step === "where")
            return tried.mutate({ purpose: "database", storage: storage as StorageInput })
        if (passphrase !== again) return
        save.mutate(
            saving(saved, {
                databaseOn: true,
                filesOn: files,
                filesSameStorage: true,
                database: storage,
                passphrase,
            }),
        )
    }
    return (
        <form onSubmit={submit}>
            <div>
                <DialogTitle>Set up backups</DialogTitle>
                <DialogDescription>Step {step === "where" ? "1" : "2"} of 2</DialogDescription>
            </div>
            {step === "where" ? (
                <Fields>
                    <p className="text-sm text-muted">
                        Where {productName} keeps the backups: any S3-compatible storage, such as
                        AWS, MinIO, Cloudflare R2 or Backblaze.
                    </p>
                    <StorageFields
                        value={storage}
                        onChange={(next) => {
                            tried.reset()
                            setStorage(next)
                        }}
                    />
                    <Permissions />
                </Fields>
            ) : (
                <Fields>
                    <p className="text-sm">
                        {productName} can write, read, list and remove files in{" "}
                        <strong>{storage.bucket}</strong>.
                    </p>
                    <p className="text-sm text-muted">
                        Backups are encrypted with a passphrase. You need it for every restore, also
                        on a new server, so keep it somewhere safe. Keep <code>KAM_SECRET_KEY</code>{" "}
                        of this server too: it is not in the backups.
                    </p>
                    <label>
                        Passphrase
                        <input
                            type="password"
                            autoComplete="new-password"
                            minLength={12}
                            required
                            placeholder="At least 12 characters"
                            value={passphrase}
                            onChange={(event) => {
                                save.reset()
                                setPassphrase(event.target.value)
                            }}
                        />
                    </label>
                    <label>
                        Passphrase again
                        <input
                            type="password"
                            autoComplete="new-password"
                            required
                            value={again}
                            onChange={(event) => {
                                save.reset()
                                setAgain(event.target.value)
                            }}
                        />
                    </label>
                    {again && passphrase !== again && (
                        <p role="alert" className="text-sm">
                            The two passphrases differ.
                        </p>
                    )}
                    <SwitchRow
                        name="Back up files too"
                        about={
                            saved.fileStorage
                                ? "Files people attach are copied to the same storage, in the folder files/."
                                : "This server keeps no files."
                        }
                        checked={files}
                        disabled={!saved.fileStorage}
                        onChange={setFiles}
                    />
                    <p className="text-sm text-muted">
                        {productName} backs up every 12 hours and keeps backups for 14 days. You can
                        change that later.
                    </p>
                </Fields>
            )}
            <ErrorText error={tried.error ?? save.error} className="wrap-break-word" />
            <footer>
                {step === "passphrase" ? (
                    <Button type="button" variant="outline" onClick={() => setStep("where")}>
                        Back
                    </Button>
                ) : (
                    <Button type="button" variant="outline" onClick={onClose}>
                        Cancel
                    </Button>
                )}
                {step === "where" ? (
                    <Button type="submit" disabled={tried.isPending}>
                        {tried.isPending ? "Testing…" : "Test and continue"}
                    </Button>
                ) : (
                    <Button type="submit" disabled={save.isPending || passphrase !== again}>
                        {save.isPending ? "Turning on…" : "Turn on backups"}
                    </Button>
                )}
            </footer>
        </form>
    )
}
