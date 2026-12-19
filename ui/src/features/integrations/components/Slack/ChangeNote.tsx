import type { Note } from "../../hooks/useSlackChange"

/** The result of a change, read out as a status or an alert. */
export function ChangeNote({ note }: { note?: Note }) {
    if (!note) return null
    return <p role={note.error ? "alert" : "status"}>{note.text}</p>
}
