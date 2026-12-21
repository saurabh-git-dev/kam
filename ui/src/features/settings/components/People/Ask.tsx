import type { ReactNode } from "react"
import { Button } from "@kam/ui"
import { fieldsOf } from "../../hooks/useSettings"

export function Ask({
    title,
    action,
    busy,
    children,
    onCancel,
    onSubmit,
}: {
    title: string
    action: string
    busy: boolean
    children: ReactNode
    onCancel: () => void
    onSubmit: (fields: Record<string, string>) => void
}) {
    return (
        <form
            aria-label={title}
            className="grid gap-2.5 rounded-lg border border-[color-mix(in_srgb,var(--destructive)_45%,var(--border))] px-3.5 py-3 [&_ul]:list-disc [&_ul]:pl-4.5"
            onSubmit={(event) => onSubmit(fieldsOf(event))}
        >
            <strong>{title}</strong>
            {children}
            <div className="flex gap-2">
                <Button type="submit" variant="destructive" disabled={busy}>
                    {action}
                </Button>
                <Button type="button" variant="outline" autoFocus onClick={onCancel}>
                    Cancel
                </Button>
            </div>
        </form>
    )
}

export function Part({
    title,
    action,
    children,
}: {
    title: string
    action?: ReactNode
    children: ReactNode
}) {
    return (
        // The tab above names it, so the title is only for screen readers.
        <section aria-label={title} className="grid gap-2">
            {action && <div className="flex justify-end">{action}</div>}
            {children}
        </section>
    )
}

export function AccountFields({
    person,
    short,
}: {
    person?: { name: string; email: string; username: string }
    /** Without the username, which the person can be given later. */
    short?: boolean
}) {
    return (
        <>
            <label>
                Name
                <input
                    name="name"
                    maxLength={120}
                    defaultValue={person?.name}
                    required
                    autoFocus={!person}
                />
            </label>
            <label>
                Email
                <input name="email" type="email" defaultValue={person?.email} required />
            </label>
            {!short && (
                <label>
                    Username <span className="font-normal text-muted">(optional)</span>
                    <input
                        name="username"
                        defaultValue={person?.username}
                        pattern="[A-Za-z0-9][A-Za-z0-9._\-]{1,39}"
                        title="2 to 40 letters, numbers, dots, dashes or underscores"
                        autoCapitalize="none"
                        spellCheck={false}
                    />
                </label>
            )}
        </>
    )
}
