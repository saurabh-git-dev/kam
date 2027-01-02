import type { Meta, StoryObj } from "@storybook/react-vite"
import { Pin } from "lucide-react"
import {
    Dialog as DialogRoot,
    DialogTrigger,
    Button,
    DialogBody,
    DialogContent,
    DialogHeader,
    DialogTitle,
    DialogDescription,
    Input,
    DialogFooter,
    DialogClose,
    AlertDialog as AlertDialogRoot,
    AlertDialogTrigger,
    AlertDialogContent,
    AlertDialogHeader,
    AlertDialogTitle,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogCancel,
    AlertDialogAction,
    Sheet as SheetRoot,
    SheetTrigger,
    SheetContent,
    SheetHeader,
    SheetTitle,
    SheetDescription,
    Label,
    Switch,
    Textarea,
    Popover as PopoverRoot,
    PopoverTrigger,
    PopoverContent,
    Checkbox,
    DropdownMenu as DropdownMenuRoot,
    DropdownMenuTrigger,
    DropdownMenuContent,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuRadioGroup,
    DropdownMenuRadioItem,
    Tooltip as TooltipRoot,
    TooltipTrigger,
    TooltipContent,
} from "../src"

export default { title: "Overlays/Components" } satisfies Meta

export const Dialog: StoryObj = {
    render: () => (
        <DialogRoot>
            <DialogTrigger render={<Button />}>New project</DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Create project</DialogTitle>
                    <DialogDescription>Choose a name for this workspace.</DialogDescription>
                </DialogHeader>
                <Input aria-label="Project name" placeholder="Project name" />
                <DialogFooter>
                    <DialogClose render={<Button variant="secondary" />}>Cancel</DialogClose>
                    <Button>Create</Button>
                </DialogFooter>
            </DialogContent>
        </DialogRoot>
    ),
}

// R39: a body taller than the window scrolls, and the header and footer stay in place.
export const LongDialog: StoryObj = {
    render: () => (
        <DialogRoot>
            <DialogTrigger render={<Button />}>Import items</DialogTrigger>
            <DialogContent size="md">
                <DialogHeader>
                    <DialogTitle>Import items</DialogTitle>
                    <DialogDescription>Choose the columns to bring in.</DialogDescription>
                </DialogHeader>
                <DialogBody>
                    {Array.from({ length: 40 }, (_, index) => (
                        <Input key={index} aria-label={"Column " + (index + 1)} />
                    ))}
                </DialogBody>
                <DialogFooter>
                    <DialogClose render={<Button variant="secondary" />}>Cancel</DialogClose>
                    <Button size="lg">Import</Button>
                </DialogFooter>
            </DialogContent>
        </DialogRoot>
    ),
}

export const AlertDialog: StoryObj = {
    render: () => (
        <AlertDialogRoot>
            <AlertDialogTrigger render={<Button variant="destructive" />}>
                Archive page
            </AlertDialogTrigger>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>Archive this page?</AlertDialogTitle>
                    <AlertDialogDescription>
                        You can restore it from the archive.
                    </AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <AlertDialogAction>Archive</AlertDialogAction>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialogRoot>
    ),
}

export const Sheet: StoryObj = {
    render: () => (
        <SheetRoot>
            <SheetTrigger render={<Button />}>Item details</SheetTrigger>
            <SheetContent>
                <SheetHeader>
                    <SheetTitle>Update the handbook</SheetTitle>
                    <SheetDescription>Project documentation</SheetDescription>
                </SheetHeader>
                <div className="space-y-4 px-4">
                    <Label>
                        <Switch />
                        Follow changes
                    </Label>
                    <Textarea aria-label="Description" placeholder="Add a description…" />
                </div>
            </SheetContent>
        </SheetRoot>
    ),
}

export const Popover: StoryObj = {
    render: () => (
        <PopoverRoot>
            <PopoverTrigger render={<Button variant="outline" />}>Filters</PopoverTrigger>
            <PopoverContent className="space-y-3">
                <Label>
                    <Checkbox />
                    Assigned to me
                </Label>
                <Label>
                    <Checkbox />
                    Due this week
                </Label>
            </PopoverContent>
        </PopoverRoot>
    ),
}

export const DropdownMenu: StoryObj = {
    render: () => (
        <DropdownMenuRoot>
            <DropdownMenuTrigger render={<Button variant="outline" />}>
                Display options
            </DropdownMenuTrigger>
            <DropdownMenuContent>
                <DropdownMenuLabel>Group by</DropdownMenuLabel>
                <DropdownMenuSeparator />
                <DropdownMenuRadioGroup defaultValue="state">
                    <DropdownMenuRadioItem value="state">State</DropdownMenuRadioItem>
                    <DropdownMenuRadioItem value="priority">Priority</DropdownMenuRadioItem>
                </DropdownMenuRadioGroup>
            </DropdownMenuContent>
        </DropdownMenuRoot>
    ),
}

export const Tooltip: StoryObj = {
    render: () => (
        <TooltipRoot>
            <TooltipTrigger render={<Button size="icon" aria-label="Pin page" />}>
                <Pin />
            </TooltipTrigger>
            <TooltipContent>Pin to sidebar</TooltipContent>
        </TooltipRoot>
    ),
}
