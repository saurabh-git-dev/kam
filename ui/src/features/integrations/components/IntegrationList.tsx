import type { ComponentType } from "react"
import { ChevronRight } from "@kam/ui/icons"
import { AppLink } from "../../../shared/components/AppLink"
import { LastErrorNote } from "../../settings/LastError"
import { StatusIcon } from "../../settings/SettingsParts"
import { productName } from "../../../shared/lib/product"

export type Integration = {
    id: string
    label: string
    Icon: ComponentType<{ size?: number }>
    active: boolean
    text: string
    /** The integrations whose last error this row shows. */
    errors: string[]
    href: string
}

/** Every integration, each a link to its page, with whether it is active as an icon. */
export function IntegrationList({ rows }: { rows: Integration[] }) {
    return (
        <>
            <h2 className="text-lg font-semibold">Integrations</h2>
            <p className="mb-4 text-muted">
                Other services that {productName} works with. You can also link your own accounts
                there.
            </p>
            <ul
                aria-label="Integrations"
                className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel"
            >
                {rows.map(({ id, label, Icon, active, text, errors, href }) => (
                    <li key={id}>
                        <AppLink href={href} className="flex items-center gap-3 p-4 hover:bg-soft">
                            <span className="rounded-lg border border-line p-2">
                                <Icon size={20} />
                            </span>
                            <span className="min-w-0 flex-1">
                                <strong>{label}</strong>
                                <span className="block text-xs text-muted">{text}</span>
                            </span>
                            <LastErrorNote of={errors} />
                            <StatusIcon
                                tone={active ? "ok" : "off"}
                                label={active ? "Active" : "Inactive"}
                            />
                            <ChevronRight size={15} aria-hidden className="text-muted" />
                        </AppLink>
                    </li>
                ))}
            </ul>
        </>
    )
}
