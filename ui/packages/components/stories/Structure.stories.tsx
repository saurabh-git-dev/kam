import type { Meta, StoryObj } from "@storybook/react-vite"
import { useState } from "react"
import {
    ResizeEdge as ResizeEdgeRoot,
    Accordion as AccordionRoot,
    AccordionItem,
    AccordionTrigger,
    AccordionContent,
    Collapsible as CollapsibleRoot,
    CollapsibleTrigger,
    Button,
    CollapsibleContent,
    Breadcrumb as BreadcrumbRoot,
    BreadcrumbList,
    BreadcrumbItem,
    BreadcrumbSeparator,
    BreadcrumbPage,
    ScrollArea as ScrollAreaRoot,
    Card as CardRoot,
    CardHeader,
    CardTitle,
    CardDescription,
    CardContent,
    Badge,
    AspectRatio as AspectRatioRoot,
    PersonAvatar,
    Kbd,
    Separator as SeparatorRoot,
    Item as ItemRoot,
    ItemContent,
    ItemTitle,
    ItemDescription,
    Table as TableRoot,
    TableHeader,
    TableRow,
    TableHead,
    TableBody,
    TableCell,
    Pagination as PaginationRoot,
    PaginationContent,
    PaginationItem,
    PaginationLink,
    PaginationEllipsis,
} from "../src"

export default { title: "Structure/Components" } satisfies Meta

export const Accordion: StoryObj = {
    render: () => (
        <AccordionRoot collapsible defaultValue={["links"]}>
            <AccordionItem value="links">
                <AccordionTrigger>Related work</AccordionTrigger>
                <AccordionContent>3 linked items</AccordionContent>
            </AccordionItem>
            <AccordionItem value="history">
                <AccordionTrigger>History</AccordionTrigger>
                <AccordionContent>Created yesterday</AccordionContent>
            </AccordionItem>
        </AccordionRoot>
    ),
}

export const Collapsible: StoryObj = {
    render: () => (
        <CollapsibleRoot>
            <CollapsibleTrigger render={<Button variant="outline" />}>
                Show more details
            </CollapsibleTrigger>
            <CollapsibleContent className="mt-3 text-sm">
                Last reviewed this week
            </CollapsibleContent>
        </CollapsibleRoot>
    ),
}

export const Breadcrumb: StoryObj = {
    render: () => (
        <BreadcrumbRoot>
            <BreadcrumbList>
                <BreadcrumbItem>Workspace</BreadcrumbItem>
                <BreadcrumbSeparator />
                <BreadcrumbItem>Wiki</BreadcrumbItem>
                <BreadcrumbSeparator />
                <BreadcrumbItem>
                    <BreadcrumbPage>Handbook</BreadcrumbPage>
                </BreadcrumbItem>
            </BreadcrumbList>
        </BreadcrumbRoot>
    ),
}

function ResizablePanel() {
    const [width, setWidth] = useState(300)
    return (
        <div className="flex h-48 rounded-lg border">
            <div className="relative border-r bg-sub p-3 text-sm" style={{ width }}>
                {width} px wide. Drag the edge, or focus it and press the arrow keys.
                <ResizeEdgeRoot
                    label="Width of the list"
                    width={width}
                    min={220}
                    max={480}
                    onWidthChange={setWidth}
                />
            </div>
            <div className="grow p-3 text-sm">The page</div>
        </div>
    )
}

export const ResizeEdge: StoryObj = { render: () => <ResizablePanel /> }

export const ScrollArea: StoryObj = {
    render: () => (
        <ScrollAreaRoot className="h-48 rounded-lg border">
            {Array.from({ length: 30 }, (_, i) => (
                <div className="border-b p-3 text-sm" key={i}>
                    Revision {30 - i}
                </div>
            ))}
        </ScrollAreaRoot>
    ),
}

export const Card: StoryObj = {
    render: () => (
        <CardRoot>
            <CardHeader>
                <CardTitle>Knowledge base</CardTitle>
                <CardDescription>12 pages · 3 editors</CardDescription>
            </CardHeader>
            <CardContent>
                <Badge variant="secondary">Workspace</Badge>
            </CardContent>
        </CardRoot>
    ),
}

export const AspectRatio: StoryObj = {
    render: () => (
        <AspectRatioRoot
            ratio={16 / 9}
            className="grid place-items-center rounded-lg bg-hover text-ink"
        >
            16:9 cover preview
        </AspectRatioRoot>
    ),
}

export const Avatar: StoryObj = {
    render: () => (
        <div className="flex gap-2">
            <PersonAvatar name="Alex Morgan" />
            <PersonAvatar name="Rae Lee" />
            <PersonAvatar />
        </div>
    ),
}

export const Keyboard: StoryObj = {
    render: () => (
        <div className="flex items-center gap-2 text-sm">
            Command menu <Kbd>Ctrl</Kbd>
            <Kbd>K</Kbd>
        </div>
    ),
}

export const Separator: StoryObj = {
    render: () => (
        <div className="space-y-3 text-sm">
            Pinned pages
            <SeparatorRoot />
            All pages
        </div>
    ),
}

export const Item: StoryObj = {
    render: () => (
        <ItemRoot variant="outline">
            <ItemContent>
                <ItemTitle>Release checklist</ItemTitle>
                <ItemDescription>Updated yesterday</ItemDescription>
            </ItemContent>
            <Badge>Published</Badge>
        </ItemRoot>
    ),
}

export const Table: StoryObj = {
    render: () => (
        <TableRoot>
            <TableHeader>
                <TableRow>
                    <TableHead>Name</TableHead>
                    <TableHead>Access</TableHead>
                </TableRow>
            </TableHeader>
            <TableBody>
                {["Alex Morgan", "Rae Lee"].map((name) => (
                    <TableRow key={name}>
                        <TableCell>{name}</TableCell>
                        <TableCell>Member</TableCell>
                    </TableRow>
                ))}
            </TableBody>
        </TableRoot>
    ),
}

export const Pagination: StoryObj = {
    render: () => (
        <PaginationRoot>
            <PaginationContent>
                <PaginationItem>
                    <PaginationLink isActive>1</PaginationLink>
                </PaginationItem>
                <PaginationItem>
                    <PaginationLink>2</PaginationLink>
                </PaginationItem>
                <PaginationItem>
                    <PaginationEllipsis />
                </PaginationItem>
            </PaginationContent>
        </PaginationRoot>
    ),
}
