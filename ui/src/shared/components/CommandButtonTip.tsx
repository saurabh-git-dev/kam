import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import type { ReactElement } from "react"
import { Command } from "@kam/ui/icons"
import { useShortcutKeys } from "../keyboard/keyMap"
import { KeyCaps } from "./KeyCaps"

/** The command menu's button with its tooltip. The code of tooltips loads after the first screen. */
export function CommandButtonTip({ title, button }: { title: string; button: ReactElement }) {
    const keys = useShortcutKeys("command-menu")
    return (
        <Tooltip delay={250}>
            <TooltipTrigger render={button}>
                <Command size={16} />
            </TooltipTrigger>
            <TooltipContent>
                {title} <KeyCaps keys={keys} />
            </TooltipContent>
        </Tooltip>
    )
}
