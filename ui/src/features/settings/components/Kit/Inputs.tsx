import type { ReactNode } from "react"
import { buttonVariants, Switch } from "@kam/ui"
import { CopyText } from "../../../../shared/components/linked"
import { covers, useMe } from "../../../../shared/lib/me"
import { useRoles } from "../../hooks/useSettings"

export function SwitchRow({
    name,
    about,
    checked,
    disabled,
    onChange,
}: {
    name: string
    about: string
    checked: boolean
    disabled?: boolean
    onChange: (on: boolean) => void
}) {
    return (
        <label
            data-slot="switch-row"
            className="flex items-center justify-between gap-5 px-4 py-3 [&+&]:border-t"
        >
            <span className="min-w-0">
                {name}
                <small className="mt-px block text-xs font-normal text-muted">{about}</small>
            </span>
            <Switch checked={checked} disabled={disabled} onCheckedChange={onChange} />
        </label>
    )
}

export function CopyField({
    label,
    value,
    hidden,
}: {
    label: string
    value: string
    hidden?: boolean
}) {
    return (
        <label className="grid gap-1">
            {!hidden && label}
            <span className="flex items-center gap-2">
                <input
                    readOnly
                    value={value}
                    aria-label={label}
                    className="mt-0"
                    onFocus={(event) => event.target.select()}
                />
                <CopyText
                    label={"Copy " + label.toLowerCase()}
                    text={() => value}
                    className={buttonVariants({ variant: "outline", size: "icon" })}
                />
            </span>
        </label>
    )
}

/** kam does not keep the link, so it is shown once. */
export function LinkToGive({ link, who }: { link: string; who: string }) {
    return (
        <Given>
            <p>
                Give this link to <strong>{who}</strong>. It works once and is shown only now.
            </p>
            <CopyField label="Password link" hidden value={link} />
        </Given>
    )
}

export function Given({ children }: { children: ReactNode }) {
    return (
        <div
            role="status"
            className="mb-3.5 grid gap-2 rounded-lg border border-[color-mix(in_srgb,var(--link)_45%,var(--border))] bg-[color-mix(in_srgb,var(--link)_8%,transparent)] px-3.5 py-3"
        >
            {children}
        </div>
    )
}

/** Nobody gives more than they have. */
export function RoleSelect({
    value,
    label,
    none,
    root,
    disabled,
    onChange,
}: {
    value: string
    label: string
    none?: string
    root?: boolean
    disabled?: boolean
    onChange: (role: string) => void
}) {
    const roles = useRoles()
    const me = useMe()
    const shown = (roles.data ?? []).filter(
        (one) =>
            one.kind === "instance" &&
            (one.id === value || (covers(me.data, one.permissions) && (root || one.id !== "root"))),
    )
    return (
        <select
            aria-label={label}
            value={value}
            className="mt-0"
            disabled={disabled || !roles.data}
            onChange={(event) => onChange(event.target.value)}
        >
            {(none || !value) && (
                <option value="" disabled={!none}>
                    {none ?? "Choose a role"}
                </option>
            )}
            {shown.map((one) => (
                <option key={one.id} value={one.id}>
                    {one.name}
                </option>
            ))}
        </select>
    )
}
