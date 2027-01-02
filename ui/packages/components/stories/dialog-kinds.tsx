import { Clock, Lock, Paperclip, UserRound } from "lucide-react"
import { useState } from "react"
import {
    Button,
    DangerZone,
    DialogBody,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogSection,
    DialogSections,
    DialogTitle,
    Input,
    SearchInput,
    Stepper,
    Textarea,
} from "../src"

/** How much a story's dialog holds: a little, more than a laptop shows, or far more than any screen. */
export type Length = "short" | "long" | "very long"
const counts: Record<Length, number> = { short: 2, long: 12, "very long": 60 }

const sentence = "Reminders go out at the time you set, as you, and only to the places you choose."
export const titleOf = (length: Length, title: string) =>
    length === "very long"
        ? title + " for the weekly review of every open item in the Atlas project and its modules"
        : title

export function Fields({ length }: { length: Length }) {
    return Array.from({ length: counts[length] }, (_, at) => (
        <label key={at} className="grid gap-1.5">
            Field {at + 1}
            <Input defaultValue={at ? "" : "Weekly digest"} />
        </label>
    ))
}

export function Paragraphs({ length }: { length: Length }) {
    return Array.from({ length: counts[length] }, (_, at) => (
        <p key={at}>
            {at === 1 ? "https://example.test/a-very-long-address-without-any-breaks-" : ""}
            {sentence}
        </p>
    ))
}

export function Actions({ primary }: { primary: string }) {
    return (
        <DialogFooter>
            <Button variant="secondary">Cancel</Button>
            <Button>{primary}</Button>
        </DialogFooter>
    )
}

const steps = ["What", "When", "Where"]

export function StepsBody({ length }: { length: Length }) {
    const [step, setStep] = useState(0)
    return (
        <>
            <DialogHeader>
                <DialogTitle>{titleOf(length, "New reminder")}</DialogTitle>
                <Stepper
                    steps={steps}
                    current={step}
                    reached={2}
                    onStep={setStep}
                    className="mt-3"
                />
            </DialogHeader>
            <DialogBody>
                {/* Each step has another height; the frame keeps the tallest. */}
                <Fields length={step === 1 ? "short" : length} />
            </DialogBody>
            <DialogFooter>
                {step === 0 && (
                    <span className="mr-auto text-xs text-ink-faint">
                        Give it a title and a text to go on.
                    </span>
                )}
                <Button variant="secondary" onClick={() => setStep(Math.max(0, step - 1))}>
                    {step ? "Back" : "Cancel"}
                </Button>
                <Button onClick={() => setStep(Math.min(2, step + 1))}>
                    {step === 2 ? "Create reminder" : "Next"}
                </Button>
            </DialogFooter>
        </>
    )
}

const sections = [
    { id: "details", label: "Details", icon: <UserRound /> },
    { id: "access", label: "Access", icon: <Lock /> },
    { id: "sessions", label: "Sessions", icon: <Clock /> },
]

export function SectionsBody({ length }: { length: Length }) {
    const [tab, setTab] = useState("details")
    const shown = sections.find((one) => one.id === tab)!
    return (
        <>
            <DialogHeader>
                <DialogTitle>{titleOf(length, "Grace Hopper")}</DialogTitle>
                <DialogDescription>Created 3 Jan · Active today</DialogDescription>
            </DialogHeader>
            <DialogSections
                label="Parts of Grace Hopper"
                sections={sections}
                value={tab}
                onValueChange={setTab}
            >
                <DialogSection title={shown.label} description="One line about this part.">
                    <Fields length={length} />
                </DialogSection>
                {tab === "sessions" && (
                    <DangerZone>
                        <Button variant="danger" className="justify-self-start">
                            Deactivate…
                        </Button>
                    </DangerZone>
                )}
            </DialogSections>
            <Actions primary="Save" />
        </>
    )
}

export function ListBody({ length }: { length: Length }) {
    const rows = Array.from({ length: counts[length] * 2 }, (_, at) => `ATL-${300 + at}`)
    return (
        <>
            <DialogHeader>
                <DialogTitle>{titleOf(length, "Link existing items")}</DialogTitle>
                <SearchInput className="mt-2" aria-label="Find items" placeholder="Search" />
            </DialogHeader>
            <DialogBody className="gap-0 px-3" role="listbox" aria-label="Items">
                {rows.map((key) => (
                    <div
                        key={key}
                        role="option"
                        aria-selected={false}
                        className="flex h-row items-center gap-2 px-2"
                    >
                        <span className="text-ink-faint">{key}</span> An item to link
                    </div>
                ))}
            </DialogBody>
            <DialogFooter className="sm:justify-between">
                <span className="text-sm text-ink-faint">0 selected</span>
                <Button>Add sub-items</Button>
            </DialogFooter>
        </>
    )
}

export function CommandBody({ length }: { length: Length }) {
    const rows = Array.from({ length: counts[length] * 2 }, (_, at) => `Go to page ${at + 1}`)
    return (
        <>
            <DialogTitle className="sr-only">Commands</DialogTitle>
            <DialogHeader className="p-2! pl-3!">
                <SearchInput bare aria-label="Commands" placeholder="Type a command or search" />
            </DialogHeader>
            <DialogBody className="block p-1.5" role="listbox" aria-label="Commands">
                {rows.map((row) => (
                    <div
                        key={row}
                        role="option"
                        aria-selected={false}
                        className="rounded-md px-2 py-1.5"
                    >
                        {row}
                    </div>
                ))}
            </DialogBody>
            <DialogFooter className="flex-row gap-3 px-3 py-1.5 text-xs text-ink-faint max-md:hidden sm:justify-start">
                <span>↑↓ to move</span>
                <span>Enter to run</span>
                <span className="ml-auto">Esc to close</span>
            </DialogFooter>
        </>
    )
}

/** The frame the expanded comment plugs into: the mode's title, the editor as the body, attachments and Send. */
export function EditorBody({ length }: { length: Length }) {
    return (
        <>
            <DialogHeader>
                <DialogTitle>{titleOf(length, "Reply to Grace Hopper")}</DialogTitle>
            </DialogHeader>
            <DialogBody className="p-0">
                <Textarea
                    aria-label="Comment"
                    className="min-h-full flex-1 resize-none rounded-none border-0 px-5 py-3 shadow-none"
                    defaultValue={Array.from({ length: counts[length] }, () => sentence).join(
                        "\n\n",
                    )}
                />
            </DialogBody>
            <DialogFooter className="flex-row items-center">
                <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label="Attach a file"
                    className="mr-auto"
                >
                    <Paperclip />
                </Button>
                <Button>Send</Button>
            </DialogFooter>
        </>
    )
}
