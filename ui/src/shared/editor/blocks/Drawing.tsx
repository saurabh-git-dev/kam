import type { Editor } from "@tiptap/core"
import { NodeViewWrapper, ReactNodeViewRenderer, type NodeViewProps } from "@tiptap/react"
import { Pencil, X } from "@kam/ui/icons"
import { TextFile, TextFileNode } from "../../files/TextFiles"
import { EditorImage, isPicture } from "../ImageEditor/EditorImage"

/**
 * A drawing is a PNG that also holds its Excalidraw scene. It shows as a picture everywhere, without Excalidraw, and
 * can still be changed later, here or in Excalidraw itself.
 */
export const drawingName = "Drawing.excalidraw.png"
const isDrawing = (name: string) => /\.excalidraw\.png$/i.test(name)

// Set by drawingFonts in vite.config.ts. Without it Excalidraw would fetch its fonts from another website.
const env = (import.meta as unknown as { env?: { DRAWING_FONTS?: boolean } }).env
export const canDraw = !!env?.DRAWING_FONTS

export async function loadBoard() {
    Object.assign(window, { EXCALIDRAW_ASSET_PATH: "/excalidraw/" })
    return (await import("./DrawingBoard")).DrawingBoard
}

type Store = {
    draw?: (file: string) => void
    /** Opens a picture in the picture editor. */
    editImage?: (file: string, name: string) => void
}
export const drawingStore = (editor: Editor) =>
    (editor.storage as unknown as { textFile: Store }).textFile

function EditorDrawing({ editor, node, selected, deleteNode }: NodeViewProps) {
    const { file, name } = node.attrs
    return (
        <NodeViewWrapper
            as="span"
            className={
                "group/file editor-file relative inline-block max-w-full" +
                (selected ? " selected" : "")
            }
            data-drag-handle
        >
            <TextFile id={file} name={name} still />
            <button
                type="button"
                className="absolute top-2.5 left-1.5 flex items-center gap-1.25 rounded-[5px] bg-[#000a] px-2 py-0.75 text-xs text-white"
                contentEditable={false}
                onClick={() => drawingStore(editor).draw?.(file)}
            >
                <Pencil size={13} /> Edit drawing
            </button>
            <button
                type="button"
                className="absolute top-2.5 right-1.5 rounded-[5px] bg-[#000a] p-0.75 text-white opacity-0 group-focus-within/file:opacity-100 group-hover/file:opacity-100 group-[.selected]/file:opacity-100"
                contentEditable={false}
                title="Take out of the text"
                aria-label={"Take " + name + " out of the text"}
                onClick={deleteNode}
            >
                <X size={13} />
            </button>
        </NodeViewWrapper>
    )
}

/** Files in text, where a drawing or a picture also gets a button to change it. */
export const FileOrDrawing = TextFileNode.extend<object, Store>({
    addStorage: () => ({}),
    addNodeView() {
        const usual = this.parent!()!
        const drawing = ReactNodeViewRenderer(EditorDrawing, { as: "span" })
        const picture = ReactNodeViewRenderer(
            (props: NodeViewProps) => (
                <EditorImage
                    {...props}
                    edit={(file, name) => drawingStore(props.editor).editImage?.(file, name)}
                />
            ),
            { as: "span" },
        )
        return (props) => {
            const { file, name } = props.node.attrs
            if (file && isDrawing(name)) return (canDraw ? drawing : usual)(props)
            // By name: a pasted picture gets its file only after the upload, in the same view.
            return (isPicture(name) ? picture : usual)(props)
        }
    },
})

/** A changed drawing or picture is a new file, so older versions of the text still show the old one. */
export function replaceDrawing(editor: Editor, old: string, file: string) {
    const { tr, doc } = editor.state
    doc.descendants((node, pos) => {
        if (node.type.name === "textFile" && node.attrs.file === old)
            tr.setNodeMarkup(pos, undefined, { ...node.attrs, file })
    })
    editor.view.dispatch(tr)
}
