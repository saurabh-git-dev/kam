// Keys as text: a chord is "mod+shift+k" (mod is Ctrl, or ⌘ on a Mac), a sequence is chords with spaces, "g i".

const modifiers = ["mod", "alt", "shift"] as const
const bareKeys = new Set(["control", "meta", "alt", "shift", "altgraph", "capslock"])

export const isMac = () => /Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent)

/** The chord a key press makes, or "" for a modifier pressed alone. Shift counts only where it doesn't make the
 * character itself: "?" is "?", not "shift+?". */
export function chordOf(event: KeyboardEvent | React.KeyboardEvent): string {
    const raw = event.key === " " ? "space" : event.key.toLowerCase()
    if (!raw || bareKeys.has(raw)) return ""
    const printable = raw.length === 1
    const letter = /^[a-z]$/.test(raw)
    const parts: string[] = []
    if (event.ctrlKey || event.metaKey) parts.push("mod")
    if (event.altKey) parts.push("alt")
    if (event.shiftKey && (!printable || letter)) parts.push("shift")
    return [...parts, raw].join("+")
}

/** The same keys written one way, so that "Shift+Mod+K" and "mod+shift+k" compare equal. */
export function normalKeys(keys: string): string {
    return keys
        .trim()
        .toLowerCase()
        .split(/\s+/)
        .filter(Boolean)
        .map((chord) => {
            const parts = chord.split("+")
            const key = parts.pop() || "+"
            const held = modifiers.filter((one) =>
                parts.some(
                    (part) => part === one || (one === "mod" && /^(ctrl|cmd|meta)$/.test(part)),
                ),
            )
            return [...held, key].join("+")
        })
        .join(" ")
}

const names: Record<string, string> = {
    escape: "Esc",
    enter: "Enter",
    space: "Space",
    arrowup: "↑",
    arrowdown: "↓",
    arrowleft: "←",
    arrowright: "→",
    backspace: "Backspace",
    delete: "Delete",
    tab: "Tab",
}

/** The keys as people read them, one string per chord: ["Ctrl", "K"] or ["G", "I"]. */
export function keyCaps(keys: string): string[][] {
    const mac = isMac()
    return normalKeys(keys)
        .split(" ")
        .filter(Boolean)
        .map((chord) =>
            chord.split("+").map((part) => {
                if (part === "mod") return mac ? "⌘" : "Ctrl"
                if (part === "alt") return mac ? "⌥" : "Alt"
                if (part === "shift") return mac ? "⇧" : "Shift"
                return names[part] ?? part.toUpperCase()
            }),
        )
}

/** The keys as one short text, for a tooltip: "Ctrl+K", "G then I". */
export const keysText = (keys: string) =>
    keyCaps(keys)
        .map((chord) => chord.join("+"))
        .join(" then ")

/** The keys for aria-keyshortcuts: "mod+k" is "Control+K Meta+K". A sequence has no such form, so it gives "". */
export function ariaKeys(keys: string): string {
    const chords = normalKeys(keys).split(" ")
    if (chords.length !== 1 || !chords[0]) return ""
    const parts = chords[0].split("+")
    const key = parts.pop()!
    const rest = parts
        .filter((one) => one !== "mod")
        .map((one) => one[0].toUpperCase() + one.slice(1))
    const main =
        key.length === 1
            ? key.toUpperCase()
            : key.replace(
                  /^(arrow)?(.)/,
                  (_, arrow, first) => (arrow ? "Arrow" : "") + first.toUpperCase(),
              )
    const one = (held: string[]) => [...held, ...rest, main].join("+")
    return parts.includes("mod") ? one(["Control"]) + " " + one(["Meta"]) : one([])
}
