import type { ReactNode } from "react"
import { lineLook } from "./styles"

/**
 * One event of the feed on its timeline. A tap focuses it, so a touch screen gets its full colours back as a hover
 * does.
 */
export function EventRow({ children }: { children: ReactNode }) {
    return (
        <li data-event tabIndex={-1} className={lineLook}>
            <div className="min-w-0 flex-1">{children}</div>
        </li>
    )
}
