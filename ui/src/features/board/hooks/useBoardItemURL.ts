import { useRouter } from "@tanstack/react-router"
import { useEffect } from "react"
import type { ItemTabName } from "../../items/hooks/itemTabs"
import type { Board } from "./useBoardData"

/** Finds the item the address names, by id or by key such as ATL-12, among the loaded ones. */
function itemInAddress(
    reference: string | null,
    projectKey: string,
    items: Board["items"] | undefined,
) {
    if (!reference) return undefined
    return items?.find(
        (row) => row.id === reference || projectKey + "-" + row.number === reference.toUpperCase(),
    )?.id
}

/** The item open in the panel lives in the address as ?item=KEY-12, so it can be linked and survives a reload. */
export function useBoardItemURL({
    projectKey,
    data,
    waiting,
    pinned,
    setPinned,
}: {
    projectKey: string
    data: Board | undefined
    /** True while the board for the current filters is not there yet. */
    waiting: boolean
    pinned: string
    setPinned: (reference: string) => void
}) {
    const router = useRouter()
    const reference = new URLSearchParams(location.search).get("item")
    const selected = itemInAddress(reference, projectKey, data?.items)
    // An item opened by its key that is not loaded, such as older closed work, is asked for with the board.
    useEffect(() => {
        if (reference && !waiting && !selected && pinned !== reference) setPinned(reference)
    }, [reference, waiting, selected, pinned, setPinned])
    // A key the item had before it moved to another project leads to it there (ATL-268).
    const movedTo = data?.movedTo
    useEffect(() => {
        if (!movedTo || selected || reference?.toUpperCase() !== pinned.toUpperCase()) return
        const [project] = movedTo.split("-")
        router.history.replace("/projects/" + encodeURIComponent(project) + "?item=" + movedTo)
    }, [movedTo, selected, reference, pinned, router])
    function setSelected(value: string | null, tab: ItemTabName = "overview") {
        const current = new URL(location.href)
        const remote = data?.references?.find((row) => row.id === value)
        if (remote)
            return router.history.push(
                "/projects/" +
                    encodeURIComponent(remote.projectKey) +
                    "?item=" +
                    remote.projectKey +
                    "-" +
                    remote.number,
            )
        const target = data?.items.find((row) => row.id === value)
        if (value) {
            current.searchParams.set("item", target ? projectKey + "-" + target.number : value)
            current.searchParams.set("tab", tab)
        } else {
            current.searchParams.delete("item")
            current.searchParams.delete("tab")
        }
        // A link to a comment belongs to the item it was opened with.
        router.history.replace(current.pathname + current.search)
    }
    return { reference, selected, setSelected }
}
