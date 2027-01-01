import type { Table } from "@kam/api"
import { Badge } from "../../../../../shared/components/People"
import type { ImportReview } from "../../../hooks/useImportReview"
import { ItemPicker } from "../../../../items/ItemPickers"
import { Chips } from "../Chips"
import { Matches } from "./Matches"

const fields: Record<string, string> = {
    title: "Title",
    description: "Description",
    status: "Status",
    priority: "Priority",
    assignees: "Assignees",
    labels: "Labels",
    due: "Due date",
    start: "Start date",
    parent: "Parent",
    cycle: "Cycle",
    module: "Module",
    key: "Key",
    url: "Link",
    created: "Created on",
    completed: "Completed on",
}

/** Which column each field is read from. The title is needed, so it is in the open until it has one. */
export function Columns({ table, review }: { table: Table; review: ImportReview }) {
    const match = (field: string) => ({
        id: field,
        name: fields[field],
        byPilot: review.byPilot.has("column " + field),
    })
    const open = review.columns.title ? [] : ["title"]
    const rest = Object.keys(fields).filter((field) => !open.includes(field))
    const used = Object.keys(review.columns).length
    return (
        <Matches
            title="Columns"
            about="Choose the column with the title of each item. Nothing can be imported without it."
            open={open.map(match)}
            matched={rest.map(match)}
            matchedTitle={`${used} of ${Object.keys(fields).length} fields are read from a column`}
        >
            {(one) => {
                const column = review.columns[one.id] ?? ""
                const sample = table.columns
                    .find((known) => known.name === column)
                    ?.samples.join(", ")
                return (
                    <>
                        <ItemPicker
                            name="column"
                            title={"Column for " + one.name}
                            search="Find a column"
                            disabled={review.confirm.isPending}
                            busy={false}
                            options={[
                                { id: "", text: "None", selected: !column },
                                ...table.columns.map((known) => ({
                                    id: known.name,
                                    text: known.name,
                                    selected: known.name === column,
                                    display: (
                                        <span className="grid min-w-0">
                                            {known.name}
                                            <span className="truncate text-xs text-muted">
                                                {known.samples.join(", ")}
                                            </span>
                                        </span>
                                    ),
                                })),
                            ]}
                            onChoose={(next) => review.setColumn(one.id, next)}
                        >
                            <span className={column ? "truncate" : "text-muted"}>
                                {column || "None"}
                            </span>
                        </ItemPicker>
                        {sample && (
                            <span className="min-w-0 truncate text-xs text-muted">{sample}</span>
                        )}
                    </>
                )
            }}
        </Matches>
    )
}

export function DateOrder({ review }: { review: ImportReview }) {
    return (
        <section aria-label="Dates" className="grid gap-2">
            <h4 className="flex items-center gap-2 font-semibold">
                Dates {review.byPilot.has("dates") && <Badge>Pilot</Badge>}
            </h4>
            <p className="text-sm text-muted">
                The file does not tell which day 03/04/2026 is. Until you choose, such dates are
                left out.
            </p>
            <Chips
                name="dates"
                legend="What 03/04/2026 means"
                options={[
                    { id: "day", text: "3 April (day first)" },
                    { id: "month", text: "March 4 (month first)" },
                ]}
                value={review.dayFirst === null ? undefined : review.dayFirst ? "day" : "month"}
                onChoose={(order) => review.setDayFirst(order === "day")}
            />
        </section>
    )
}
