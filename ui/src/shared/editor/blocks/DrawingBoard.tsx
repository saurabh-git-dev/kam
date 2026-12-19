import { Button } from "@kam/ui"
import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent } from "react"
import { Excalidraw, exportToBlob, loadFromBlob, MainMenu } from "@excalidraw/excalidraw"
import type {
    ExcalidrawImperativeAPI,
    ExcalidrawInitialDataState,
} from "@excalidraw/excalidraw/types"
import "@excalidraw/excalidraw/index.css"
import { useDark } from "../../lib/theme"
import { drawingName } from "./Drawing"
import { confirm } from "../../lib/confirm"

async function open(file: string): Promise<ExcalidrawInitialDataState> {
    const response = await fetch("/api/v1/files/" + file)
    if (!response.ok) throw Error("Could not open this drawing.")
    const picture = new Blob([await response.blob()], { type: "image/png" })
    const scene = await loadFromBlob(picture, null, null).catch(() => {
        throw Error("This picture does not hold a drawing that can be changed.")
    })
    return {
        elements: scene.elements,
        files: scene.files,
        appState: scene.appState,
        scrollToContent: true,
    }
}

function keys(event: KeyboardEvent) {
    const typing = (event.target as Element).matches("input, textarea, [contenteditable]")
    const exporting =
        event.key.toLowerCase() === "e" && event.shiftKey && (event.ctrlKey || event.metaKey)
    // These open windows of Excalidraw that would be behind this one.
    if (typing || (event.key !== "?" && !exporting)) return
    event.preventDefault()
    event.stopPropagation()
}

/** A window for one drawing. It stays inside the form of the text, so the editor does not close behind it. */
export function DrawingBoard({
    file,
    save,
    close,
}: {
    /** The drawing to change. Leave it out for a new one. */
    file?: string
    save: (picture: File) => Promise<void>
    close: () => void
}) {
    const root = useRef<HTMLDialogElement>(null)
    const api = useRef<ExcalidrawImperativeAPI>(null)
    const start = useRef<string>(undefined)
    const dark = useDark()
    const [scene, setScene] = useState<ExcalidrawInitialDataState | null>(file ? null : {})
    const [state, setState] = useState({ empty: true, changed: false })
    const [busy, setBusy] = useState(false)
    const [problem, setProblem] = useState("")
    useLayoutEffect(() => {
        const dialog = root.current!
        // Escape belongs to the drawing. Otherwise the browser closes the window on the second press.
        dialog.setAttribute("closedby", "none")
        dialog.showModal()
        return () => dialog.close()
    }, [])
    useEffect(() => {
        let here = true
        if (file)
            open(file).then(
                (found) => here && setScene(found),
                (failure: Error) => here && setProblem(failure.message),
            )
        return () => void (here = false)
    }, [file])
    const go = () => {
        root.current?.close()
        close()
    }
    function leave() {
        if (!state.changed) return go()
        confirm(
            { title: "Discard your changes to this drawing?", action: "Discard", danger: true },
            go,
        )
    }
    async function keep() {
        const board = api.current
        if (!board) return
        setBusy(true)
        setProblem("")
        try {
            const picture = await exportToBlob({
                elements: board.getSceneElements(),
                files: board.getFiles(),
                appState: {
                    ...board.getAppState(),
                    exportEmbedScene: true,
                    exportBackground: true,
                    exportWithDarkMode: false,
                },
                mimeType: "image/png",
                exportPadding: 16,
                // Sharp on good screens, and never larger than a browser can draw.
                getDimensions: (width: number, height: number) => {
                    const scale = Math.min(2, 8000 / Math.max(width, height))
                    return { width: width * scale, height: height * scale, scale }
                },
            })
            await save(new File([picture], drawingName, { type: "image/png" }))
            root.current?.close()
            close()
        } catch (failure) {
            setProblem(
                (failure instanceof Error && failure.message) || "Could not save this drawing.",
            )
            setBusy(false)
        }
    }
    return (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- holds back keys that open Excalidraw's windows behind this one
        <dialog
            ref={root}
            className="fixed inset-0 m-0 h-dvh max-h-none w-screen max-w-none border-0 bg-canvas p-0 text-foreground open:flex open:flex-col"
            aria-label="Drawing"
            onCancel={(event) => event.preventDefault()}
            // Text is saved and closed when the focus leaves its form. Here the focus only moves around or gets lost.
            onBlur={(event) => event.stopPropagation()}
            onKeyDownCapture={keys}
            onKeyDown={(event) => {
                event.stopPropagation()
                if (event.key === "Enter" && (event.target as Element).matches("input"))
                    event.preventDefault()
            }}
            onClick={(event) => {
                event.stopPropagation()
                // A button of Excalidraw must not send the form around it.
                if ((event.target as Element).closest("button")?.type === "submit")
                    event.preventDefault()
            }}
        >
            <header className="flex items-center gap-2 border-b border-line px-3 py-2">
                <b>Drawing</b>
                <span role="status" className="min-w-0 flex-1 text-[13px]">
                    {busy ? "Saving…" : problem}
                </span>
                <Button type="button" variant="outline" size="sm" disabled={busy} onClick={leave}>
                    Cancel
                </Button>
                <Button
                    type="button"
                    size="sm"
                    disabled={busy || state.empty || !state.changed}
                    onClick={() => void keep()}
                >
                    Save drawing
                </Button>
            </header>
            <div className="drawing-area min-h-0 flex-1">
                {scene ? (
                    <Excalidraw
                        excalidrawAPI={(board) => void (api.current = board)}
                        initialData={scene}
                        theme={dark ? "dark" : "light"}
                        langCode="en"
                        autoFocus
                        aiEnabled={false}
                        // A website inside the drawing would learn who opens it.
                        validateEmbeddable={false}
                        UIOptions={{
                            canvasActions: {
                                clearCanvas: false,
                                export: false,
                                loadScene: false,
                                saveAsImage: false,
                                saveToActiveFile: false,
                                toggleTheme: false,
                            },
                        }}
                        onChange={(elements) => {
                            const shown = elements.filter((one) => !one.isDeleted)
                            const now = shown.map((one) => one.id + one.version).join()
                            start.current ??= now
                            const next = { empty: !shown.length, changed: now !== start.current }
                            setState((old) =>
                                old.empty === next.empty && old.changed === next.changed
                                    ? old
                                    : next,
                            )
                        }}
                    >
                        <MainMenu>
                            <MainMenu.DefaultItems.ChangeCanvasBackground />
                        </MainMenu>
                    </Excalidraw>
                ) : (
                    !problem && (
                        <p role="status" className="p-6">
                            Opening the drawing…
                        </p>
                    )
                )}
            </div>
        </dialog>
    )
}
