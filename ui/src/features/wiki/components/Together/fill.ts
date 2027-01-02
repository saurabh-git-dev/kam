import { getSchema } from "@tiptap/core"
import { prosemirrorJSONToYXmlFragment } from "@tiptap/y-tiptap"
import type * as Y from "yjs"
import { extensions } from "../../../../shared/editor/editorMarkdown"
import { parseMarkdown } from "../../../../shared/editor/reading"

export const schema = () => getSchema(extensions)

export function fill(doc: Y.Doc, title: string, body: string) {
    doc.transact(() => {
        const text = doc.getXmlFragment("default")
        if (text.length) text.delete(0, text.length)
        prosemirrorJSONToYXmlFragment(schema(), parseMarkdown(body), text)
        doc.getMap("page").set("title", title)
    })
}
