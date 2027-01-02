import type { ReactNode } from "react"
import { DateText } from "../../../../shared/components/DateText"
import { Faces, Name } from "../../../../shared/components/People"
import { Via } from "./Byline"
import { changePhrases } from "./changeWords"
import type { Entry } from "./context"
import { lineFace, lineLook } from "./styles"

/** What one person changed close together, as one sentence under a small face: "Sam moved it from Backlog to Todo, added label Bug · 3 days ago". */
export function ChangeGroup({ entries, below }: { entries: Entry[]; below?: ReactNode }) {
    const last = entries.at(-1)!
    const phrases = changePhrases(entries)
    return (
        <li className={lineLook}>
            <span className={lineFace}>
                <Faces people={[{ id: last.actorId, name: last.name }]} />
            </span>
            <div className="min-w-0 flex-1">
                <strong>
                    <Name badge id={last.actorId} name={last.name} />
                </strong>
                <Via entry={last} />{" "}
                {phrases.map((phrase, i) => (
                    <span key={i}>
                        {i > 0 && ", "}
                        {phrase}
                    </span>
                ))}{" "}
                · <DateText at={last.at} form="recent" />
                {below}
            </div>
        </li>
    )
}
