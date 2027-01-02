// Which projects a person keeps in their sidebar, and in what order, saved on their account: pinned ones first, then
// the rest in the order they dragged them to, without the ones they hid. Each list holds project ids, so a renamed key
// keeps its place.
import type { Sidebar } from "@kam/api"
import { usePreferencesQuery, useSavePreferences } from "../../shared/api/hooks/preferences"

type Listed = { id: string }

const without = (list: string[] | undefined, id: string) => (list ?? []).filter((one) => one !== id)

/** The projects in sidebar order: pinned first, then by the saved order, then as the list gives them. */
export function inSidebarOrder<P extends Listed>(projects: P[], sidebar: Sidebar) {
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

export function useSidebarProjects(enabled = true) {
    const saved = usePreferencesQuery(enabled).data?.preferences.layout?.sidebar ?? {}
    const save = useSavePreferences()
    // Until the change is saved and read again, the sidebar shows it already, so a drop doesn't jump back.
    const sidebar: Sidebar = save.isPending
        ? { ...saved, ...save.variables.layout?.sidebar }
        : saved
    const change = (patch: Sidebar) => save.mutate({ layout: { sidebar: patch } })
    return {
        sidebar,
        problem: save.error,
        isPinned: (id: string) => !!sidebar.pinned?.includes(id),
        isHidden: (id: string) => !!sidebar.hidden?.includes(id),
        pin: (id: string, on: boolean) =>
            change({ pinned: [...without(sidebar.pinned, id), ...(on ? [id] : [])] }),
        hide: (id: string, on: boolean) =>
            change({
                hidden: [...without(sidebar.hidden, id), ...(on ? [id] : [])],
                pinned: on ? without(sidebar.pinned, id) : sidebar.pinned,
            }),
        /** Puts one project before another, or last, among those shown in that order. */
        move: (shown: Listed[], id: string, before: string | undefined) => {
            const ids = without(
                shown.map((project) => project.id),
                id,
            )
            ids.splice(before === undefined ? ids.length : ids.indexOf(before), 0, id)
            change({ order: ids })
        },
    }
}

export type SidebarProjects = ReturnType<typeof useSidebarProjects>
