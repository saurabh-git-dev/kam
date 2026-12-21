import { useCallback, useEffect, useState } from "react"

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
        showRange,
        clearSearch: () => {
            setSearch("")
            setSearched("")
        },
    }
}

export type BoardFilters = ReturnType<typeof useBoardFilters>
