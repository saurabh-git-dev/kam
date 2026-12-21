import { useLayoutEffect, useRef } from "react"
import { titleField } from "../styles"

export function TitleField({
    value,
    change,
    autoFocus,
}: {
    value: string
    change: (title: string) => void
    autoFocus: boolean
}) {
    const field = useRef<HTMLTextAreaElement>(null)
    useLayoutEffect(() => {
        const node = field.current!
        node.style.height = "auto"
        node.style.height = node.scrollHeight + "px"
    }, [value])
    return (
        <textarea
            ref={field}
            className={titleField}
            aria-label="Page title"
            placeholder="Page title"
            rows={1}
            required
            maxLength={200}
            value={value}
            // oxlint-disable-next-line jsx-a11y/no-autofocus -- The title is what someone writes first in a new page.
            autoFocus={autoFocus}
            onChange={(event) => change(event.target.value.replace(/\n/g, " ").slice(0, 200))}
            onKeyDown={(event) => {
                if (event.key !== "Enter" || event.ctrlKey || event.metaKey) return
                event.preventDefault()
                event.currentTarget.form?.querySelector<HTMLElement>(".tiptap")?.focus()
            }}
        />
    )
}

export function sendOnCtrlEnter(event: React.KeyboardEvent<HTMLFormElement>) {
    if (event.key !== "Enter" || !(event.ctrlKey || event.metaKey)) return
    event.preventDefault()
    event.currentTarget.requestSubmit()
}
