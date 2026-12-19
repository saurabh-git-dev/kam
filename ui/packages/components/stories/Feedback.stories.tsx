import type { Meta, StoryObj } from "@storybook/react-vite"
import { Info } from "lucide-react"
import {
    Alert as AlertRoot,
    AlertTitle,
    AlertDescription,
    Empty as EmptyRoot,
    EmptyHeader,
    EmptyTitle,
    EmptyDescription,
    Skeleton as SkeletonRoot,
    Button,
    Spinner as SpinnerRoot,
    Progress as ProgressRoot,
} from "../src"

export default { title: "Feedback/Components" } satisfies Meta

export const Alert: StoryObj = {
    render: () => (
        <AlertRoot>
            <Info />
            <AlertTitle>Read-only access</AlertTitle>
            <AlertDescription>Only project editors can change this page.</AlertDescription>
        </AlertRoot>
    ),
}

export const SaveConflict: StoryObj = {
    render: () => (
        <AlertRoot variant="destructive">
            <AlertTitle>There is a newer revision</AlertTitle>
            <AlertDescription>
                Your draft is still available. Compare both versions before saving.
            </AlertDescription>
        </AlertRoot>
    ),
}

export const Empty: StoryObj = {
    render: () => (
        <EmptyRoot>
            <EmptyHeader>
                <EmptyTitle>No work items</EmptyTitle>
                <EmptyDescription>Change your filters to show more results.</EmptyDescription>
            </EmptyHeader>
        </EmptyRoot>
    ),
}

export const Skeleton: StoryObj = {
    render: () => (
        <div aria-busy="true" className="space-y-3">
            <SkeletonRoot className="h-6 w-1/2" />
            <SkeletonRoot className="h-4 w-full" />
            <SkeletonRoot className="h-4 w-2/3" />
        </div>
    ),
}

export const Spinner: StoryObj = {
    render: () => (
        <Button disabled>
            <SpinnerRoot />
            Saving…
        </Button>
    ),
}

export const Progress: StoryObj = {
    render: () => <ProgressRoot aria-label="Module completion" value={65} />,
}
