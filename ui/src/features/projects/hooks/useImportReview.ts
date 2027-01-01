import { useState } from "react"
import type { Suggestions } from "@kam/api"
import type { Choices, Preview, Run } from "../components/Import/types"
import { useImportRun, useSaveChoices, useSuggest } from "./useImports"

type Chosen = {
    statuses: Record<string, string>
    people: Record<string, string | null>
    columns?: Record<string, string>
    dayFirst: boolean | null
}

const sameColumns = (a: Record<string, string>, b: Record<string, string>) =>
    Object.keys(a).length === Object.keys(b).length &&
    Object.entries(a).every(([field, column]) => b[field] === column)

/** What the person chose over the preview of a waiting import, and what Pilot filled in for them. */
export function useImportReview(projectKey: string, run: Run, preview: Preview) {
    const { stop, confirm } = useImportRun(projectKey)
    const save = useSaveChoices(projectKey)
    const [chosen, setChosen] = useState<Chosen>(() => ({
        statuses: run.mapping?.statuses ?? {},
        people: run.mapping?.people ?? {},
        columns: run.mapping?.columns,
        dayFirst: run.mapping?.dayFirst ?? null,
    }))
    const [byPilot, setByPilot] = useState<ReadonlySet<string>>(new Set())
    const columns = chosen.columns ?? preview.read.columns
    const body = (next: Chosen): Choices => ({
        ...next,
        statuses: {
            ...Object.fromEntries(preview.statuses.map((one) => [one.name, one.state])),
            ...next.statuses,
        },
    })
    // Only the columns and the dates change what is read from the file, so only they are saved at once.
    const readAgain = (next: Chosen) => {
        setChosen(next)
        save.mutate({ id: run.id, body: body(next) })
    }
    const touched = (...keys: string[]) =>
        setByPilot((before) => new Set([...before].filter((key) => !keys.includes(key))))

    function fillIn(answer: Suggestions) {
        // What is matched or chosen already stays.
        const added = {
            statuses: without(answer.statuses, chosen.statuses),
            people: without(answer.people, chosen.people),
            columns: without(answer.columns, columns),
        }
        // The order of the dates matters only where the file, or a column that is added now, leaves it open.
        const asked = preview.table?.datesOpen || Object.keys(added.columns).length > 0
        const dayFirst = chosen.dayFirst ?? (asked ? answer.dayFirst : null)
        const next = {
            statuses: { ...chosen.statuses, ...added.statuses },
            people: { ...chosen.people, ...added.people },
            columns: { ...columns, ...added.columns },
            dayFirst,
        }
        setByPilot(
            new Set([
                ...byPilot,
                ...Object.keys(added.statuses).map((name) => "status " + name),
                ...Object.keys(added.people).map((name) => "person " + name),
                ...Object.keys(added.columns).map((field) => "column " + field),
                ...(dayFirst === chosen.dayFirst ? [] : ["dates"]),
            ]),
        )
        if (Object.keys(added.columns).length || dayFirst !== chosen.dayFirst) readAgain(next)
        else setChosen({ ...chosen, statuses: next.statuses, people: next.people })
    }
    const suggest = useSuggest(projectKey, fillIn)
    const answered = suggest.data
    return {
        stop,
        confirm,
        save,
        suggest,
        byPilot,
        columns,
        dayFirst: chosen.dayFirst,
        statuses: chosen.statuses,
        people: chosen.people,
        foundNothing:
            !!answered &&
            answered.dayFirst === null &&
            ![answered.columns, answered.statuses, answered.people].some(
                (one) => Object.keys(one).length,
            ),
        /** The file is being read again, so the preview is not yet of what was chosen. */
        reading:
            !!preview.table &&
            (!sameColumns(columns, preview.read.columns) ||
                chosen.dayFirst !== preview.read.dayFirst),
        setStatus: (name: string, state: string) => {
            touched("status " + name)
            setChosen({ ...chosen, statuses: { ...chosen.statuses, [name]: state } })
        },
        setPerson: (name: string, member: string | null) => {
            touched("person " + name)
            setChosen({ ...chosen, people: { ...chosen.people, [name]: member } })
        },
        setColumn: (field: string, column: string) => {
            touched("column " + field)
            const { [field]: _, ...rest } = columns
            readAgain({ ...chosen, columns: column ? { ...rest, [field]: column } : rest })
        },
        setDayFirst: (dayFirst: boolean) => {
            touched("dates")
            readAgain({ ...chosen, dayFirst })
        },
        saveAgain: () => readAgain(chosen),
        start: () => confirm.mutate({ id: run.id, body: body(chosen) }),
    }
}

export type ImportReview = ReturnType<typeof useImportReview>

function without(answer: Record<string, string>, had: Record<string, unknown>) {
    return Object.fromEntries(Object.entries(answer).filter(([name]) => !(name in had)))
}
