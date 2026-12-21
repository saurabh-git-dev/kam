import { codeHost } from "../../providers/registry"

export function CodeHostMark({ kind, size = 16 }: { kind?: string; size?: number }) {
    const Mark = codeHost(kind)?.Mark
    return Mark ? <Mark size={size} /> : null
}
