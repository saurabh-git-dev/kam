import {
    Drawer,
    DrawerContent,
    DrawerTitle,
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from "@kam/ui"
import { Check } from "@kam/ui/icons"
import { useEffect, useState, type ComponentType, type ReactElement } from "react"

/** A row of a menu: something to do, a heading, or a line between groups. */
export type MenuEntry =
    | {
          label: string
          run: () => void
          checked?: boolean
          hint?: string
          danger?: boolean
          icon?: ComponentType<{ size?: number }>
      }
    | { heading: string }
    | "-"

const phoneQuery = "(max-width: 720px)"

/** Whether the screen is a phone's, so menus open as sheets from the bottom. */
export function usePhone() {
    const [phone, setPhone] = useState(() => matchMedia(phoneQuery).matches)
    useEffect(() => {
        const query = matchMedia(phoneQuery)
        const change = () => setPhone(query.matches)
        query.addEventListener("change", change)
        return () => query.removeEventListener("change", change)
    }, [])
    return phone
}

/** A menu that drops down from its button, and on a phone opens as a sheet from the bottom with large rows. Narrow suits a few short rows. */
export function ActionMenu({
    title,
    trigger,
    entries,
    narrow,
    open,
    onOpenChange,
}: {
    title: string
    trigger: ReactElement
    entries: MenuEntry[]
    narrow?: boolean
    open?: boolean
    onOpenChange?: (open: boolean) => void
}) {
    const phone = usePhone()
    const [own, setOwn] = useState(false)
    const shown = open ?? own
    const setShown = (next: boolean) => (onOpenChange ?? setOwn)(next)
    if (phone)
        return (
            <>
                <span onClickCapture={() => setShown(true)} className="contents">
                    {trigger}
                </span>
                <Drawer open={shown} onOpenChange={setShown}>
                    <DrawerContent aria-label={title}>
                        <DrawerTitle className="px-4 pt-4 pb-2 text-base font-semibold">
                            {title}
                        </DrawerTitle>
                        <div className="grid overflow-y-auto px-2 pb-4">
                            {entries.map((entry, i) =>
                                entry === "-" ? (
                                    <hr key={i} className="my-1 border-line" />
                                ) : "heading" in entry ? (
                                    <p key={i} className="px-3 pt-2 text-xs font-medium text-muted">
                                        {entry.heading}
                                    </p>
                                ) : (
                                    <button
                                        key={i}
                                        type="button"
                                        className={
                                            "flex min-h-12 items-center gap-2 rounded-md px-3 text-left text-[15px] hover:bg-soft" +
                                            (entry.danger ? " text-destructive" : "")
                                        }
                                        onClick={() => {
                                            setShown(false)
                                            entry.run()
                                        }}
                                    >
                                        {entry.icon && <entry.icon size={16} />}
                                        <span className="flex-1">{entry.label}</span>
                                        {entry.hint && (
                                            <span className="text-xs text-muted">{entry.hint}</span>
                                        )}
                                        {entry.checked && <Check size={16} aria-label="Chosen" />}
                                    </button>
                                ),
                            )}
                        </div>
                    </DrawerContent>
                </Drawer>
            </>
        )
    return (
        <DropdownMenu open={shown} onOpenChange={setShown}>
            <DropdownMenuTrigger render={trigger} />
            <DropdownMenuContent
                align="end"
                className={narrow ? "w-auto min-w-36" : "w-auto min-w-52"}
            >
                {entries.map((entry, i) =>
                    entry === "-" ? (
                        <DropdownMenuSeparator key={i} />
                    ) : "heading" in entry ? (
                        <div
                            key={i}
                            className="px-1.5 py-1 text-xs font-medium text-muted-foreground"
                        >
                            {entry.heading}
                        </div>
                    ) : (
                        <DropdownMenuItem
                            key={i}
                            variant={entry.danger ? "destructive" : "default"}
                            onClick={entry.run}
                        >
                            {entry.icon && <entry.icon />}
                            <span className="flex-1">{entry.label}</span>
                            {entry.hint && <span className="text-xs text-muted">{entry.hint}</span>}
                            {entry.checked && <Check aria-label="Chosen" />}
                        </DropdownMenuItem>
                    ),
                )}
            </DropdownMenuContent>
        </DropdownMenu>
    )
}
