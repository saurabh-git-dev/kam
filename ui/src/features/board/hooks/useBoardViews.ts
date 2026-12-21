import type { View, ViewInput } from "@kam/api"
import { useEffect, useRef, useState } from "react"
import { projectsApi } from "../../../shared/api/hooks/projects"
import { copy } from "../../../shared/lib/copy"
import { readDisplay, type Display, type Layout } from "../../items/boardDisplay"
import type { BoardFilters } from "./useBoardFilters"
import type { BoardWrite } from "./useBoardMoves"
import { leaveUnread } from "./useUnreadFilter"

type Arrangement = { layout: Layout; display: Display }

/** What a view shows, in one comparable form: unsaved changes are where this differs from the saved view. */
function shape(
    layout: string,
    display: Display | string,
    search: string,
    priority: string,
    onlyMine: boolean,
) {
    const read = readDisplay(typeof display === "string" ? display : JSON.stringify(display))
    return JSON.stringify({
        layout,
        read,
        search: search.trim(),
        priority: priority || "",
        onlyMine,
    })
}

// The view as it is saved, with one thing changed, so unsaved changes on the board stay unsaved.
const saved = (view: View, change: Partial<ViewInput>): ViewInput =>
    ({
        name: view.name,
        icon: view.icon,
        visibility: view.visibility,
        layout: view.layout,
        search: view.search,
        priority: view.priority || undefined,
        onlyMine: view.onlyMine,
        display: JSON.parse(view.display || "{}"),
        ...change,
    }) as ViewInput

const viewInAddress = () => new URLSearchParams(location.search).get("view")

// The filters a link carries beside its view, by their names in the address.
const listFilters = ["cycle", "module"] as const
// The filters of several ids, by their names in the address: an older link has one.
const manyFilters = [
    ["label", "labels"],
    ["assignee", "assignees"],
    ["status", "states"],
] as const

/** The filters of the address, which a copied link carries, over those of the view it opens. */
function fromAddress(display: Display, view: View) {
    const address = new URLSearchParams(location.search)
    const shown = { ...display }
    for (const name of listFilters) if (address.has(name)) shown[name] = address.get(name)!
    for (const [name, key] of manyFilters)
        if (address.has(name)) shown[key] = address.get(name)!.split(",").filter(Boolean)
    return {
        display: shown,
        priority: address.get("priority") ?? view.priority,
        search: address.get("q") ?? view.search,
        onlyMine: address.has("mine") || view.onlyMine,
    }
}

/** Writes the board's filters into the address, so a copied link shows the same items. */
function filtersToAddress(display: Display, filters: BoardFilters) {
    const url = new URL(location.href)
    const put = (name: string, value: string | undefined) =>
        value ? url.searchParams.set(name, value) : url.searchParams.delete(name)
    for (const name of listFilters) put(name, display[name])
    for (const [name, key] of manyFilters) put(name, display[key]?.join(","))
    put("priority", filters.priority)
    put("q", filters.search.trim())
    put("mine", filters.onlyMine ? "1" : "")
    if (url.href !== location.href) history.replaceState(history.state, "", url)
}

/** Puts the open view in the address by its slug, or its id until the board has it, so a copied link opens it. */
function showInAddress(slug: string) {
    const url = new URL(location.href)
    url.searchParams.set("view", slug)
    history.replaceState(history.state, "", url)
}

/**
 * The views of a project as tabs: which is open (the address's, else the reader's own default, else the project's),
 * whether the board differs from it, and what changes views. Opening a view puts its arrangement on the board.
 */
