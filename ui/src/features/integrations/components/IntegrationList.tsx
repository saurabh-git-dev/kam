import type { ComponentType } from "react"
import { ChevronRight } from "@kam/ui/icons"
import { AppLink } from "../../../shared/components/AppLink"
import { LastErrorNote, useIntegrationErrors } from "../../settings/LastError"
import { StatusWord, type Tone } from "../../settings/SettingsParts"
import { productName } from "../../../shared/lib/product"

export type Integration = {
    id: string
    label: string
    Icon: ComponentType<{ size?: number }>
    active: boolean
    text: string
    errors: string[]
    href: string
}

// An error stays until someone clears it, so only one from the last day still says the integration has an error.
const recent = 24 * 3600e3

function stateOf(active: boolean, lastError: number): { tone: Tone; word: string } {
    if (!active) return { tone: "off", word: "Not set up" }
    if (Date.now() - lastError < recent) return { tone: "warn", word: "Error" }
    return { tone: "ok", word: "Connected" }
}

export function IntegrationList({ rows }: { rows: Integration[] }) {
    const errors = useIntegrationErrors().data ?? []
    const lastError = (of: string[]) =>
        Math.max(
            0,
            ...errors
                .filter((one) => of.includes(one.integration))
                .map((one) => Date.parse(one.at)),
        )
    return (
        <>
            <h2 className="text-lg font-semibold">Integrations</h2>
            <p className="mb-4 text-ink-faint">
                Other services that {productName} works with. You can also link your own accounts
                there.
            </p>
            <ul
                aria-label="Integrations"
                className="divide-y divide-line overflow-hidden rounded-xl border border-line bg-panel"
            >
                {rows.map(({ id, label, Icon, active, text, errors: of, href }) => {
                    const state = stateOf(active, lastError(of))
                    return (
                        <li key={id}>
                            <AppLink
                                href={href}
                                className="flex items-center gap-3 p-4 hover:bg-hover"
                            >
                                <span className="rounded-lg border border-line p-2">
                                    <Icon size={20} />
                                </span>
                                <span className="min-w-0 flex-1">
                                    <strong>{label}</strong>
                                    <span className="block text-xs text-ink-faint">{text}</span>
                                </span>
                                <LastErrorNote of={of} />
                                <StatusWord tone={state.tone}>{state.word}</StatusWord>
                                <ChevronRight size={15} aria-hidden className="text-ink-faint" />
                            </AppLink>
                        </li>
                    )
                })}
            </ul>
        </>
    )
}
