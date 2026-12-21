import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import type { ReactElement } from "react"
import { Search } from "@kam/ui/icons"

const mac = /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent)

/** The command menu's button with its tooltip. The code of tooltips loads after the first screen. */
export function CommandButtonTip({ title, button }: { title: string; button: ReactElement }) {
    return (
        <Tooltip delay={250}>
            <TooltipTrigger render={button}>
                <Search size={16} />
            </TooltipTrigger>
            <TooltipContent>
                {title} <kbd className="ml-1 opacity-70">{mac ? "⌘K" : "Ctrl K"}</kbd>
            </TooltipContent>
        </Tooltip>
    )
}
