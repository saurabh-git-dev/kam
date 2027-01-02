/** What everyone who sets backups up has to know about the files they get. */
export function BackupNote() {
    return (
        <div className="grid gap-2 text-sm text-ink-faint">
            <p>
                Backup files are not encrypted: anyone who can read the storage can read the items,
                comments and pages in them. Keep the bucket private, and turn on its server-side
                encryption.
            </p>
            <p>
                Saved keys and tokens stay locked with <code>KAM_SECRET_KEY</code>, which is not in
                the backups. Keep that key somewhere safe, apart from them. Without it, a restore
                can't read the saved keys and tokens.
            </p>
        </div>
    )
}
