/** Loads things by ID. Those asked for while a page is drawn share one request. Missing ones become null. */
export function batchLoader<T extends { id: string }>(
    read: (ids: URLSearchParams) => Promise<T[]>,
) {
    let waiting: {
        id: string
        found: (one: T | null) => void
        failed: (problem: unknown) => void
    }[] = []
    async function send() {
        const batch = waiting
        waiting = []
        for (let at = 0; at < batch.length; at += 50) {
            const part = batch.slice(at, at + 50)
            try {
                const rows = await read(new URLSearchParams(part.map((one) => ["id", one.id])))
                for (const one of part) one.found(rows.find((row) => row.id === one.id) ?? null)
            } catch (problem) {
                for (const one of part) one.failed(problem)
            }
        }
    }
    return (id: string) =>
        new Promise<T | null>((found, failed) => {
            if (!waiting.length) setTimeout(send, 10)
            waiting.push({ id, found, failed })
        })
}

/** There is one workspace. Only the addresses of the API name it. */
export const currentWorkspace = () => "default"
