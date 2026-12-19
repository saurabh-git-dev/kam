import { useEffect, useLayoutEffect, useRef, useState, type KeyboardEvent } from "react"
import { Button } from "@kam/ui"
import { Redo2, RotateCcw, Undo2 } from "@kam/ui/icons"
import { confirm } from "../../lib/confirm"
import { EditCanvas } from "./EditCanvas"
import { exportEdit, colors, thicknesses } from "./marks"
import { SizeFields } from "./SizeFields"
import { Tools, type Pen } from "./Tools"
import { useEditHistory } from "./useEditHistory"

async function open(file: string) {
    const response = await fetch("/api/v1/files/" + file)
    if (!response.ok) throw Error("Could not open this picture.")
    return createImageBitmap(await response.blob()).catch(() => {
        throw Error("This browser can’t edit this kind of picture.")
    })
}

/** A window to crop, resize and mark one picture in text. Saving stores it as a new version of the file. */
export function ImageEditor({
    file,
    name,
    save,
    close,
}: {
    file: string
    name: string
    save: (picture: File) => Promise<void>
    close: () => void
}) {
    const root = useRef<HTMLDialogElement>(null)
    const [image, setImage] = useState<ImageBitmap>()
    const [problem, setProblem] = useState("")
    useLayoutEffect(() => {
        const dialog = root.current!
        // Escape is handled here, to ask before changes are lost.
        dialog.setAttribute("closedby", "none")
        dialog.showModal()
        return () => dialog.close()
    }, [])
    useEffect(() => {
        let here = true
        open(file).then(
            (found) => here && setImage(found),
            (failure: Error) => here && setProblem(failure.message),
        )
        return () => void (here = false)
    }, [file])
    return (
        // oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions -- keeps keys and clicks away from the text behind
        <dialog
            ref={root}
            className="fixed inset-0 m-0 h-dvh max-h-none w-screen max-w-none border-0 bg-canvas p-0 text-foreground open:flex open:flex-col"
            aria-label={"Edit " + name}
            onCancel={(event) => event.preventDefault()}
            // Text is saved and closed when the focus leaves its form.
            onBlur={(event) => event.stopPropagation()}
            onClick={(event) => event.stopPropagation()}
            onKeyDown={(event) => {
                event.stopPropagation()
                if (event.key === "Escape" && !image) close()
            }}
        >
            {image ? (
                <Editing image={image} name={name} save={save} close={close} />
            ) : (
                <>
                    <header className="flex items-center gap-2 border-b border-line px-3 py-2">
                        <b className="flex-1">Edit picture</b>
                        <Button type="button" variant="outline" size="sm" onClick={close}>
                            Cancel
                        </Button>
                    </header>
                    <p role="status" className="p-6">
                        {problem || "Opening the picture…"}
                    </p>
                </>
            )}
        </dialog>
    )
}

function Editing({
    image,
    name,
    save,
    close,
}: {
    image: ImageBitmap
    name: string
    save: (picture: File) => Promise<void>
    close: () => void
}) {
    const history = useEditHistory(image)
    const { edit, changed } = history
    const [pen, setPen] = useState<Pen>({
        tool: "pen",
        color: colors[0].value,
        thickness: thicknesses[0].value,
    })
    const [busy, setBusy] = useState(false)
    const [problem, setProblem] = useState("")
    function leave() {
        if (!changed) return close()
        confirm(
            { title: "Discard your changes to this picture?", action: "Discard", danger: true },
            close,
        )
    }
    async function keep() {
        setBusy(true)
        setProblem("")
        try {
            await save(await exportEdit(image, edit, name))
            close()
        } catch (failure) {
            setProblem(
                (failure instanceof Error && failure.message) || "Could not save the picture.",
            )
            setBusy(false)
        }
    }
    function keys(event: KeyboardEvent) {
        event.stopPropagation()
        const typing = (event.target as Element).matches("input, select")
        const command = event.ctrlKey || event.metaKey
        const key = event.key.toLowerCase()
        if (event.key === "Escape") {
            event.preventDefault()
            if (!busy) leave()
        } else if (!typing && command && (key === "y" || (key === "z" && event.shiftKey))) {
            event.preventDefault()
            history.redo()
        } else if (!typing && command && key === "z") {
            event.preventDefault()
            history.undo()
        }
    }
    return (
        // oxlint-disable-next-line jsx-a11y/no-static-element-interactions -- the shortcuts of the whole window
        <div className="flex min-h-0 flex-1 flex-col" onKeyDown={keys}>
            <header className="flex flex-wrap items-center gap-2 border-b border-line px-3 py-2">
                <b>Edit picture</b>
                <span role="status" className="min-w-0 flex-1 truncate text-[13px]">
                    {busy ? "Saving…" : problem}
                </span>
                <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Undo"
                    title="Undo (Ctrl+Z)"
                    disabled={!history.canUndo}
                    onClick={history.undo}
                >
                    <Undo2 />
                </Button>
                <Button
                    type="button"
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Redo"
                    title="Redo (Ctrl+Shift+Z)"
                    disabled={!history.canRedo}
                    onClick={history.redo}
                >
                    <Redo2 />
                </Button>
                <Button
                    type="button"
                    variant="ghost"
                    size="sm"
                    disabled={!changed}
                    onClick={history.reset}
                >
                    <RotateCcw /> Reset
                </Button>
                <Button type="button" variant="outline" size="sm" disabled={busy} onClick={leave}>
                    Cancel
                </Button>
                <Button
                    type="button"
                    size="sm"
                    disabled={busy || !changed}
                    onClick={() => void keep()}
                >
                    Save
                </Button>
            </header>
            <div className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-line px-3 py-1.5">
                <Tools pen={pen} setPen={setPen} />
                <SizeFields
                    crop={edit.crop}
                    size={edit.size}
                    resize={(size) => history.change({ size })}
                />
            </div>
            <div className="grid min-h-0 flex-1 place-items-center overflow-auto p-4">
                <EditCanvas
                    image={image}
                    edit={edit}
                    tool={pen.tool}
                    color={pen.color}
                    thickness={pen.thickness}
                    change={history.change}
                />
            </div>
        </div>
    )
}
