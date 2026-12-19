import { useCallback, useEffect, useState } from "react"

/** The filters of the board that are not part of its display: the search, mine, priority and how much older work. */
export function useBoardFilters() {
    const [search, setSearch] = useState("")
    const [onlyMine, setOnlyMine] = useState(false)
    const [priority, setPriority] = useState("")
    // The server filters and searches, so older closed work is found too. Typing waits for a pause.
    const [searched, setSearched] = useState("")
    useEffect(() => {
        const timer = window.setTimeout(() => setSearched(search.trim()), 250)
        return () => window.clearTimeout(timer)
    }, [search])
    const [older, setOlder] = useState<Record<string, number>>({})
    const [range, setRange] = useState<{ from: string; to: string }>()
    // The same days keep the same request.
    const showRange = useCallback(
        (from: string, to: string) =>
            setRange((current) =>
                current?.from === from && current.to === to ? current : { from, to },
            ),
        [],
    )
    return {
        search,
        setSearch,
        searched,
        onlyMine,
        setOnlyMine,
        priority,
        setPriority,
        older,
        setOlder,
        range,
        /** The days the calendar or timeline shows. */
        showRange,
        /** Clears the search at once, without waiting for the pause. */
        clearSearch: () => {
            setSearch("")
            setSearched("")
        },
    }
}

export type BoardFilters = ReturnType<typeof useBoardFilters>
