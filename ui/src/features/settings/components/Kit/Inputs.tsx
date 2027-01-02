import { PickField } from "../../../../shared/components/PickField"
import type { ReactNode } from "react"
import { buttonVariants, Switch } from "@kam/ui"
import { CopyText } from "../../../../shared/components/CopyLink"
import { covers, useMe } from "../../../../shared/lib/me"
import { useRoles } from "../../hooks/useRoles"

export function SwitchRow({
    name,
    about,
    checked,
    disabled,
    onChange,
}: {
    name: string
    about?: string
    checked: boolean
    disabled?: boolean
    onChange: (on: boolean) => void
}) {
    return (
        // In a dialog's form, outside a list, the switch comes first and the label sits right of it.
        <label
            data-slot="switch-row"
            className="flex items-center justify-between gap-5 px-4 py-3 in-data-[slot=dialog-content]:not-in-data-[slot=list]:flex-row-reverse in-data-[slot=dialog-content]:not-in-data-[slot=list]:items-start in-data-[slot=dialog-content]:not-in-data-[slot=list]:justify-end in-data-[slot=dialog-content]:not-in-data-[slot=list]:gap-2.5 [&+&]:border-t"
        >
            <span className="min-w-0">
                {name}
                {about && (
                    <small className="mt-0.5 block text-xs font-normal text-ink-faint">
                        {about}
                    </small>
                )}
            </span>
            <Switch
                className="in-data-[slot=dialog-content]:not-in-data-[slot=list]:mt-0.5"
                checked={checked}
                disabled={disabled}
                onCheckedChange={onChange}
            />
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
            className="mb-3.5 grid gap-2 rounded-lg border border-[color-mix(in_srgb,var(--k-primary-text)_45%,var(--k-line))] bg-[color-mix(in_srgb,var(--k-primary-text)_8%,transparent)] px-3.5 py-3"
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
        <PickField
            label={label}
            value={value}
            placeholder="Choose a role"
            disabled={disabled || !roles.data}
            options={[
                ...(none ? [{ value: "", label: none }] : []),
                ...shown.map((one) => ({ value: one.id, label: one.name })),
            ]}
            onChange={onChange}
        />
    )
}
