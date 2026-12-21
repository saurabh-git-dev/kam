import type { LiveChangeSettingsRow } from "@kam/api"
/** A change someone else made to a work item, as an open board hears of it: an unread inbox entry or a recent change. */
export type LiveChange = {
    id: number
    itemId: string
    number: number
    field: string
    at: string
    actorName: string
    mentionsMe: boolean
    newValue: string
    /** The emoji, when it tells of a reaction to the person's own comment, whose id it has. */
    reaction: string
}

/** One telling of a change. A new reaction to the same comment tells it again. */
export const changeKey = (change: LiveChange) => change.id + "@" + change.at

export type LiveSettings = LiveChangeSettingsRow

export const liveDefaults: LiveSettings = { showOnBoard: true, sound: false, soundMinutes: 5 }

const fieldNames: Record<string, string> = {
    title: "the title",
    description: "the description",
    "due date": "the due date",
    "start date": "the start date",
    assignee: "the assignee",
    "also assigned": "the assignees",
    label: "the labels",
    cycle: "the cycle",
    module: "the module",
    priority: "the priority",
    state: "the status",
    snooze: "the snooze",
    archive: "the archive state",
}

/** One short line for the open item, such as "New comment by Kai" or "Status changed to Done". */
export function describeChange(change: LiveChange): string {
    const who = change.actorName || "Someone"
    if (change.reaction) return who + " reacted " + change.reaction + " to your comment"
    if (change.field === "reminder") return "Reminder: this item is due"
    if (change.mentionsMe) return who + " mentioned you"
    if (change.field === "comment") return "New comment by " + who
    if (change.field === "state" && change.newValue)
        return "Status changed to " + change.newValue + " by " + who
    if (change.field === "priority" && change.newValue)
        return "Priority changed to " + change.newValue + " by " + who
    return who + " changed " + (fieldNames[change.field] ?? "this item")
}

export type Unread = { count: number; latest: LiveChange }

/** The changes of each item, for its card. */
export function unreadByItem(changes: LiveChange[]): Map<string, Unread> {
    const items = new Map<string, Unread>()
    for (const change of changes) {
        const known = items.get(change.itemId)
        if (!known) items.set(change.itemId, { count: 1, latest: change })
        else
            items.set(change.itemId, {
                count: known.count + 1,
                latest: known.latest.id < change.id ? change : known.latest,
            })
    }
    return items
}

/** The line at the bottom of a changed card: "New update by Kai", or "3 updates · latest by Mia". */
export function cardLine({ count, latest }: Unread): string {
    const who = latest.actorName || "someone"
    return count === 1 ? "New update by " + who : count + " updates · latest by " + who
}

/**
 * When the next chime may play: now, or once the chosen interval since the last one has passed. Everything that
 * arrives meanwhile shares that one chime.
 */
export function chimeAt(now: number, last: number, minutes: number): number {
    const interval = Math.max(1, minutes) * 60_000
    return last > 0 && now - last < interval ? last + interval : now
}

let audio: AudioContext | undefined

/** A soft two-note chime, made in the browser instead of loaded from a file. */
export function playChime() {
    try {
        audio ??= new AudioContext()
        const start = audio.currentTime + 0.01
        for (const [index, frequency] of [880, 1320].entries()) {
            const tone = audio.createOscillator()
            const volume = audio.createGain()
            const at = start + index * 0.12
            tone.type = "sine"
            tone.frequency.value = frequency
            volume.gain.setValueAtTime(0.0001, at)
            volume.gain.exponentialRampToValueAtTime(0.12, at + 0.02)
            volume.gain.exponentialRampToValueAtTime(0.0001, at + 0.5)
            tone.connect(volume).connect(audio.destination)
            tone.start(at)
            tone.stop(at + 0.55)
        }
    } catch {
        // A browser without sound, or one that blocks it until the page is used, simply stays quiet.
    }
}
