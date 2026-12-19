import { useCallback, useState } from "react"
import type { Editor } from "@tiptap/react"
import { placeFile, uploadInto } from "../../files/TextFiles"
import { loadBoard, replaceDrawing } from "../blocks/Drawing"

type Upload = (file: File, replaces?: string) => Promise<string>

/** Files put in the text, by the picker, a paste or a drop, and the drawing being made or changed. */
export function useTextEditorFiles(upload: Upload | undefined, report: (notice: string) => void) {
    const [Board, setBoard] = useState<Awaited<ReturnType<typeof loadBoard>>>()
    // The drawing being made, or the file of the one being changed.
    const [drawing, setDrawing] = useState<{ file?: string }>()
    const [image, setImage] = useState<{ file: string; name: string }>()

    function place(editor: Editor | null, batch: Iterable<File>, at?: number) {
        if (!editor || !upload) return
        let position = at ?? editor.state.selection.from
        for (const file of batch) {
            const before = editor.state.doc.content.size
            void uploadInto(editor, file, upload, position).catch((problem: Error) =>
                report(problem.message),
            )
            position += editor.state.doc.content.size - before
        }
        editor.commands.focus(position)
    }
    const draw = useCallback(
        (file?: string) => {
            loadBoard().then(
                (board) => {
                    setBoard(() => board)
                    setDrawing({ file })
                },
                () => report("Could not open the drawing tools. Check your connection."),
            )
        },
        [report],
    )
    async function keepDrawing(editor: Editor, picture: File) {
        const id = await upload!(picture, drawing?.file)
        if (editor.isDestroyed) return
        if (drawing?.file) replaceDrawing(editor, drawing.file, id)
        else placeFile(editor, { id, fileName: picture.name })
    }
    async function keepPicture(editor: Editor, edited: File) {
        const id = await upload!(edited, image!.file)
        if (!editor.isDestroyed) replaceDrawing(editor, image!.file, id)
    }
    return {
        place,
        draw,
        keepDrawing,
        /** The drawing tools, once loaded, and the drawing open in them. */
        board: drawing && Board ? { Board, file: drawing.file } : undefined,
        closeDrawing: () => setDrawing(undefined),
        editPicture: useCallback((file: string, name: string) => setImage({ file, name }), []),
        keepPicture,
        /** The picture open in the picture editor. */
        image,
        closePicture: () => setImage(undefined),
    }
}
