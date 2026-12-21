import type { Note } from "../../hooks/useSlackChange"

export function ChangeNote({ note }: { note?: Note }) {
    if (!note) return null
    return <p role={note.error ? "alert" : "status"}>{note.text}</p>
}
