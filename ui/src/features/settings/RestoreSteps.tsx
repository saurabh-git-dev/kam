import type { Backup, CheckRestoreAnswer } from "@kam/api"
import { fullText } from "../../shared/lib/dates"
import { useEffect, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Badge, Button } from "@kam/ui"
import { TriangleAlert } from "@kam/ui/icons"
import { restoreStatusOptions } from "../../shared/api/hooks/settings"

// What the restore on a new server and the one under Settings → Backups share.

export type { Backup }

// The name of this kam comes to be typed before the data is replaced. Not on a new server.
export type Checked = Omit<CheckRestoreAnswer, "instance"> & { instance?: string }

export const size = (bytes: number) =>
    bytes < 1e6 ? Math.max(1, Math.round(bytes / 1e3)) + " KB" : (bytes / 1e6).toFixed(1) + " MB"

export const when = fullText

/** What is in the backup, and what will not work the same on this server. */
export function RestoreCheck({ checked }: { checked: Checked }) {
    const s = checked.summary
    const turnsOff = checked.warnings.some((w) => w.off)
    return (
        <div className="grid gap-4">
            <p className="text-sm">
                <strong>{s.instance}</strong> from {checked.origin}, made {when(checked.createdAt)}:{" "}
                {s.people} people, {s.projects} projects, {s.items} items, {s.wikiPages} wiki pages,{" "}
                {s.files} files.
            </p>
            {checked.warnings.length > 0 ? (
                <ul className="grid gap-2" aria-label="Before you restore">
                    {checked.warnings.map((w, i) => (
                        <li key={i} className="flex gap-2 rounded-lg border bg-soft p-3 text-sm">
                            <TriangleAlert
                                size={16}
                                className={
                                    "mt-0.5 shrink-0 " +
                                    (w.blocks ? "text-red-500" : "text-amber-500")
                                }
                            />
                            <span className="min-w-0">
                                {w.text}
                                {(w.blocks || w.off) && (
                                    <Badge
                                        variant={w.blocks ? "destructive" : "secondary"}
                                        className="ml-2"
                                    >
                                        {w.blocks ? "Stops the restore" : "Turned off for now"}
                                    </Badge>
                                )}
                            </span>
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="text-sm text-muted">
                    Everything in it works on this server. Nothing is turned off.
                </p>
            )}
            {turnsOff && (
                <p className="text-sm text-muted">
                    What is turned off is kept. Root's password always works, and Settings → Sign-in
                    methods turns each one on again once the address, keys or email are right.
                </p>
            )}
        </div>
    )
}

/** Whether the restore may go ahead. */
export const mayRestore = (checked: Checked) => !checked.warnings.some((w) => w.blocks)

/** Follows the restore that runs in the background. When it is done, everyone signs in again. */
export function RestoreProgress({ onRetry }: { onRetry: () => void }) {
    const [since] = useState(() => Date.now())
    const status = useQuery({
        ...restoreStatusOptions(since),
        refetchInterval: (query) => (query.state.data && !query.state.data.running ? false : 1500),
    })
    const done = status.data?.done && !status.data.running
    useEffect(() => {
        if (done) {
            const later = setTimeout(() => location.assign("/login"), 2500)
            return () => clearTimeout(later)
        }
    }, [done])
    const p = status.data
    if (p && !p.running && p.error)
        return (
            <div role="alert" className="grid gap-2 text-sm">
                <p>
                    The restore did not work, and the data that was there stays:{" "}
                    <strong>{p.error}</strong>
                </p>
                <Button
                    type="button"
                    variant="outline"
                    className="justify-self-start"
                    onClick={onRetry}
                >
                    Back
                </Button>
            </div>
        )
    if (done)
        return (
            <p role="status" className="text-sm">
                Restored. Sign in with an account from the backup. Taking you to the sign-in page…
            </p>
        )
    return (
        <p role="status" className="text-sm text-muted">
            {p?.step || "Starting"}… This can take a few minutes. Keep this page open.
        </p>
    )
}
