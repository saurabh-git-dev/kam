import { Faces } from "../../../../shared/components/People"
import { ActivityChange } from "../../ActivityChange"
import { Byline } from "./Byline"
import { usePanel, type Entry } from "./context"
import { entryLook } from "./styles"

/** Changes one person made close together, as one line. */
export function ChangeGroup({ entries }: { entries: Entry[] }) {
    const { states, labels } = usePanel()
    const last = entries.at(-1)!
    return (
        <li className={entryLook}>
            <Faces people={[{ id: last.actorId, name: last.name }]} />
            <div className="min-w-0 flex-1">
                <Byline entry={last} />
                <ul className="flex flex-wrap items-center gap-x-3 gap-y-1" aria-label="Changes">
                    {entries.map((h) => (
                        <li key={h.id}>
                            <ActivityChange
                                states={states}
                                labels={labels}
                                field={h.field}
                                oldValue={h.oldValue}
                                newValue={h.newValue}
                                oldPerson={h.oldPerson}
                                newPerson={h.newPerson}
                                pilot={false}
                            />
                        </li>
                    ))}
                </ul>
            </div>
        </li>
    )
}
