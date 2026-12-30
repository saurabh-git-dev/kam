import { LoadingRows } from "../../../../shared/components/Loading"
import { body, overview } from "./styles"
import { Chip } from "../../Chip"
import { Priority } from "../../Priority"
import { usePanel } from "./context"

export function ItemLoading({ split }: { split: boolean }) {
    const { items, id, states, labels, current } = usePanel()
    const known = items.find((row) => row.id === id)
    return (
        <div className={body(split)} role="status" aria-label="Loading item">
            <div className={overview(split)} hidden={!split && current !== "Overview"}>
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
                <section className="mt-5 border-t border-line pt-3">
                    <h3 className="mb-1.5 flex items-center justify-between text-[15px] font-semibold">
                        Description
                    </h3>
                    <LoadingRows label="Loading description" />
                </section>
            </div>
            {(split || current !== "Overview") && (
                <div className={split ? "" : overview(false)}>
                    <LoadingRows label="Loading comments" className={split ? "p-5" : ""} />
                </div>
            )}
        </div>
    )
}
