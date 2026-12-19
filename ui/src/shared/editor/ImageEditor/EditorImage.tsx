import { NodeViewWrapper, type NodeViewProps } from "@tiptap/react"
import { File as FileIcon, Pencil, X } from "@kam/ui/icons"
import { TextFile } from "../../files/TextFiles"
import { card, note, title } from "../../files/TextFile"

/** Pictures a browser can open and save again. A GIF would lose its movement. */
export const isPicture = (name: string) => /\.(png|jpe?g|webp|bmp|avif)$/i.test(name)

const corner =
    "absolute top-2.5 rounded-[5px] bg-[#000a] p-0.75 text-white opacity-0 group-focus-within/file:opacity-100 group-hover/file:opacity-100 group-[.selected]/file:opacity-100 pointer-coarse:opacity-100"

/** A picture in text, with a pencil that opens it in the picture editor. */
export function EditorImage({
    editor,
    node,
    selected,
    deleteNode,
    edit,
}: NodeViewProps & { edit: (file: string, name: string) => void }) {
    const { file, name } = node.attrs
    return (
        <NodeViewWrapper
            as="span"
            className={
                "group/file relative inline-block max-w-full" + (selected ? " selected" : "")
            }
            data-drag-handle
        >
            {file ? (
                <TextFile id={file} name={name} still />
            ) : (
                <span className={card} role="status">
                    <FileIcon size={16} /> <b className={title}>{name}</b>{" "}
                    <small className={note}>Uploading…</small>
                </span>
            )}
            {file && editor.isEditable && (
                <button
                    type="button"
                    className={corner + " right-8"}
                    contentEditable={false}
                    title="Edit picture"
                    aria-label={"Edit " + name}
                    onClick={() => edit(file, name)}
                >
                    <Pencil size={13} />
                </button>
            )}
            <button
                type="button"
                className={corner + " right-1.5"}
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