export function useBoardViews({
    views,
    loaded,
    projectKey,
    layout,
    display,
    filters,
    setArrangement,
    write,
}: {
    views: View[]
    loaded: boolean
    projectKey: string
    layout: Layout
    display: Display
    filters: BoardFilters
    setArrangement: (arrangement: Arrangement) => void
    write: BoardWrite
}) {
    const [chosen, setChosen] = useState(viewInAddress)
    const [applied, setApplied] = useState("")
    // The view whose bar shows Save and Reset: edit mode, until Done or another view opens.
    const [editing, setEditing] = useState("")
    // Only the first view opened takes the filters of the address: the link that was opened.
    const linked = useRef(true)
    const fallback = views.find((v) => v.chosen) ?? views.find((v) => v.projectDefault) ?? views[0]
    const active = views.find((v) => v.slug === chosen || v.id === chosen) ?? fallback
    function apply(view: View) {
        const shown = readDisplay(view.display)
        const linkedTo = linked.current
            ? fromAddress(shown, view)
            : {
                  display: shown,
                  priority: view.priority,
                  search: view.search,
                  onlyMine: view.onlyMine,
              }
        linked.current = false
        setArrangement({ layout: view.layout as Layout, display: linkedTo.display })
        filters.setPriority(linkedTo.priority)
        filters.setSearch(linkedTo.search)
        filters.setOnlyMine(linkedTo.onlyMine)
        setApplied(view.id)
        // A link by id, or a view just made, shows its slug once the board has it.
        if (viewInAddress()) showInAddress(view.slug)
    }
    // A view is put on the board once when it opens, not again when the board is read again.
    useEffect(() => {
        // oxlint-disable-next-line react/set-state-in-effect -- the board takes the view when the views arrive
        if (loaded && active && applied !== active.id) apply(active)
    })
    useEffect(() => {
        if (applied) filtersToAddress(display, filters)
    }, [applied, display, filters])
    const changed =
        !!active &&
        applied === active.id &&
        shape(active.layout, active.display, active.search, active.priority, active.onlyMine) !==
            shape(layout, display, filters.search, filters.priority, filters.onlyMine)
    const inProject = { key: projectKey }
    // The view as the board shows it now, under a name, an icon and who sees it.
    const current = (about: Pick<View, "name" | "icon" | "visibility">): ViewInput =>
        ({
            ...about,
            layout,
            search: filters.search.trim(),
            priority: filters.priority || undefined,
            onlyMine: filters.onlyMine,
            display,
        }) as ViewInput
    const update = (view: View, body: ViewInput) =>
        write.mutate(() => projectsApi.updateView({ ...inProject, id: view.id, body }))
    function open(id: string) {
        leaveUnread()
        setChosen(id)
        showInAddress(id)
        setApplied("")
        setEditing("")
    }
    function create(body: ViewInput) {
        write.mutate(() => projectsApi.createView({ ...inProject, body }), {
            onSuccess: (answer) => {
                const { id } = answer as { id: string }
                open(id)
                setEditing(id)
            },
        })
    }
    return {
        views,
        active,
        changed,
        editing: !!active && editing === active.id,
        open,
        /** Opens the view in edit mode. */
        edit: (view: View) => {
            if (view.id !== active?.id) open(view.slug)
            setEditing(view.id)
        },
        stopEditing: () => setEditing(""),
        reset: () => active && apply(active),
        save: () => active && update(active, current(active)),
        saveAsNew: (name: string) =>
            create(current({ name, icon: active?.icon ?? "layers", visibility: "private" })),
        /** A new view starts as the board is now, and opens in edit mode. */
        create: () => create(current({ name: "New view", icon: "layers", visibility: "private" })),
        duplicate: (view: View) =>
            create(saved(view, { name: view.name + " (copy)", visibility: "private" })),
        rename: (view: View, name: string) => update(view, saved(view, { name })),
        setIcon: (view: View, icon: string) =>
            update(view, saved(view, { icon: icon as ViewInput["icon"] })),
        share: (view: View, visibility: View["visibility"]) =>
            update(view, saved(view, { visibility })),
        /** Puts the reader's own views in this order. */
        reorder: (order: View[]) =>
            write.mutate(async () => {
                for (const [position, view] of order.entries())
                    if (view.position !== position)
                        await projectsApi.updateView({
                            ...inProject,
                            id: view.id,
                            body: saved(view, { position }),
                        })
            }),
        remove: (view: View) =>
            write.mutate(() => projectsApi.deleteView({ ...inProject, id: view.id }), {
                onSuccess: () => view.id === active?.id && open(fallback?.id ?? ""),
            }),
        makeMyDefault: (view: View) =>
            write.mutate(() =>
                projectsApi.chooseView({
                    ...inProject,
                    body: view.projectDefault ? {} : { id: view.id },
                }),
            ),
        copyLink: (view: View) => {
            const url = new URL(location.href)
            url.search = ""
            url.searchParams.set("view", view.slug)
            return copy(url.toString())
        },
    }
}

export type BoardViews = ReturnType<typeof useBoardViews>
