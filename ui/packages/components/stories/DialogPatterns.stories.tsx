import type { Meta, StoryObj } from "@storybook/react-vite"
import { Clock, Lock, UserRound } from "lucide-react"
import { useState } from "react"
import {
    Button,
    DangerZone,
    Dialog,
    DialogBody,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogSection,
    DialogSections,
    DialogTitle,
    DialogTrigger,
    Input,
    Stepper,
} from "../src"

export default { title: "Overlays/Dialog patterns" } satisfies Meta

const steps = ["What", "When", "Where"]

function CreateFlow() {
    const [step, setStep] = useState(0)
    const [reached, setReached] = useState(0)
    const last = step === steps.length - 1
    return (
        <Dialog>
            <DialogTrigger render={<Button />}>New reminder</DialogTrigger>
            <DialogContent size="md">
                <DialogHeader>
                    <DialogTitle>New reminder</DialogTitle>
                    <Stepper
                        steps={steps}
                        current={step}
                        reached={reached}
                        onStep={setStep}
                        className="mt-3"
                    />
                </DialogHeader>
                <DialogBody className="sm:h-64">
                    <label>
                        {steps[step]}
                        <Input />
                    </label>
                </DialogBody>
                <DialogFooter>
                    <Button variant="secondary" onClick={() => setStep(Math.max(0, step - 1))}>
                        {step ? "Back" : "Cancel"}
                    </Button>
                    <Button
                        onClick={() => {
                            if (last) return
                            setStep(step + 1)
                            setReached(Math.max(reached, step + 1))
                        }}
                    >
                        {last ? "Create reminder" : "Next"}
                    </Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    )
}

/** A create flow: one step at a time under the title, Back and Next in the footer. */
export const Steps: StoryObj = { render: () => <CreateFlow /> }

const sections = [
    { id: "details", label: "Details", icon: <UserRound /> },
    { id: "access", label: "Access", icon: <Lock /> },
    { id: "sessions", label: "Sessions", icon: <Clock /> },
]

function EditDialog() {
    const [tab, setTab] = useState("details")
    const shown = sections.find((one) => one.id === tab)!
    return (
        <Dialog>
            <DialogTrigger render={<Button />}>Edit person</DialogTrigger>
            <DialogContent size="lg">
                <DialogHeader>
                    <DialogTitle>Grace Hopper</DialogTitle>
                    <DialogDescription>Created 3 Jan · Active today</DialogDescription>
                </DialogHeader>
                <DialogSections
                    label="Parts of Grace Hopper"
                    sections={sections}
                    value={tab}
                    onValueChange={setTab}
                >
                    <DialogSection title={shown.label} description="One line about this part.">
                        <label>
                            Name
                            <Input defaultValue="Grace Hopper" />
                        </label>
                    </DialogSection>
                    {tab === "sessions" && (
                        <DangerZone>
                            <Button variant="danger" className="justify-self-start">
                                Deactivate…
                            </Button>
                        </DangerZone>
                    )}
                </DialogSections>
                <DialogFooter>
                    <Button variant="secondary">Close</Button>
                    <Button>Save</Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    )
}

/** An edit dialog: its sections on the left, the chosen one on the right, destructive actions in a danger zone. */
export const Sections: StoryObj = { render: () => <EditDialog /> }
