import { codeHost } from "../../providers/registry"

/** The mark of a kind of code host, such as for the built-in bot of one. Nothing for a kind it doesn't know. */
export function CodeHostMark({ kind, size = 16 }: { kind?: string; size?: number }) {
    const Mark = codeHost(kind)?.Mark
    return Mark ? <Mark size={size} /> : null
}
