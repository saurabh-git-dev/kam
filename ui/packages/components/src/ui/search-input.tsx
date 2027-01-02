import * as React from "react"
import { Search } from "../icons"
import { cn } from "../lib/utils"
import { Input } from "./input"

/**
 * A search field: the magnifier inside the field's own box, one border and one focus ring. `size` sm is the toolbar
 * height; `bare` drops the box, for a search that heads a menu and has the menu's border around it; the menu's own
 * close button stands in for the browser's clear button.
 */
function SearchInput({
    className,
    size = "md",
    bare,
    hidden,
    ...props
}: Omit<React.ComponentProps<typeof Input>, "size" | "type"> & {
    size?: "sm" | "md"
    bare?: boolean
}) {
    return (
        <div
            data-slot="search-input"
            hidden={hidden}
            className={cn("relative flex min-w-0 items-center", className)}
        >
            <Search
                aria-hidden
                size={bare ? 16 : 14}
                className={cn(
                    "pointer-events-none absolute text-ink-faint",
                    bare ? "left-0" : "left-2.5",
                )}
            />
            <Input
                type="search"
                className={cn(
                    "m-0",
                    size === "sm" ? "h-ctl-sm" : "h-ctl",
                    bare
                        ? "rounded-none border-0 bg-transparent pr-0 pl-6 shadow-none focus-visible:shadow-none [&::-webkit-search-cancel-button]:hidden"
                        : "pl-8",
                )}
                {...props}
            />
        </div>
    )
}

export { SearchInput }
