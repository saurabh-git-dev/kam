import { ColorSwatches, IconButton, Popover, PopoverContent, PopoverTrigger } from "@kam/ui"
import { WorkflowIcon } from "@kam/ui/workflow"
import { useState } from "react"
import { IconPicker } from "./IconPicker"

/**
 * The icon and colour of a status, a label or a board column: a square button that shows both, and a popover with
 * the colours at the top and the icons under them. Picking an icon closes it; picking a colour keeps it open.
 */
export function IconColorButton({
    icon,
    color,
    colors,
    label = "Icon and colour",
    custom = false,
    onIcon,
    onColor,
}: {
    icon: string | undefined
    color: string | undefined
    colors: readonly string[]
    label?: string
    /** Offer any colour as well, through the browser's colour field. */
    custom?: boolean
    onIcon: (icon: string) => void
    onColor: (color: string) => void
}) {
    const [open, setOpen] = useState(false)
    return (
        <Popover open={open} onOpenChange={setOpen}>
            <PopoverTrigger
                render={<IconButton type="button" variant="secondary" size="md" label={label} />}
            >
                <WorkflowIcon icon={icon} color={color} size={16} />
            </PopoverTrigger>
            <PopoverContent align="start" className="grid w-88 gap-3">
                <ColorSwatches colors={colors} value={color} custom={custom} onChange={onColor} />
                <IconPicker
                    value={icon ?? ""}
                    color={color}
                    choose={(next) => {
                        onIcon(next)
                        setOpen(false)
                    }}
                />
            </PopoverContent>
        </Popover>
    )
}
