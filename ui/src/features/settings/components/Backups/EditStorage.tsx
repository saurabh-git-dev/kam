import type { Settings, StorageInput } from "@kam/api"
import { useState } from "react"
import { useMutation } from "@tanstack/react-query"
import { Button, DialogTitle } from "@kam/ui"
import { saveBackupsOptions, testBackupStorageOptions } from "../../../../shared/api/hooks/settings"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { useChange } from "../../hooks/useSettings"
import { Fields } from "../Kit/Dialog"
import { saving } from "./runs"
import { emptyStorage, Permissions, StorageFields, type Storage } from "./StorageFields"

function label(testing: boolean, storing: boolean) {
    if (testing) return "Testing…"
    return storing ? "Saving…" : "Test and save"
}

/** Changes where backups go. kam tests it before it saves. */
export function EditStorage({ saved, onClose }: { saved: Settings; onClose: () => void }) {
    const [database, setDatabase] = useState<Storage>(saved.database ?? emptyStorage)
    const [same, setSame] = useState(saved.filesSameStorage)
    const [files, setFiles] = useState<Storage>(saved.files ?? emptyStorage)
    const save = useChange(saveBackupsOptions(), onClose)
    const test = useMutation(testBackupStorageOptions())
    const tried = useMutation({
        mutationFn: async () => {
            await test.mutateAsync({ purpose: "database", storage: database as StorageInput })
            if (!same) await test.mutateAsync({ purpose: "files", storage: files as StorageInput })
        },
        onSuccess: () =>
            save.mutate(
                saving(saved, { database, filesSameStorage: same, files: same ? null : files }),
            ),
    })
    const changed =
        <T,>(set: (next: T) => void) =>
        (next: T) => {
            tried.reset()
            set(next)
        }
    return (
        <form
            onSubmit={(event) => {
                event.preventDefault()
                tried.mutate()
            }}
        >
            <DialogTitle>Backup storage</DialogTitle>
            <Fields>
                <StorageFields value={database} onChange={changed(setDatabase)} />
                <label className="flex items-center gap-2 text-sm font-normal [&>input]:m-0 [&>input]:w-auto">
                    <input
                        type="checkbox"
                        checked={same}
                        onChange={(event) => changed(setSame)(event.target.checked)}
                    />
                    File backups go here too, in the folder files/
                </label>
                {!same && (
                    <fieldset>
                        <legend className="mb-1">Storage for file backups</legend>
                        <StorageFields value={files} onChange={changed(setFiles)} />
                    </fieldset>
                )}
                <Permissions />
            </Fields>
            <ErrorText error={tried.error ?? save.error} className="wrap-break-word" />
            <footer>
                <Button type="button" variant="outline" onClick={onClose}>
                    Cancel
                </Button>
                <Button type="submit" disabled={tried.isPending || save.isPending}>
                    {label(tried.isPending, save.isPending)}
                </Button>
            </footer>
        </form>
    )
}
