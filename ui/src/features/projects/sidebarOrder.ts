// The order of the projects in a person's sidebar, apart from the hook that saves it, so the first screen can draw
// the sidebar without loading what changes it.
import type { Sidebar } from "@kam/api"

/** The projects in sidebar order: pinned first, then by the saved order, then as the list gives them. */
export function inSidebarOrder<P extends { id: string }>(projects: P[], sidebar: Sidebar) {
    const pinned = sidebar.pinned ?? []
    const order = sidebar.order ?? []
    const rank = (id: string) => (order.includes(id) ? order.indexOf(id) : order.length)
    return projects
        .filter((project) => !sidebar.hidden?.includes(project.id))
        .toSorted(
            (a, b) =>
                Number(!pinned.includes(a.id)) - Number(!pinned.includes(b.id)) ||
                rank(a.id) - rank(b.id),
        )
}
