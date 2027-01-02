import { PickField } from "../../../../shared/components/PickField"
import type { StorageInput } from "@kam/api"
import { More } from "../Kit/Layout"

/** A storage as the form holds it: the secret only when typed, and whether one is saved. */
export type Storage = Omit<StorageInput, "secretKey"> & { secretKey?: string; hasSecret?: boolean }

export const emptyStorage: Storage = {
    endpoint: "",
    bucket: "",
    region: "",
    prefix: "",
    addressing: "path",
    accessKey: "",
}

export function StorageFields({
    value,
    onChange,
}: {
    value: Storage
    onChange: (next: Storage) => void
}) {
    const field = (key: keyof Storage) => ({
        value: (value[key] as string) ?? "",
        onChange: (event: { target: { value: string } }) =>
            onChange({ ...value, [key]: event.target.value }),
    })
    return (
        <div className="grid gap-3 sm:grid-cols-2">
            <label className="sm:col-span-2">
                Endpoint
                <input
                    {...field("endpoint")}
                    type="url"
                    placeholder="https://s3.eu-central-1.amazonaws.com"
                    required
                />
            </label>
            <label>
                Bucket
                <input {...field("bucket")} required spellCheck={false} />
            </label>
            <label>
                Region
                <input {...field("region")} placeholder="us-east-1" spellCheck={false} />
            </label>
            <label>
                Access key
                <input {...field("accessKey")} autoComplete="off" spellCheck={false} required />
            </label>
            <label>
                Secret key
                <input
                    {...field("secretKey")}
                    type="password"
                    autoComplete="new-password"
                    placeholder={value.hasSecret ? "Saved. Type to replace it" : ""}
                    required={!value.hasSecret}
                />
            </label>
            <div className="sm:col-span-2">
                <More title="More options">
                    <div className="grid gap-3 sm:grid-cols-2">
                        <label>
                            Folder
                            <input
                                {...field("prefix")}
                                placeholder="None: the top of the bucket"
                                spellCheck={false}
                            />
                        </label>
                        <div className="grid gap-1">
                            Addressing
                            <PickField
                                label="Addressing"
                                value={field("addressing").value}
                                options={[
                                    { value: "path", label: "Path (MinIO, R2, most others)" },
                                    { value: "virtual", label: "Virtual host (AWS)" },
                                ]}
                                onChange={(addressing) => onChange({ ...value, addressing })}
                            />
                        </div>
                    </div>
                </More>
            </div>
        </div>
    )
}

export function Permissions() {
    return (
        <More title="Permissions the key needs">
            <p className="text-ink-faint">
                Only these, in this bucket and folder: write (s3:PutObject), read (s3:GetObject),
                list (s3:ListBucket) and remove (s3:DeleteObject). Create the bucket first. For file
                backups, the key of the file storage on the server also needs to list. MinIO and
                SeaweedFS take the same policy. Cloudflare R2: a token with Object Read &amp; Write,
                region "auto". Backblaze B2: a key for the bucket with listFiles, readFiles,
                writeFiles and deleteFiles. The README under "S3 permissions for backups" has a
                policy to copy.
            </p>
        </More>
    )
}
