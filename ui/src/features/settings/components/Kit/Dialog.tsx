import { Fragment, useState, type ReactNode } from "react"
import { Dialog, DialogContent, cn } from "@kam/ui"

// Fieldsets and lists inside are laid out here, so the parts only write what they hold. A part is a DialogHeader, a
// DialogBody and a DialogFooter; a form around them takes no room of its own (`contents`), so only the body scrolls.
const look = cn(
    "**:data-[slot=switch-row]:p-0 [&_[data-slot=list]_[data-slot=switch-row]]:px-3.5 [&_[data-slot=list]_[data-slot=switch-row]]:py-2.5 [&_code]:wrap-anywhere [&_fieldset]:grid [&_fieldset]:min-w-0 [&_fieldset]:gap-3 [&_fieldset]:border-t [&_fieldset]:pt-3.5 [&_legend]:float-left [&_legend]:font-semibold [&_small]:text-xs [&_small]:font-normal [&_small]:text-ink-faint **:[[role=alert]:not([data-slot])]:p-0",
)

/** A dialog that keeps what it showed while it closes, so it does not go empty first. */
export function Popup<T>({
    value,
    wide,
    size,
    onClose,
    children,
}: {
    value: T | null | undefined
    wide?: boolean
    /** Wins over wide, such as lg for an edit dialog with sections. */
    size?: (value: T) => "sm" | "md" | "lg"
    onClose: () => void
    children: (value: T) => ReactNode
}) {
    const [shown, setShown] = useState({ value, open: !!value, times: 0 })
    // Every opening starts a new form, also when the last one is still closing.
    if (!!value !== shown.open || (value && value !== shown.value))
        setShown({
            value: value || shown.value,
            open: !!value,
            times: value && !shown.open ? shown.times + 1 : shown.times,
        })
    return (
        <Dialog open={!!value} onOpenChange={(next) => !next && onClose()}>
            <DialogContent
                className={look}
                size={(shown.value && size?.(shown.value)) || (wide ? "md" : "sm")}
            >
                {shown.value && <Fragment key={shown.times}>{children(shown.value)}</Fragment>}
            </DialogContent>
        </Dialog>
    )
}

/** Fields that belong together, inside a dialog's body. */
export const Fields = ({ children }: { children: ReactNode }) => (
    <div className="grid gap-4">{children}</div>
)
