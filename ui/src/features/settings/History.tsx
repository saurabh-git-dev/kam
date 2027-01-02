import type { InstanceHistoryRow as Change } from "@kam/api"
import { Button, SearchInput } from "@kam/ui"
import { useQuery } from "@tanstack/react-query"
import { useState } from "react"
import { showHistoryOptions } from "../../shared/api/hooks/settings"
import { DateText } from "../../shared/components/DateText"
import { Section } from "./components/Kit/Layout"
import { Aside, EmptyNote, List, Listed, Row, RowText } from "./components/Kit/Lists"

const fewChanges = 30
// The same change by the same person within this time is one row: such as saving one tab several times.
const runGap = 15 * 60 * 1000

// A run of one change: its newest entry, the time of its oldest, and how many there were.
type Run = { first: Change; oldest: string; times: number; details: string[] }

export function History() {
    const history = useQuery(showHistoryOptions())
    const [search, setSearch] = useState("")
    const [all, setAll] = useState(false)
    return (
        <Section title="History" about="The last 200 changes in these settings, newest first.">
            <Listed list={history} empty={history.data?.length === 0 && "Nothing yet."}>
                {(rows) => {
                    const runs = runsOf(rows.filter((one) => matches(one, search)))
                    const shown = all ? runs : runs.slice(0, fewChanges)
                    return (
                        <div className="grid gap-3">
                            <SearchInput
                                className="max-w-xs"
                                placeholder="Find a change or a person"
                                aria-label="Find a change or a person"
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                            />
                            {runs.length ? (
                                <List label="Changes">
                                    {shown.map((run) => (
                                        <Row key={run.first.id}>
                                            <RowText
                                                title={
                                                    run.first.action +
                                                    (run.times > 1 ? ` · ${run.times} times` : "")
                                                }
                                                about={run.details.join(", ")}
                                            />
                                            <Aside>{run.first.actor}</Aside>
                                            <Aside className="w-28 text-right">
                                                <DateText at={run.first.at} />
                                            </Aside>
                                        </Row>
                                    ))}
                                </List>
                            ) : (
                                <EmptyNote>
                                    <p>No change matches.</p>
                                </EmptyNote>
                            )}
                            {runs.length > fewChanges && (
                                <Button
                                    variant="outline"
                                    className="justify-self-start"
                                    onClick={() => setAll(!all)}
                                >
                                    {all ? "Show fewer" : `Show all ${runs.length}`}
                                </Button>
                            )}
                        </div>
                    )
                }}
            </Listed>
        </Section>
    )
}

const matches = (one: Change, search: string) =>
    [one.action, one.actor, one.detail]
        .join(" ")
        .toLowerCase()
        .includes(search.trim().toLowerCase())

// A detail that is only an ID, as older changes of a bot kept, says nothing to a person.
const idOnly = (detail: string) =>
    detail
        .split("-")
        .map((part) => part.length)
        .join() === "8,4,4,4,12"

/** Changes newest first, with a run of the same change by the same person merged into its newest. */
function runsOf(rows: Change[]) {
    const runs: Run[] = []
    for (const one of rows) {
        const last = runs.at(-1)
        const detail = one.detail && !idOnly(one.detail) ? one.detail : ""
        if (
            last &&
            last.first.action === one.action &&
            last.first.actor === one.actor &&
            Date.parse(last.oldest) - Date.parse(one.at) < runGap
        ) {
            last.times++
            last.oldest = one.at
            if (detail && !last.details.includes(detail)) last.details.push(detail)
            continue
        }
        runs.push({ first: one, oldest: one.at, times: 1, details: detail ? [detail] : [] })
    }
    return runs
}
