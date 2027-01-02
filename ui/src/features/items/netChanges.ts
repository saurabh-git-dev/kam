// What a group of one person's changes did in the end, so a line under Activity says each thing once.
import type { Entry } from "./components/ItemPanel/context"

/** Fields with one value: several changes of one become where it started and where it ended. */
const oneValue = new Set(["state", "priority", "type", "cycle", "module", "start date", "due date"])
export const isOneValue = (field: string) => oneValue.has(field) || field.startsWith("field:")

/** Fields that hold a set, by the name of the set: a person is assigned once, whichever way. */
const sets: Record<string, string> = {
    assignee: "people",
    "also assigned": "people",
    label: "label",
}

type Member = { key: string; name: string; person: string; net: number; last: Entry }

/** The members of a set that one change adds and takes off; an assignee change can do both. */
function moves(one: Entry) {
    const person = sets[one.field] === "people"
    const member = (name: string, id: string) => ({ key: (person && id) || name, name, id })
    return {
        off: one.oldValue ? member(one.oldValue, one.oldPerson) : undefined,
        on: one.newValue ? member(one.newValue, one.newPerson) : undefined,
    }
}

/**
 * The entries of a group as their net effect, in the order they first came. A set keeps who or what was added or
 * taken off against the start of the group, each once; a one-value field keeps its steps unless it ended where it
 * started; a rename keeps the last name unless it is the first again. Empty when the group undid itself.
 */
export function netChanges(entries: Entry[]): Entry[] {
    const members = new Map<string, Member>()
    const steps = new Map<string, Entry[]>()
    const order: (string | Entry)[] = []
    const place = (key: string) => !order.includes(key) && order.push(key)
    for (const one of entries) {
        const set = sets[one.field]
        if (set) {
            const { off, on } = moves(one)
            for (const [member, by] of [
                [off, -1],
                [on, 1],
            ] as const) {
                if (!member) continue
                const key = set + ":" + member.key
                const known = members.get(key)
                if (known) Object.assign(known, { net: known.net + by, last: one })
                else members.set(key, { ...member, person: member.id, net: by, last: one })
                place(key)
            }
        } else if (isOneValue(one.field) || one.field === "title") {
            const known = steps.get(one.field)
            if (known) known.push(one)
            else steps.set(one.field, [one])
            place(one.field)
        } else order.push(one)
    }
    return order.flatMap((part): Entry[] => {
        if (typeof part !== "string") return [part]
        const member = members.get(part)
        if (member) return memberEntry(member)
        const changes = steps.get(part)!
        const [first, last] = [changes[0], changes.at(-1)!]
        if (first.oldValue === last.newValue) return []
        return part === "title" ? [last] : changes
    })
}

/** One member's net change as an entry of its own, on the entry that changed it last. */
function memberEntry({ name, person, net, last }: Member): Entry[] {
    if (net === 0) return []
    const field = last.field === "label" ? "label" : "assignee"
    const none = { oldValue: "", newValue: "", oldPerson: "", newPerson: "" }
    if (net > 0) return [{ ...last, ...none, field, newValue: name, newPerson: person }]
    return [{ ...last, ...none, field, oldValue: name, oldPerson: person }]
}
