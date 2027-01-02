import {
    Button,
    Drawer,
    DrawerContent,
    DrawerTitle,
    Popover,
    PopoverContent,
    PopoverTrigger,
} from "@kam/ui"
import { FileText } from "@kam/ui/icons"
import { useState, type RefObject } from "react"
import { useNarrowPanel } from "../../hooks/useNarrowPanel"
import { usePanel } from "./context"
import { DescriptionPost } from "./DescriptionPost"

/**
 * Stands for the description once it has scrolled out of sight, at the end of the tabs row. It opens the whole
 * description over the feed, as wide as the column and at most 60% of its height, where it can be read and edited
 * without moving the scroll; an empty one opens to be written. On a phone, where the feed is short, it opens as a
 * sheet from the bottom.
 */
export function DescriptionButton({
    shown,
    row,
    feed,
}: {
    shown: boolean
    /** The tabs row, which the overlay hangs from. */
    row: HTMLDivElement | null
    feed: RefObject<HTMLDivElement | null>
}) {
    const { detail, canEdit } = usePanel()
    const [height, setHeight] = useState<number>()
    const [sheet, setSheet] = useState(false)
    const phone = useNarrowPanel()
    if (!detail || !shown) return null
    const empty = !detail.description.trim()
    if (empty && !canEdit) return null
    const title = empty ? "Add a description" : "Show the description"
    if (phone)
        return (
            <>
                <Button
                    variant="ghost"
                    size="sm"
                    className="ml-auto"
                    title={title}
                    onClick={() => setSheet(true)}
                >
                    <FileText size={14} aria-hidden />
                    Details
                </Button>
                <Drawer open={sheet} onOpenChange={setSheet}>
                    <DrawerContent aria-label="Description">
                        <DrawerTitle className="sr-only">Description</DrawerTitle>
                        <div className="slim-scrollbar min-h-0 overflow-y-auto pb-4">
                            <DescriptionPost overlay writing={empty} />
                        </div>
                    </DrawerContent>
                </Drawer>
            </>
        )
    return (
        <Popover
            onOpenChange={(open) => {
                if (open && feed.current) setHeight(Math.round(feed.current.clientHeight * 0.6))
            }}
        >
            <PopoverTrigger
                render={<Button variant="ghost" size="sm" className="ml-auto" title={title} />}
            >
                <FileText size={14} aria-hidden />
                Details
            </PopoverTrigger>
            <PopoverContent
                anchor={row}
                align="start"
                sideOffset={2}
                className="z-60 w-(--anchor-width) p-0"
                style={{ maxHeight: height }}
                aria-label="Description"
            >
                <DescriptionPost overlay writing={empty} />
            </PopoverContent>
        </Popover>
    )
}
