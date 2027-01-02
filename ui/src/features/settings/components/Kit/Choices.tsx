import { Segmented, SegmentedItem, Tabs, TabsList, TabsTrigger } from "@kam/ui"
import { useState, type ReactNode } from "react"

/** One setting picked out of a few, side by side, with what it is and where its value comes from. */
export function ChoiceRow<T extends string>({
    name,
    about,
    options,
    value,
    disabled,
    onChange,
    aside,
}: {
    name: string
    about?: ReactNode
    options: readonly (readonly [T, string])[]
    value: T | undefined
    disabled?: boolean
    onChange: (value: T) => void
    /** Shown under the choice, such as "Default" or a Reset button. */
    aside?: ReactNode
}) {
    return (
        <div
            data-slot="choice-row"
            className="flex flex-wrap items-center justify-between gap-x-5 gap-y-2 px-4 py-3 [&+&]:border-t"
        >
            <div className="min-w-0">
                {name}
                {about && <small className="mt-px block text-xs text-ink-faint">{about}</small>}
            </div>
            <div className="flex items-center gap-3">
                {aside}
                <Segmented
                    aria-label={name}
                    value={value ? [value] : []}
                    disabled={disabled}
                    onValueChange={([one]) => one && onChange(one as T)}
                >
                    {options.map(([id, label]) => (
                        <SegmentedItem key={id} value={id}>
                            {label}
                        </SegmentedItem>
                    ))}
                </Segmented>
            </div>
        </div>
    )
}

/** Rows of settings in one card. */
export function Rows({ children }: { children: ReactNode }) {
    return <div className="overflow-hidden rounded-xl border bg-panel">{children}</div>
}

export type Tab = { id: string; label: string; content: ReactNode }

/** A page of several parts, one tab each, the chosen one kept in ?tab= so a link opens it. */
export function Tabbed({ label, tabs }: { label: string; tabs: Tab[] }) {
    const asked = new URLSearchParams(location.search).get("tab")
    const [tab, setTab] = useState(tabs.find((one) => one.id === asked)?.id ?? tabs[0]?.id)
    const shown = tabs.find((one) => one.id === tab) ?? tabs[0]
    return (
        <>
            {tabs.length > 1 && (
                <Tabs
                    value={tab}
                    onValueChange={(value) => {
                        const id = String(value)
                        setTab(id)
                        history.replaceState(history.state, "", location.pathname + "?tab=" + id)
                    }}
                >
                    <TabsList
                        variant="line"
                        aria-label={label}
                        className="mb-5 w-full justify-start overflow-x-auto border-b border-line"
                    >
                        {tabs.map((one) => (
                            <TabsTrigger key={one.id} value={one.id} className="flex-none px-3">
                                {one.label}
                            </TabsTrigger>
                        ))}
                    </TabsList>
                </Tabs>
            )}
            {shown?.content}
        </>
    )
}
