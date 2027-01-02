import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import type { ReactElement } from "react"
import { Search } from "@kam/ui/icons"
import { keysText } from "../keyboard/keys"
import { useShortcutKeys } from "../keyboard/keyMap"

/** The command menu's button with its tooltip. The code of tooltips loads after the first screen. */
export function CommandButtonTip({ title, button }: { title: string; button: ReactElement }) {
    const keys = useShortcutKeys("command-menu")
    return (
        <Tooltip delay={250}>
            <TooltipTrigger render={button}>
                <Search size={16} />
            </TooltipTrigger>
            <TooltipContent>
                {title} <kbd className="ml-1 opacity-70">{keysText(keys)}</kbd>
            </TooltipContent>
        </Tooltip>
    )
}
