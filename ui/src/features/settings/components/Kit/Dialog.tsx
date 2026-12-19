import { Fragment, useState, type ReactNode } from "react"
import { Dialog, DialogContent, cn } from "@kam/ui"

// The dialogs of the settings and of other pages that use them. Forms, fieldsets and footers inside are laid out here,
// so the parts only write what they hold. A tall dialog scrolls inside, and it fits a phone 390 px wide.
const look = cn(
    "max-h-[calc(100dvh-2rem)] gap-4 overflow-y-auto **:data-[slot=switch-row]:p-0 sm:max-w-md sm:data-wide:max-w-155 [&_[data-slot=list]_[data-slot=switch-row]]:px-3.5 [&_[data-slot=list]_[data-slot=switch-row]]:py-2.5 [&_code]:wrap-anywhere [&_fieldset]:grid [&_fieldset]:min-w-0 [&_fieldset]:gap-3 [&_fieldset]:border-t [&_fieldset]:pt-3.5 [&_footer]:flex [&_footer]:flex-wrap [&_footer]:justify-end [&_footer]:gap-2 [&_form]:grid [&_form]:min-w-0 [&_form]:gap-3 [&_legend]:float-left [&_legend]:font-semibold [&_small]:text-xs [&_small]:font-normal [&_small]:text-muted-foreground **:[[role=alert]]:p-0",
)

/** A dialog that keeps what it showed while it closes, so it does not go empty first. */
export function Popup<T>({
    value,
    wide,
    onClose,
    children,
}: {
    value: T | null | undefined
    /** As wide as the window for a new work item. */
    wide?: boolean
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
            <DialogContent className={look} data-wide={wide || undefined}>
                {shown.value && <Fragment key={shown.times}>{children(shown.value)}</Fragment>}
            </DialogContent>
        </Dialog>
    )
}

/** The fields of a long form in a dialog. They scroll, so its title and its buttons stay in view. */
export const Fields = ({ children }: { children: ReactNode }) => (
    <div className="-mx-4 grid max-h-[min(60dvh,34rem)] gap-3 overflow-y-auto px-4 py-1">
        {children}
    </div>
)
