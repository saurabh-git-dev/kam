import type { Settings, StorageInput } from "@kam/api"
import { useState, type FormEvent } from "react"
import { useMutation } from "@tanstack/react-query"
import {
    Button,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from "@kam/ui"
import { saveBackupsOptions, testBackupStorageOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useSettingsChange } from "../../hooks/useSettingsChange"
import { Fields } from "../Kit/Dialog"
import { SwitchRow } from "../Kit/Inputs"
import { BackupNote } from "./BackupNote"
import { saving } from "./runs"
import { emptyStorage, Permissions, StorageFields, type Storage } from "./StorageFields"
import { productName } from "../../../../shared/lib/product"

export function SetUp({ saved, onClose }: { saved: Settings; onClose: () => void }) {
    const [step, setStep] = useState<"where" | "what">("where")
    const [storage, setStorage] = useState<Storage>(emptyStorage)
    const [files, setFiles] = useState(!!saved.fileStorage)
    const tried = useMutation({
        ...testBackupStorageOptions(),
        onSuccess: () => setStep("what"),
    })
    const save = useSettingsChange(saveBackupsOptions(), onClose)
    const submit = (event: FormEvent) => {
        event.preventDefault()
        if (step === "where")
            return tried.mutate({ purpose: "database", storage: storage as StorageInput })
        save.mutate(
            saving(saved, {
                databaseOn: true,
                filesOn: files,
                filesSameStorage: true,
                database: storage,
            }),
        )
    }
    return (
        <form onSubmit={submit} className="contents">
            <DialogHeader>
                <DialogTitle>Set up backups</DialogTitle>
                <DialogDescription>Step {step === "where" ? "1" : "2"} of 2</DialogDescription>
            </DialogHeader>
            <DialogBody>
                {step === "where" ? (
                    <Fields>
                        <p className="text-sm text-ink-faint">
                            Where {productName} keeps the backups: any S3-compatible storage, such
                            as AWS, MinIO, Cloudflare R2 or Backblaze.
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
                        <BackupNote />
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
                        <p className="text-sm text-ink-faint">
                            {productName} backs up every 12 hours and keeps backups for 14 days. You
                            can change that later.
                        </p>
                    </Fields>
                )}
                <ErrorText error={tried.error ?? save.error} className="wrap-break-word" />
            </DialogBody>
            <DialogFooter>
                {step === "what" ? (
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
                    <Button type="submit" disabled={save.isPending}>
                        {save.isPending ? "Turning on…" : "Turn on backups"}
                    </Button>
                )}
            </DialogFooter>
        </form>
    )
}
