import type { Meta, StoryObj } from "@storybook/react-vite"
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
    Dialog,
    DialogBody,
    DialogContent,
    DialogDescription,
    DialogHeader,
    DialogTitle,
} from "../src"
import {
    Actions,
    CommandBody,
    EditorBody,
    Fields,
    ListBody,
    Paragraphs,
    SectionsBody,
    StepsBody,
    titleOf,
    type Length,
} from "./dialog-kinds"

/**
 * Every kind of dialog on the one frame, open, with a little, a lot or far too much in it. Resize the window, or
 * turn on touch in the browser's tools: the header and footer stay, the body alone scrolls, and below md it fills the
 * screen (a confirm never does).
 */
export default {
    title: "Overlays/Dialog kinds",
    args: { length: "short" },
    argTypes: { length: { control: "inline-radio", options: ["short", "long", "very long"] } },
    parameters: { layout: "fullscreen" },
} satisfies Meta<{ length: Length }>

type Story = StoryObj<{ length: Length }>

export const Confirm: Story = {
    render: ({ length }) => (
        <AlertDialog defaultOpen>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>{titleOf(length, "Delete this view?")}</AlertDialogTitle>
                    <AlertDialogDescription>
                        <Paragraphs length={length} />
                    </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <AlertDialogAction variant="danger">Delete</AlertDialogAction>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    ),
}

export const Form: Story = {
    render: ({ length }) => (
        <Dialog defaultOpen dirty>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>{titleOf(length, "New webhook")}</DialogTitle>
                    <DialogDescription>
                        Press Esc: it asks before it drops what you typed.
                    </DialogDescription>
                </DialogHeader>
                <DialogBody>
                    <Fields length={length} />
                </DialogBody>
                <Actions primary="Save" />
            </DialogContent>
        </Dialog>
    ),
}

export const Steps: Story = {
    render: ({ length }) => (
        <Dialog defaultOpen>
            <DialogContent kind="steps">
                <StepsBody length={length} />
            </DialogContent>
        </Dialog>
    ),
}

export const Sections: Story = {
    render: ({ length }) => (
        <Dialog defaultOpen>
            <DialogContent kind="sections">
                <SectionsBody length={length} />
            </DialogContent>
        </Dialog>
    ),
}

export const List: Story = {
    render: ({ length }) => (
        <Dialog defaultOpen>
            <DialogContent kind="list">
                <ListBody length={length} />
            </DialogContent>
        </Dialog>
    ),
}

export const Command: Story = {
    render: ({ length }) => (
        <Dialog defaultOpen>
            <DialogContent kind="command" showCloseButton={false}>
                <CommandBody length={length} />
            </DialogContent>
        </Dialog>
    ),
}

export const Editor: Story = {
    render: ({ length }) => (
        <Dialog defaultOpen>
            <DialogContent kind="editor">
                <EditorBody length={length} />
            </DialogContent>
        </Dialog>
    ),
}

export const Busy: Story = {
    render: ({ length }) => (
        <Dialog defaultOpen busy>
            <DialogContent size="sm">
                <DialogHeader>
                    <DialogTitle>{titleOf(length, "Saving the person")}</DialogTitle>
                </DialogHeader>
                <DialogBody>
                    <Paragraphs length={length} />
                </DialogBody>
                <Actions primary="Saving…" />
            </DialogContent>
        </Dialog>
    ),
}
