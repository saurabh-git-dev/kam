import { getSchema, type AnyExtension, type JSONContent } from "@tiptap/core"
import { Collaboration } from "@tiptap/extension-collaboration"
import { CollaborationCaret } from "@tiptap/extension-collaboration-caret"
import type { LiveDraft } from "./liveDraft"

/** What turns the editor into one of several that show the same text. */
export function sharedExtensions(live: LiveDraft, extensions: AnyExtension[]) {
    return {
        content: live.json(getSchema(extensions)) as JSONContent,
        extensions: [
            // Undo takes back only what this person did, so the editor's own history cannot be used.
            ...extensions.map((one) =>
                one.name === "starterKit"
                    ? one.configure({ ...one.options, undoRedo: false })
                    : one,
            ),
            Collaboration.configure({ document: live.doc, field: "default" }),
            CollaborationCaret.configure({
                provider: live,
                user: {},
                render: (user) => {
                    const caret = document.createElement("span")
                    caret.className = "writer-caret"
                    caret.style.setProperty("--writer", String(user.color))
                    const name = document.createElement("span")
                    name.textContent = String(user.name)
                    caret.append(name)
                    return caret
                },
            }),
        ],
    }
}
