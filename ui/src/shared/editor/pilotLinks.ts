const wikiLink = /^wiki:([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})$/
const commentLink = /^comment:(([A-Z][A-Z0-9]{0,19})-\d+)\/(\d+)$/

/** Where in the app a link that Pilot wrote leads: a wiki page or one comment of a work item. */
export function pilotPath(href: string): string | undefined {
    const page = wikiLink.exec(href)?.[1]
    if (page) return "/wiki?page=" + page
    const said = commentLink.exec(href)
    if (said) return `/projects/${said[2]}?item=${said[1]}&tab=comments#comment-${said[3]}`
}
