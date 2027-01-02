import { LoadingRows } from "../../../../shared/components/Loading"
import { LoadingLine } from "../../../../shared/lively/LoadingLine"
import { body, feedLook, mainColumn, sideColumn } from "./styles"
import { Chip } from "../../Chip"
import { Priority } from "../../Priority"
import { usePanel } from "./context"
import { Title } from "./Title"

export function ItemLoading() {
    const { items, id, states, labels } = usePanel()
    const known = items.find((row) => row.id === id)
    return (
        <div className={body} role="status" aria-label="Loading item">
            <div className={mainColumn}>
                <Title />
                <div className={feedLook}>
                    <LoadingLine label="Loading the item" />
                    <LoadingRows label="Loading the feed" className="mt-6" />
                </div>
            </div>
            <div className={sideColumn + " px-4 py-3"}>
                {known && (
                    <div className="flex flex-wrap items-center gap-3">
                        <Chip
                            entry={
                                states.find((state) => state.id === known.stateId) ?? { name: "" }
                            }
                        />
                        <Priority value={known.priority} />
                        {labels
                            .filter((label) => known.labelIds.includes(label.id))
                            .map((label) => (
                                <Chip key={label.id} entry={label} />
                            ))}
                    </div>
                )}
            </div>
        </div>
    )
}
