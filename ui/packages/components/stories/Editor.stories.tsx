import type { Meta, StoryObj } from "@storybook/react-vite"
import { useState } from "react"
import { TextEditor } from "../../../src/shared/editor/TextEditor"
import { Markdown } from "../../../src/shared/editor/Markdown"
import "../../../src/shared/editor/editor.css"
import { Button } from "../src"

export default { title: "Lab/Editor" } satisfies Meta
const sample = [
    "## Release checklist",
    "",
    "Review the **release notes** with the team.",
    "",
    "- [x] Verify the installation steps",
    "- [ ] Publish the guide",
    "",
    "> Include a short example for first-time readers.",
].join("\n")

function Demo({ comment = false }) {
    const [saved, setSaved] = useState(comment ? "" : sample)
    return (
        <section className="mx-auto max-w-3xl space-y-5 text-sm">
            <h1 className="text-lg font-semibold">
                {comment ? "Item comment" : "Wiki and item description"}
            </h1>
            <form
                className="space-y-3"
                onSubmit={(event) => {
                    event.preventDefault()
                    setSaved(String(new FormData(event.currentTarget).get("body")))
                    if (comment) event.currentTarget.reset()
                }}
            >
                <TextEditor
                    label={comment ? "Comment" : "Page content"}
                    name="body"
                    defaultValue={comment ? "" : sample}
                    rows={comment ? 2 : 12}
                    required={comment}
                />
                <div className="flex items-center justify-between gap-2">
                    <span className="text-xs text-muted-foreground">
                        Local preview only · Ctrl + Enter
                    </span>
                    <Button type="submit" size="sm">
                        {comment ? "Comment" : "Update preview"}
                    </Button>
                </div>
            </form>
            {saved && (
                <div className="border-t pt-4">
                    <Markdown text={saved} />
                </div>
            )}
        </section>
    )
}

export const SharedEditor: StoryObj = { render: () => <Demo /> }
export const Comment: StoryObj = { render: () => <Demo comment /> }
