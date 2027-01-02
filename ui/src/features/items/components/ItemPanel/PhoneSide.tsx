import { Button } from "@kam/ui"
import { ChevronDown, ChevronRight } from "@kam/ui/icons"
import { useState } from "react"
import { Side } from "./Side"

/**
 * The side column on a phone, at the end of the feed's scroll: folded, so the newest entry stays at the end of the
 * feed, and opened in place to read or change the properties and sections.
 */
export function PhoneSide() {
    const [open, setOpen] = useState(false)
    return (
        <section aria-label="Details" data-item-side className="-mx-3 border-t border-line">
            <Button
                variant="ghost"
                className="w-full justify-start rounded-none px-3"
                aria-expanded={open}
                onClick={() => setOpen(!open)}
            >
                {open ? <ChevronDown aria-hidden /> : <ChevronRight aria-hidden />}
                Properties
            </Button>
            {open && <Side />}
        </section>
    )
}
