import { Node, type Editor } from "@tiptap/core"
import { NodeViewWrapper, ReactNodeViewRenderer, type NodeViewProps } from "@tiptap/react"
import { File as FileIcon, X } from "@kam/ui/icons"
import { safeLink } from "../lib/safeLink"
import { card, note, title, TextFile } from "./TextFile"

export { TextFile }

function EditorFile({ node, selected, deleteNode }: NodeViewProps) {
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

// Saved as ![name](file:id). An image from another website becomes a link: loading it would tell that website who reads.
const saved =
    /^!\[([^\]\n]*)\]\((?:file:([0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})|(https?:\/\/[^\s)]+)[^)\n]*)\)/
export const TextFileNode = Node.create({
    name: "textFile",
    group: "inline",
    inline: true,
    atom: true,
    draggable: true,
    addAttributes: () => ({
        file: { default: "", parseHTML: (el) => el.getAttribute("data-file") },
        // A shown file holds its preview, so its name comes from data-name when there is one.
        name: { default: "", parseHTML: (el) => el.getAttribute("data-name") ?? el.textContent },
        upload: { default: "", rendered: false },
    }),
    parseHTML: () => [{ tag: "span[data-file]" }],
    renderHTML: ({ node }) => [
        "span",
        { "data-file": node.attrs.file, "data-name": node.attrs.name },
        node.attrs.name,
    ],
    renderText: ({ node }) => node.attrs.name,
    addNodeView: () => ReactNodeViewRenderer(EditorFile, { as: "span" }),
    markdownTokenizer: {
        name: "textFile",
        level: "inline",
        start: (src) => src.indexOf("!["),
        tokenize: (src) => {
            const match = saved.exec(src)
            return match
                ? {
                      type: "textFile",
                      raw: match[0],
                      label: match[1],
                      file: match[2],
                      href: match[3],
                  }
                : undefined
        },
    },
    parseMarkdown: (token) =>
        token.file
            ? { type: "textFile", attrs: { file: token.file, name: token.label } }
            : {
                  type: "text",
                  text: token.label || token.href,
                  ...(safeLink(token.href) && {
                      marks: [{ type: "link", attrs: { href: token.href } }],
                  }),
              },
    renderMarkdown: (node) =>
        node.attrs?.file ? "![" + node.attrs.name + "](file:" + node.attrs.file + ")" : "",
})

const plainName = (name: string) => name.replace(/[[\]\\\s]+/g, " ").trim()
export function placeFile(editor: Editor, file: { id: string; fileName: string }) {
    editor
        .chain()
        .focus()
        .insertContent([
            { type: "textFile", attrs: { file: file.id, name: plainName(file.fileName) } },
            { type: "text", text: " " },
        ])
        .run()
}
/** Shows the file at once, and gives it its ID when it has arrived. A failed upload is taken out again. */
export async function uploadInto(
    editor: Editor,
    file: File,
    upload: (file: File) => Promise<string>,
    at: number,
) {
    const key = crypto.randomUUID?.() ?? String(Math.random())
    editor
        .chain()
        .insertContentAt(at, [
            { type: "textFile", attrs: { name: plainName(file.name), upload: key } },
            { type: "text", text: " " },
        ])
        .run()
    let id = ""
    try {
        id = await upload(file)
    } finally {
        if (!editor.isDestroyed)
            editor.state.doc.descendants((node, pos) => {
                if (node.type.name !== "textFile" || node.attrs.upload !== key) return
                const change = editor.state.tr.setMeta("addToHistory", false)
                editor.view.dispatch(
                    id
                        ? change.setNodeMarkup(pos, undefined, {
                              ...node.attrs,
                              file: id,
                              upload: "",
                          })
                        : change.delete(pos, pos + node.nodeSize),
                )
                return false
            })
    }
}
export function uploading(editor: Editor) {
    let found = false
    editor.state.doc.descendants((node) => {
        if (node.type.name === "textFile" && !node.attrs.file) found = true
    })
    return found
}
