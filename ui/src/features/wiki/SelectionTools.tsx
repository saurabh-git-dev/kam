import { useCallback, useEffect, useState, type RefObject } from "react"
import { TextBar } from "../../shared/editor/EditorTools"
import { CopyLink } from "../../shared/components/linked"

const textIn = (root: RefObject<HTMLDivElement | null>) => root.current?.querySelector(".kam-prose")

/** What can be done with text someone selected on the page. */
export function SelectionTools({
    root,
    link,
}: {
    root: RefObject<HTMLDivElement | null>
    link: (range: Range) => string
}) {
    const [chosen, setChosen] = useState<Range | null>(null)
    useEffect(() => {
        let timer = 0
        let pressed = false
        function look() {
            clearTimeout(timer)
            timer = window.setTimeout(() => {
                // Wait until the selection is finished.
                if (pressed) return
                const selection = getSelection()
                const prose = textIn(root)
                const range =
                    selection && !selection.isCollapsed
                        ? selection.getRangeAt(0).cloneRange()
                        : null
                setChosen(
                    range?.toString().trim() && prose?.contains(range.commonAncestorContainer)
                        ? range
                        : null,
                )
            }, 120)
        }
        const press = () => void (pressed = true)
        const release = () => {
            pressed = false
            look()
        }
        document.addEventListener("selectionchange", look)
        document.addEventListener("pointerdown", press, true)
        document.addEventListener("pointerup", release, true)
        document.addEventListener("pointercancel", release, true)
        return () => {
            clearTimeout(timer)
            document.removeEventListener("selectionchange", look)
            document.removeEventListener("pointerdown", press, true)
            document.removeEventListener("pointerup", release, true)
            document.removeEventListener("pointercancel", release, true)
        }
    }, [root])
    const ends = useCallback(() => {
        const boxes = chosen ? [...chosen.getClientRects()].filter((one) => one.width > 0) : []
        return boxes.length ? { first: boxes[0], last: boxes[boxes.length - 1] } : null
    }, [chosen])
    if (!chosen) return null
    return (
        <TextBar ends={ends}>
            {/* Pressing a button would take the selection away before it is used. */}
            {/* oxlint-disable-next-line jsx-a11y/interactive-supports-focus -- the buttons inside take the focus; a mouse down here keeps the selection */}
            <div
                role="toolbar"
                aria-label="Selected text"
                className="flex items-center gap-0.5 p-0.75"
                onMouseDown={(event) => event.preventDefault()}
            >
                <CopyLink label="Copy link to this part" link={() => link(chosen)} size={15} />
            </div>
        </TextBar>
    )
}
