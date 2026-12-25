import type { Backup, CheckRestoreAnswer } from "@kam/api"
import { fullText } from "../../shared/lib/dates"
import { useEffect, useState } from "react"
import { useQuery } from "@tanstack/react-query"
import { Badge, Button } from "@kam/ui"
import { Check, TriangleAlert } from "@kam/ui/icons"
import { restoreStatusOptions } from "../../shared/api/hooks/settings"
import { Refused } from "../../shared/lib/request"
import { productName } from "../../shared/lib/product"

export type { Backup }

// The name of this kam comes to be typed before the data is replaced. Not on a new server.
export type Checked = Omit<CheckRestoreAnswer, "instance"> & { instance?: string }

export const size = (bytes: number) =>
    bytes < 1e6 ? Math.max(1, Math.round(bytes / 1e3)) + " KB" : (bytes / 1e6).toFixed(1) + " MB"

export const when = fullText

/** Only backups of older versions are encrypted, and the server says so when it reads one. */
export function PassphraseField(props: {
    error: Error | null
    value: string
    onChange: (typed: string) => void
}) {
    const asked = props.error instanceof Refused && !!props.error.fields.passphrase
    if (!asked && !props.value) return null
    return (
        <label>
            Passphrase of this backup
            <input
                type="password"
                autoComplete="off"
                required
                autoFocus
                value={props.value}
                onChange={(event) => props.onChange(event.target.value)}
            />
        </label>
    )
}

/** Shown before the backup is read too, while it is easiest to set the right key. */
export function KeyRule() {
    return (
        <p className="text-sm text-muted">
            <code>KAM_SECRET_KEY</code> on this server must be the key of the {productName} the
            backup was made on. Otherwise the keys and tokens saved in it can't be read.
        </p>
    )
}

type OtherKey = { otherKey: boolean; onOtherKey: (on: boolean) => void }

function KeyCheck({ checked, otherKey, onOtherKey }: { checked: Checked } & OtherKey) {
    if (checked.sameKey)
        return (
            <p className="flex gap-2 text-sm">
                <Check size={16} className="mt-0.5 shrink-0 text-emerald-500" />
                This server has the same key as the backup, so its saved keys and tokens work here.
            </p>
        )
    return (
        <div className="grid gap-3 rounded-lg border bg-soft p-3 text-sm">
            <div className="flex gap-2">
                <TriangleAlert size={16} className="mt-0.5 shrink-0 text-red-500" />
                <div className="grid min-w-0 gap-2">
                    <strong>This server has another key than the backup.</strong>
                    <span>
                        To keep the saved keys and tokens, set <code>KAM_SECRET_KEY</code> to the
                        key of that {productName}, restart and check the backup again.
                    </span>
                    <span>
                        Without that key they are lost: Slack, code hosts, AI, sign-in providers and
                        webhooks need theirs entered again. Codes from authenticator apps stop
                        working too. People then need a recovery code, or someone resets their
                        two-step sign-in. <code>{productName} account reset EMAIL</code> on the
                        server lets anyone back in.
                    </span>
                </div>
            </div>
            <label className="flex items-start gap-2 font-normal">
                <input
                    type="checkbox"
                    checked={otherKey}
                    onChange={(event) => onOtherKey(event.target.checked)}
                />
                Restore without the saved keys and tokens
            </label>
        </div>
    )
}

export function RestoreCheck({ checked, ...key }: { checked: Checked } & OtherKey) {
    const s = checked.summary
    const turnsOff = checked.warnings.some((w) => w.off)
    return (
        <div className="grid gap-4">
            <p className="text-sm">
                <strong>{s.instance}</strong> from {checked.origin}, made {when(checked.createdAt)}
                {checked.version && ` with ${productName} ${checked.version}`}: {s.people} people,{" "}
                {s.projects} projects, {s.items} items, {s.wikiPages} wiki pages, {s.files} files.
            </p>
            <KeyRule />
            <KeyCheck checked={checked} {...key} />
            {checked.warnings.length > 0 && (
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
            )}
            {checked.warnings.length === 0 && checked.sameKey && (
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

export const mayRestore = (checked: Checked, otherKey: boolean) =>
    (checked.sameKey || otherKey) && !checked.warnings.some((w) => w.blocks)

export function RestoreProgress({
    enterAgain,
    onRetry,
}: {
    enterAgain: boolean
    onRetry: () => void
}) {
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
                Restored. Sign in with an account from the backup.
                {enterAgain && " Root's inbox lists the keys and tokens to enter again."} Taking you
                to the sign-in page…
            </p>
        )
    return (
        <p role="status" className="text-sm text-muted">
            {p?.step || "Starting"}… This can take a few minutes. Keep this page open.
        </p>
    )
}
