import { useEffect, useLayoutEffect, useRef, useState } from "react"

type Katex = typeof import("katex").default
let katex: Katex | undefined
let loading: Promise<Katex> | undefined
const load = () =>
    (loading ??= Promise.all([import("katex"), import("katex/dist/katex.min.css")])
        .then(([module]) => (katex = module.default))
        .catch((failure) => {
            loading = undefined
            throw failure
        }))

export function Formula({ tex, block = false }: { tex: string; block?: boolean }) {
    const root = useRef<HTMLSpanElement>(null)
    const [ready, setReady] = useState(!!katex)
    useEffect(() => {
        let here = true
        if (!ready)
            load().then(
                () => here && setReady(true),
                () => {},
            )
        return () => void (here = false)
    }, [ready])
    useLayoutEffect(() => {
        if (!ready || !root.current) return
        // Without trust, a formula cannot make links, load pictures or add HTML.
        katex!.render(tex, root.current, {
            displayMode: block,
            throwOnError: false,
            trust: false,
            strict: "ignore",
            maxSize: 20,
        })
    }, [ready, tex, block])
    const name = block ? "formula block" : "formula"
    // Two elements, so React never takes out text that the formula has replaced.
    return ready ? (
        <span key="drawn" ref={root} className={name} data-text={tex} />
    ) : (
        <code key="source" className={name} data-text={tex}>
            {tex}
        </code>
    )
}
