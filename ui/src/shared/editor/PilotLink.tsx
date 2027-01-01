import type { ReactNode } from "react"
import { AppLink } from "../components/AppLink"
import { safeLink } from "../lib/safeLink"
import { pilotPath } from "./pilotLinks"

// Text from Pilot can be steered by what it read, so its links show where they lead. Nothing loads by itself but the
// lines of code its links point to, read with the reader's own access at the code host.
/**
 * The host and the repository of a link to a line of code, when its text names that same file. The whole address is long and
 * says no more than that. Any other text gets the whole address.
 */
function codePlace(href: string, text: string) {
    const url = URL.parse(href)
    const found =
        url &&
        !url.search &&
        !url.username &&
        /^\/(.+?)\/(?:-\/blob|blob|src\/commit)\/[0-9a-f]{7,64}\/(.+)$/.exec(url.pathname)
    if (!found) return
    const line = /^#L(\d+)/.exec(url.hash)?.[1]
    if (url.hash && !line) return
    // A range such as file.js:12–17 starts at the line of the link.
    const named = text
        .trim()
        .replace(/:(\d+)(?:\s*[-–]\s*\d+)?$/, (all, at) => (at === line ? "" : all))
    const file = "/" + found[2]
    return named && file.endsWith("/" + named) ? url.host + "/" + found[1] : undefined
}

export function PilotLink({
    href,
    text,
    children,
}: {
    href: string
    text: string
    children: ReactNode
}) {
    const inApp = pilotPath(href)
    if (inApp) return <AppLink href={inApp}>{children}</AppLink>
    if (!safeLink(href)) return children
    return (
        <a href={href} rel="noopener noreferrer nofollow" target="_blank" data-unchecked>
            {children}
            {text !== href && " (" + (codePlace(href, text) ?? href) + ")"}
        </a>
    )
}
