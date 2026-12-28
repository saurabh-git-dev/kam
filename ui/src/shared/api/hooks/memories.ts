import type { MemoryInput } from "@kam/api"
import { mutationOptions, queryOptions } from "@tanstack/react-query"
import { pilotApi } from "./pilot"

export const memoryKeys = {
    all: (workspace: string) => ["memories", workspace] as const,
    list: (workspace: string, q: string) => [...memoryKeys.all(workspace), q] as const,
}

/** What Pilot remembers for the person, most recently used first, or what matches words; with their switch. */
export const memoriesOptions = (workspace: string, q: string) =>
    queryOptions({
        queryKey: memoryKeys.list(workspace, q),
        queryFn: ({ signal }) => pilotApi.memories({ q: q || undefined }, { signal }),
    })

export const addMemoryOptions = () =>
    mutationOptions({ mutationFn: (body: MemoryInput) => pilotApi.addMemory({ body }) })

export const changeMemoryOptions = () =>
    mutationOptions({
        mutationFn: ({ memory, body }: { memory: string; body: MemoryInput }) =>
            pilotApi.changeMemory({ memory, body }),
    })

export const removeMemoryOptions = () =>
    mutationOptions({ mutationFn: (memory: string) => pilotApi.removeMemory({ memory }) })

export const removeAllMemoriesOptions = () =>
    mutationOptions({ mutationFn: () => pilotApi.removeAllMemories() })

export const switchMemoryOptions = () =>
    mutationOptions({ mutationFn: (on: boolean) => pilotApi.switchMemory({ body: { on } }) })
