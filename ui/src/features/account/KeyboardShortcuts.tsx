import { Button } from "@kam/ui"
import { useState } from "react"
import { ErrorText } from "../../shared/components/ErrorText"
import { KeyCaps } from "../../shared/components/KeyCaps"
import { chordOf, normalKeys } from "../../shared/keyboard/keys"
import {
    clashesOf,
    keysOf,
    remapShortcut,
    setKeyOverrides,
    useKeyOverrides,
} from "../../shared/keyboard/keyMap"
import { shortcutGroups, shortcuts, type Shortcut } from "../../shared/keyboard/shortcuts"
import { Aside, List, Row, RowText } from "../settings/components/Kit/Lists"
import { usePreferences } from "../../shared/api/hooks/preferences"

/** Changes the keys here at once, and on the person's account so every device gets them. */
function useSavedKeys() {
    const prefs = usePreferences()
    return {
        error: prefs.error,
        remap(id: string, keys?: string) {
            remapShortcut(id, keys)
            if (keys) prefs.change({ keyboard: { keys: { [id]: [keys] } } })
            else prefs.reset("keyboard.keys." + id)
        },
        resetAll() {
            setKeyOverrides({})
            prefs.reset("keyboard.keys")
        },
    }
}

/** Every shortcut with its keys, and a way to record others. */
export function KeyboardShortcuts() {
    const overrides = useKeyOverrides()
    const saved = useSavedKeys()
    const [recording, setRecording] = useState("")
    return (
        <div className="grid gap-8" data-keys-shown>
            <ErrorText error={saved.error} />
            {shortcutGroups().map((group) => (
                <div key={group} className="grid gap-2">
                    <h3 className="text-sm font-semibold">{group}</h3>
                    <List label={group}>
                        {(shortcuts as readonly Shortcut[])
                            .filter((one) => one.group === group)
                            .map((one) => (
                                <Row key={one.id} className="py-2">
                                    {recording === one.id ? (
                                        <KeyRecorder
                                            shortcut={one}
                                            save={(keys) => saved.remap(one.id, keys)}
                                            onDone={() => setRecording("")}
                                        />
                                    ) : (
                                        <>
                                            <RowText
                                                title={one.label}
                                                about={
                                                    overrides[one.id] ? "Changed by you" : undefined
                                                }
                                            />
                                            <KeyCaps keys={keysOf(one.id)} />
                                            <Button
                                                type="button"
                                                variant="outline"
                                                size="sm"
                                                onClick={() => setRecording(one.id)}
                                            >
                                                Change
                                            </Button>
                                            {overrides[one.id] && (
                                                <Button
                                                    type="button"
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => saved.remap(one.id)}
                                                >
                                                    Reset
                                                </Button>
                                            )}
                                        </>
                                    )}
                                </Row>
                            ))}
                    </List>
                </div>
            ))}
            {Object.keys(overrides).length > 0 && (
                <Button
                    type="button"
                    variant="outline"
                    className="justify-self-start"
                    onClick={saved.resetAll}
                >
                    Reset all shortcuts
                </Button>
            )}
        </div>
    )
}

/** Listens for the new keys: one press, or two in a row for a sequence such as G then I. */
function KeyRecorder({
    shortcut,
    save,
    onDone,
}: {
    shortcut: Shortcut
    save: (keys: string) => void
    onDone: () => void
}) {
    const [keys, setKeys] = useState("")
    const clashes = clashesOf(shortcut.id, keys)
    return (
        <>
            <RowText
                title={shortcut.label}
                about={
                    clashes.length
                        ? "Already used by " + clashes.map((one) => one.label).join(", ")
                        : keys
                          ? "Save, or press other keys"
                          : "Press the new keys"
                }
            />
            <button
                type="button"
                // The recorder takes every key while it has focus, so that Tab can be chosen too. Esc cancels, as it
                // does everywhere else.
                // oxlint-disable-next-line jsx-a11y/no-autofocus -- pressing Change moves straight to the keys
                autoFocus
                aria-label={"New keys for " + shortcut.label}
                className="min-h-8 min-w-24 rounded-md border border-dashed px-2 text-sm"
                onKeyDown={(event) => {
                    const chord = chordOf(event)
                    if (!chord) return
                    event.preventDefault()
                    event.stopPropagation()
                    if (chord === "escape") return onDone()
                    const last = keys.split(" ").filter(Boolean)
                    setKeys(normalKeys([...(last.length === 1 ? last : []), chord].join(" ")))
                }}
            >
                {keys ? <KeyCaps keys={keys} /> : <Aside>Waiting for keys</Aside>}
            </button>
            <Button
                type="button"
                size="sm"
                disabled={!keys || clashes.length > 0}
                onClick={() => {
                    save(keys)
                    onDone()
                }}
            >
                Save
            </Button>
            <Button type="button" variant="ghost" size="sm" onClick={onDone}>
                Cancel
            </Button>
        </>
    )
}
