import type { Editor } from "@tiptap/react"
import { Paperclip } from "@kam/ui/icons"
import { WorkflowIcon } from "@kam/ui/workflow"
import { EditorOptions, MentionOptions, option, optionNote } from "../Mentions"
import type { useTextEditorMenus } from "./useTextEditorMenus"
import { blockOptions, textButton } from "./chrome"

type Menus = ReturnType<typeof useTextEditorMenus>

/** The lists that follow the cursor: blocks, people, files already here and work items. */
export function EditorLists({
    editor,
    menus,
    inline,
    source,
}: {
    editor: Editor
    menus: Menus
    inline: boolean
    source: boolean
}) {
    const { menu, choices, active, found, stored, items } = menus
    const options = choices.map((block, i) => {
        const [title, Icon] = block
        return (
            <button
                type="button"
                className={inline ? option : textButton}
                key={title}
                {...(inline
                    ? { role: "option", "aria-selected": active === i }
                    : { "aria-pressed": active === i })}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => menus.insert(editor, block)}
            >
                <Icon size={14} />
                {title}
            </button>
        )
    })
    return (
        <>
            {inline && menu !== undefined && choices.length > 0 && (
                <EditorOptions editor={editor} label="Insert block">
                    {options}
                </EditorOptions>
            )}
            {!inline && menu !== undefined && (
                <div className={blockOptions} role="group" aria-label="Insert block">
                    {options}
                    {!choices.length && <span>No matching blocks</span>}
                </div>
            )}
            {!source && found.length > 0 && (
                <MentionOptions
                    editor={editor}
                    people={found}
                    active={active}
                    choose={(person) => menus.choose(editor, person)}
                />
            )}
            {stored.length > 0 && (
                <EditorOptions editor={editor} label="Choose a file">
                    {stored.map((file, i) => (
                        <button
                            type="button"
                            role="option"
                            className={option}
                            key={file.id}
                            aria-selected={active === i}
                            onMouseDown={(e) => e.preventDefault()}
                            onClick={() => menus.placeStored(editor, file)}
                        >
                            <Paperclip size={14} />
                            <span className="min-w-0 truncate">{file.fileName}</span>
                        </button>
                    ))}
                </EditorOptions>
            )}
            {!source && items.length > 0 && (
                <EditorOptions editor={editor} label="Refer to a work item">
                    {items.map((item, i) => (
                        <button
                            type="button"
                            role="option"
                            className={option}
                            key={item.id}
                            aria-selected={active === i}
                            onMouseDown={(e) => e.preventDefault()}
                            onClick={() => menus.refer(editor, item)}
                        >
                            <WorkflowIcon icon={item.icon} color={item.color} />
                            <span className="min-w-0">
                                {item.projectKey}-{item.number}
                                <small className={optionNote}>{item.title}</small>
                            </span>
                        </button>
                    ))}
                </EditorOptions>
            )}
        </>
    )
}
