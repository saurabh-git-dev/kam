import type { ReactNode } from "react"
import { Button, DialogSection } from "@kam/ui"
import { fieldsOf } from "../../fieldsOf"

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
            className="grid gap-2.5 rounded-lg border border-[color-mix(in_srgb,var(--k-bad)_45%,var(--k-line))] px-3.5 py-3 [&_ul]:list-disc [&_ul]:pl-4.5"
            onSubmit={(event) => onSubmit(fieldsOf(event))}
        >
            <strong>{title}</strong>
            {children}
            <div className="flex justify-end gap-2">
                <Button type="button" variant="secondary" autoFocus onClick={onCancel}>
                    Cancel
                </Button>
                <Button type="submit" variant="danger" disabled={busy}>
                    {action}
                </Button>
            </div>
        </form>
    )
}

/** One section of the person dialog, with its heading, a line about it and any action beside them. */
export function Part({
    title,
    description,
    action,
    children,
}: {
    title: string
    description: string
    action?: ReactNode
    children: ReactNode
}) {
    return (
        <DialogSection title={title} description={description} action={action} className="gap-3">
            {children}
        </DialogSection>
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
                    Username <span className="font-normal text-ink-faint">(optional)</span>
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
