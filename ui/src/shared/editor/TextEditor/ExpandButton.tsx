import { Tooltip, TooltipContent, TooltipTrigger } from "@kam/ui"
import { Maximize2 } from "@kam/ui/icons"
import { KeyCaps } from "../../components/KeyCaps"
import { useShortcutKeys } from "../../keyboard/keyMap"
import { iconButton } from "./chrome"

/** Makes a comment box large, in a window of its own. */
export function ExpandButton({ expand }: { expand: () => void }) {
    const keys = useShortcutKeys("editor-expand")
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <button
                        type="button"
                        className={iconButton}
                        aria-label="Expand"
                        onClick={expand}
                    />
                }
            >
                <Maximize2 />
            </TooltipTrigger>
            <TooltipContent>
                Expand <KeyCaps keys={keys} />
            </TooltipContent>
        </Tooltip>
    )
}
