import { getSchema } from "@tiptap/core"
import { prosemirrorJSONToYXmlFragment } from "@tiptap/y-tiptap"
import type * as Y from "yjs"
import { extensions, parseMarkdown } from "../../../../shared/editor/Markdown"

export const schema = () => getSchema(extensions)

/** Puts Markdown into the shared text in the place of what is there. */
export function fill(doc: Y.Doc, title: string, body: string) {
    doc.transact(() => {
        const text = doc.getXmlFragment("default")
        if (text.length) text.delete(0, text.length)
        prosemirrorJSONToYXmlFragment(schema(), parseMarkdown(body), text)
        doc.getMap("page").set("title", title)
    })
}
