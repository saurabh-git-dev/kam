import type { Meta, StoryObj } from "@storybook/react-vite"
import type { ReactNode } from "react"
import { Filter, MoreHorizontal, Plus, Settings, Tag } from "lucide-react"
import {
    Badge,
    Button,
    Checkbox,
    CheckboxField,
    ColorSwatches,
    Chip,
    IconButton,
    Input,
    Kbd,
    KbdGroup,
    LabelChip,
    RadioCard,
    RadioGroup,
    RadioGroupItem,
    Segmented,
    SegmentedItem,
    Switch,
    Tabs,
    TabsContent,
    TabsList,
    TabsTrigger,
    Textarea,
} from "../src"

// Every control and its variants on one page, to compare them in both themes and the three densities (R36).
export default { title: "Controls/All" } satisfies Meta

function Line({ name, children }: { name: string; children: ReactNode }) {
    return (
        <div className="flex flex-wrap items-center gap-3 py-2">
            <span className="w-24 text-xs text-ink-faint">{name}</span>
            {children}
        </div>
    )
}

const variants = ["primary", "secondary", "ghost", "danger", "destructive", "link"] as const
const sizes = ["sm", "md", "lg"] as const

export const Buttons: StoryObj = {
    render: () => (
        <div>
            {variants.map((variant) => (
                <Line key={variant} name={variant}>
                    {sizes.map((size) => (
                        <Button key={size} variant={variant} size={size}>
                            <Plus /> New item
                        </Button>
                    ))}
                    <Button variant={variant} disabled>
                        Disabled
                    </Button>
                </Line>
            ))}
            <Line name="with keys">
                <Button>
                    Create <Kbd>C</Kbd>
                </Button>
                <Button variant="secondary">
                    Search <Kbd>/</Kbd>
                </Button>
            </Line>
        </div>
    ),
}

export const IconButtons: StoryObj = {
    render: () => (
        <div>
            <Line name="ghost">
                <IconButton label="More" size="xs">
                    <MoreHorizontal />
                </IconButton>
                <IconButton label="More">
                    <MoreHorizontal />
                </IconButton>
                <IconButton label="Settings" size="md">
                    <Settings />
                </IconButton>
                <IconButton label="Filter" aria-pressed>
                    <Filter />
                </IconButton>
            </Line>
            <Line name="secondary">
                <IconButton label="Add" variant="secondary" size="md" shortcut={<Kbd>C</Kbd>}>
                    <Plus />
                </IconButton>
                <IconButton label="Add" variant="secondary" size="md" disabled>
                    <Plus />
                </IconButton>
            </Line>
        </div>
    ),
}

export const ChipsAndBadges: StoryObj = {
    render: () => (
        <div>
            <Line name="chip">
                <Chip>
                    <Tag /> Default
                </Chip>
                <Chip variant="on">On</Chip>
                <Chip variant="dashed">
                    <Plus /> Add label
                </Chip>
                <Chip variant="ghost">Ghost</Chip>
                <Chip variant="meta">
                    <Tag /> 3
                </Chip>
                <Chip render={<button type="button" aria-label="Filter by label" />}>
                    A button chip
                </Chip>
            </Line>
            <Line name="label">
                <LabelChip label={{ name: "Frontend", color: "#3586f5" }} />
                <LabelChip label={{ name: "Bug", color: "#f43f5e" }} />
            </Line>
            <Line name="badge">
                <Badge>4</Badge>
                <Badge variant="secondary">12</Badge>
                <Badge variant="ok">Done</Badge>
                <Badge variant="warn">Late</Badge>
                <Badge variant="destructive">Failed</Badge>
                <Badge variant="outline">Draft</Badge>
            </Line>
            <Line name="kbd">
                <Kbd>C</Kbd>
                <KbdGroup>
                    <Kbd>Ctrl</Kbd>
                    <Kbd>K</Kbd>
                </KbdGroup>
            </Line>
        </div>
    ),
}

export const Choices: StoryObj = {
    render: () => (
        <div>
            <Line name="checkbox">
                <Checkbox aria-label="Off" />
                <Checkbox aria-label="On" defaultChecked />
                <Checkbox aria-label="Disabled" disabled />
                <Checkbox aria-label="Invalid" aria-invalid />
            </Line>
            <Line name="colour swatches">
                <ColorSwatches
                    colors={["#64748b", "#2563eb", "#16a34a", "#dc2626"]}
                    value="#2563eb"
                    custom
                    onChange={() => {}}
                />
            </Line>
            <Line name="radio cards">
                <RadioGroup defaultValue="page" aria-label="Sign-in" className="grid-cols-2">
                    <RadioCard
                        value="page"
                        label="Sign-in page"
                        hint="Each person signs in there."
                    />
                    <RadioCard value="key" label="Shared key" hint="One key for everyone." />
                </RadioGroup>
            </Line>
            <Line name="checkbox field">
                <CheckboxField
                    label="Send invitation email"
                    hint="They get a link to choose a password."
                    defaultChecked
                />
            </Line>
            <Line name="switch">
                <Switch aria-label="Off" />
                <Switch aria-label="On" defaultChecked />
                <Switch aria-label="Small" size="sm" defaultChecked />
                <Switch aria-label="Disabled" disabled />
            </Line>
            <Line name="radio">
                <RadioGroup defaultValue="board" aria-label="View" className="flex w-auto">
                    <RadioGroupItem value="board" aria-label="Board" />
                    <RadioGroupItem value="list" aria-label="List" />
                    <RadioGroupItem value="table" aria-label="Table" disabled />
                </RadioGroup>
            </Line>
            <Line name="segmented">
                <Segmented defaultValue={["board"]} aria-label="Layout">
                    <SegmentedItem value="board">Board</SegmentedItem>
                    <SegmentedItem value="list">List</SegmentedItem>
                    <SegmentedItem value="table">Table</SegmentedItem>
                </Segmented>
            </Line>
        </div>
    ),
}

export const Fields: StoryObj = {
    render: () => (
        <div className="grid max-w-sm gap-3">
            <Input aria-label="Title" placeholder="Title" />
            <Input aria-label="Invalid" aria-invalid defaultValue="Too long" />
            <Input aria-label="Disabled" disabled placeholder="Disabled" />
            <Textarea aria-label="Description" placeholder="Add a description" />
        </div>
    ),
}

export const TabStrips: StoryObj = {
    render: () => (
        <div className="grid gap-6">
            {(["default", "line"] as const).map((variant) => (
                <Tabs key={variant} defaultValue="comments">
                    <TabsList variant={variant}>
                        <TabsTrigger value="comments">Comments</TabsTrigger>
                        <TabsTrigger value="activity">Activity</TabsTrigger>
                        <TabsTrigger value="links" disabled>
                            Links
                        </TabsTrigger>
                    </TabsList>
                    <TabsContent value="comments">The comments.</TabsContent>
                    <TabsContent value="activity">What changed.</TabsContent>
                </Tabs>
            ))}
        </div>
    ),
}
