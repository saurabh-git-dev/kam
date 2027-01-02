import { useRouter } from "@tanstack/react-router"
import { useEffect, useState } from "react"

const wide = "(min-width: 1024px)"
// Whether a wide window shows the full sidebar or its rail, as the person last chose, kept by this browser.
const key = "kam.sidebar"

function railChosen() {
    try {
        return localStorage.getItem(key) === "rail"
    } catch {
        return false
    }
}

/**
 * The sidebar's state. A wide window shows the full sidebar or the rail, and remembers which; a narrow one shows the
 * sidebar as a drawer, closed until opened and closed again after each move.
 */
export function useSidebarShown() {
    const router = useRouter()
    const [isWide, setWide] = useState(() => window.matchMedia(wide).matches)
    const [rail, setRail] = useState(railChosen)
    const [drawer, setDrawer] = useState(false)
    useEffect(() => {
        const query = window.matchMedia(wide)
        const resize = () => {
            setWide(query.matches)
            setDrawer(false)
        }
        query.addEventListener("change", resize)
        return () => query.removeEventListener("change", resize)
    }, [])
    useEffect(() => router.subscribe("onResolved", () => setDrawer(false)), [router])
    const full = isWide ? !rail : drawer
    const setFull = (next: boolean) => {
        if (!isWide) return setDrawer(next)
        setRail(!next)
        try {
            localStorage.setItem(key, next ? "full" : "rail")
        } catch {
            // Without storage the choice holds until the page is left.
        }
    }
    return { full, rail: isWide && rail, setFull }
}
