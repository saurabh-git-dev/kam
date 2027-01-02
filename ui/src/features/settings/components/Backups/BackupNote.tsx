import { TriangleAlert } from "@kam/ui/icons"
import { More } from "../Kit/Layout"

/** What everyone who sets backups up has to know about the files they get. */
export function BackupNote() {
    return (
        <div className="grid gap-2 text-sm">
            <p className="flex items-start gap-2">
                <TriangleAlert size={14} aria-hidden className="mt-0.5 shrink-0 text-warn" />
                Backup files are not encrypted, and <code>KAM_SECRET_KEY</code> is not in them.
            </p>
            <More title="Details" className="text-ink-faint">
                <p>
                    Anyone who can read the storage can read the items, comments and pages in the
                    backups. Keep the bucket private, and turn on its server-side encryption.
                </p>
                <p>
                    Saved keys and tokens stay locked with <code>KAM_SECRET_KEY</code>. Keep that
                    key somewhere safe, apart from the backups: without it, a restore can't read the
                    saved keys and tokens.
                </p>
            </More>
        </div>
    )
}
