import type { Reminder, ReminderInput, Schedule } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { useDeferredValue, useState } from "react"
import { reminderPreviewOptions } from "../../../shared/api/hooks/reminders"
import { today } from "../../../shared/lib/dates"

export type Repeat = Schedule["kind"]

/** A reminder as the dialog edits it. The schedule is kept in parts and made into its JSON when saved. */
export type Draft = {
    kind: Reminder["kind"]
    title: string
    body: string
    repeat: Repeat
    every: number
    start: string
    at: string
    day: string
    weekDays: number[]
    monthDays: number[]
    timeZone: string
    endsOn: string
    projects: string[]
    // null is the person's default channels, or with places, those places alone.
    channels: string[] | null
    // Where it is posted, by channel, which only a chat where it was asked sets; dropPlace stops posting on save.
    places: Reminder["places"]
    dropPlace: boolean
}

export const blank = (change: Partial<Draft> = {}): Draft => ({
    kind: "note",
    title: "",
    body: "",
    repeat: "week",
    every: 1,
    start: today(),
    at: "09:00",
    day: today(),
    weekDays: [1, 2, 3, 4, 5],
    monthDays: [1],
    timeZone: "",
    endsOn: "",
    projects: [],
    channels: null,
    places: {},
    dropPlace: false,
    ...change,
})

export function scheduleOf(d: Draft): Schedule {
    if (d.repeat === "once") return { kind: "once", at: d.day + "T" + d.at }
    const out: Schedule = { kind: d.repeat, at: d.at }
    if (d.every > 1) Object.assign(out, { every: d.every, start: d.start })
    if (d.repeat === "week") out.days = d.weekDays
    if (d.repeat === "month") out.days = d.monthDays
    return out
}

export function draftOf(r: Reminder): Draft {
    const s = r.schedule
    const [day, at] = s.kind === "once" ? s.at.split("T") : [today(), s.at]
    return blank({
        kind: r.kind,
        title: r.title,
        body: r.body,
        repeat: s.kind,
        every: s.every ?? 1,
        start: s.start ?? today(),
        at,
        day,
        weekDays: s.kind === "week" ? (s.days ?? []) : [1, 2, 3, 4, 5],
        monthDays: s.kind === "month" ? (s.days ?? []) : [1],
        timeZone: r.timeZone,
        endsOn: r.endsOn,
        projects: r.projects,
        channels: r.channels.length ? r.channels : null,
        places: r.places,
    })
}

/** What the server saves. An empty list of channels is the person's defaults. */
export const inputOf = (d: Draft): ReminderInput => ({
    kind: d.kind,
    title: d.title.trim(),
    body: d.body.trim(),
    schedule: scheduleOf(d),
    timeZone: d.timeZone,
    endsOn: d.repeat === "once" ? "" : d.endsOn,
    projects: d.kind === "pilot" ? d.projects : [],
    channels: d.channels ?? [],
})

/** The dialog's draft, its step, and the schedule in words with its next dates as the server works them out. */
export function useReminderForm(start: Draft) {
    const [draft, setDraft] = useState(start)
    const [step, setStep] = useState(0)
    const change = (part: Partial<Draft>) => setDraft((old) => ({ ...old, ...part }))
    const asked = useDeferredValue({
        schedule: scheduleOf(draft),
        timeZone: draft.timeZone,
        endsOn: draft.repeat === "once" ? "" : draft.endsOn,
    })
    const preview = useQuery({ ...reminderPreviewOptions(asked), enabled: step > 0 })
    const ready = [
        !!draft.title.trim() && !!draft.body.trim(),
        preview.isSuccess && !preview.isFetching,
        true,
    ]
    return { draft, change, step, setStep, preview, ready }
}

export type ReminderForm = ReturnType<typeof useReminderForm>
