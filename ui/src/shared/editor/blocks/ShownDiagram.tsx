import { useDark } from "../../lib/theme"
import { useEffect, useState, type ReactNode } from "react"

export const isDiagram = (language?: string | null) => /^mermaid\b/i.test(language?.trim() ?? "")

/** The picture of a diagram, or what is wrong with it. While it changes, the last good picture stays. */
export function usePicture(source: string) {
    const dark = useDark()
    const [shown, setShown] = useState<{ picture?: string; problem?: string }>({})
    useEffect(() => {
        let here = true
        async function show() {
            if (!source.trim()) return setShown({})
            try {
                const { draw } = await import("./mermaid")
                const picture = await draw(source, dark)
                if (here) setShown({ picture })
            } catch (failure) {
                const problem = String((failure as Error)?.message ?? failure).slice(0, 400)
                if (here) setShown((old) => ({ picture: old.picture, problem }))
            }
        }
        // Only someone who is typing has to wait.
        const timer = setTimeout(show, shown.picture || shown.problem ? 300 : 0)
        return () => {
            here = false
            clearTimeout(timer)
        }
        // oxlint-disable-next-line react-hooks/exhaustive-deps -- what is shown only sets the delay; drawing again for it would loop
    }, [source, dark])
    return shown
}

/** A Mermaid diagram, with `below` under its picture. Its source shows until it is drawn, and stays when it has a mistake. */
export function Diagram({
    source,
    below,
    children,
}: {
    source: string
    below?: ReactNode
    children: ReactNode
}) {
    const { picture, problem } = usePicture(source)
    const drawn = picture && !problem
    return (
        <div data-text={source}>
            <div className="diagram">
                {drawn ? <img src={picture} alt={"Diagram: " + source} /> : children}
                {problem && (
                    <small role="status">
                        This diagram could not be drawn, so its text is shown.
                    </small>
                )}
            </div>
            {/* Outside the part that scrolls: a pressed button moves down a pixel, which would show a scrollbar there. */}
            {drawn && below}
        </div>
    )
}
