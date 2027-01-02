import type { ReactNode } from "react"
import { lineLook } from "./styles"

/**
 * One event of the feed on its timeline. A tap focuses it, so a touch screen gets its full colours back as a hover
 * does. A loud one, such as a change of status, is never faded.
 */
export function EventRow({ children, loud }: { children: ReactNode; loud?: boolean }) {
    return (
        <li data-event data-loud={loud || undefined} tabIndex={-1} className={lineLook}>
            <div className="min-w-0 flex-1">{children}</div>
        </li>
    )
}
