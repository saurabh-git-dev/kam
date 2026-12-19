type Stored = { id: string; versionOf?: string; version?: number }
type Versioned<T> = { latest: T; earlier: T[] }

/** Puts the versions of a file together. The newest one counts, and the others are its earlier versions. */
export function byVersion<T extends Stored>(files: T[]): Versioned<T>[] {
    const groups = new Map<string, T[]>()
    for (const file of files) {
        const first = file.versionOf ?? file.id
        groups.set(first, [...(groups.get(first) ?? []), file])
    }
    return [...groups.values()].map((group) => {
        const [latest, ...earlier] = group.toSorted((a, b) => (b.version ?? 1) - (a.version ?? 1))
        return { latest, earlier }
    })
}
