import type { ImportReview } from "../../../hooks/useImportReview"
import { StatusPicker } from "../../../../items/ItemPickers"
import { plural, type Preview, type State } from "../types"
import { Matches } from "./Matches"

export function Statuses({
    preview,
    states,
    review,
}: {
    preview: Preview
    states: State[]
    review: ImportReview
}) {
    const matches = (guessed: boolean) =>
        preview.statuses
            .filter((one) => one.guessed === guessed)
            .map((one) => ({
                id: one.name,
                name: one.name,
                count: plural(one.count, "item"),
                byPilot: review.byPilot.has("status " + one.name),
            }))
    const matched = matches(false)
    return (
        <Matches
            title="Statuses"
            about="This project has no status with these names. Check where their items go."
            open={matches(true)}
            matched={matched}
            matchedTitle={matched.length + " matched by name"}
        >
            {(one) => {
                const chosen =
                    review.statuses[one.id] ??
                    preview.statuses.find((status) => status.name === one.id)?.state
                return (
                    <StatusPicker
                        label={"Status for " + one.id}
                        states={states}
                        selected={states.find((state) => state.id === chosen)}
                        onChoose={(state) => review.setStatus(one.id, state)}
                        disabled={review.confirm.isPending}
                        busy={false}
                    />
                )
            }}
        </Matches>
    )
}
