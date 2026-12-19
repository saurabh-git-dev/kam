import type { Meta, StoryObj } from "@storybook/react-vite"
import { useState } from "react"
import {
    Bell,
    BookOpen,
    Boxes,
    CheckCheck,
    CircleCheck,
    Clock,
    FileText,
    GitPullRequest,
    Hash,
    Inbox,
    Link2,
    Lock,
    Paperclip,
    ShieldCheck,
    UserPlus,
    Users,
} from "lucide-react"
import {
    Button,
    Label,
    Switch,
    PersonAvatar,
    PropertyChip,
    NativeSelect,
    NativeSelectOption,
    SearchField,
    LabelChip,
    AvatarGroup,
    Avatar,
    AvatarFallback,
    AvatarGroupCount,
} from "../src"

export default { title: "Workspace/Patterns" } satisfies Meta

export const Integrations: StoryObj = {
    render: () => (
        <div className="space-y-5">
            <h2 className="flex items-center gap-2 font-semibold">
                <Boxes size={18} className="text-primary" />
                Project integrations
            </h2>
            <div className="flex flex-wrap items-center gap-2">
                <Hash size={16} className="text-violet-500" />
                Slack
                <PropertyChip icon={CircleCheck} tone="text-emerald-500">
                    Connected
                </PropertyChip>
                <PropertyChip icon={Lock}>Private channel</PropertyChip>
            </div>
            <Label>
                <Switch />
                Send status updates to linked threads
            </Label>
            <div className="flex flex-wrap items-center gap-2 border-t pt-4">
                <GitPullRequest size={16} className="text-emerald-600" />
                GitHub<PropertyChip icon={ShieldCheck}>Repository access</PropertyChip>
            </div>
            <Label>
                <Switch defaultChecked />
                Show linked pull requests
            </Label>
        </div>
    ),
}

export const Members: StoryObj = {
    render: () => (
        <div className="space-y-4">
            <h2 className="flex items-center gap-2 font-semibold">
                <Users size={18} className="text-primary" />
                Project members
            </h2>
            {["Alex Morgan", "Rae Lee", "Sam Davis"].map((name, i) => (
                <div key={name} className="flex flex-wrap items-center gap-2 text-sm">
                    <PersonAvatar name={name} />
                    <span className="mr-auto">{name}</span>
                    <NativeSelect
                        aria-label={"Role for " + name}
                        defaultValue={i ? "Member" : "Admin"}
                    >
                        {["Admin", "Member", "Viewer"].map((role) => (
                            <NativeSelectOption key={role}>{role}</NativeSelectOption>
                        ))}
                    </NativeSelect>
                </div>
            ))}
            <AvatarGroup>
                {["AM", "RL", "SD"].map((v) => (
                    <Avatar key={v}>
                        <AvatarFallback>{v}</AvatarFallback>
                    </Avatar>
                ))}
                <AvatarGroupCount>+2</AvatarGroupCount>
            </AvatarGroup>
        </div>
    ),
}

function Notifications() {
    const [read, setRead] = useState(false)
    return (
        <div className="divide-y">
            <div className="flex flex-wrap items-center justify-between gap-2 pb-3">
                <h2 className="flex items-center gap-2 font-semibold">
                    <Inbox size={17} className="text-primary" />
                    Inbox
                </h2>
                <Button variant="outline" size="sm" disabled={read} onClick={() => setRead(true)}>
                    <CheckCheck />
                    Mark all read
                </Button>
            </div>
            {["Assigned to you", "Review requested", "Due tomorrow"].map((title, i) => {
                const Icon = [UserPlus, Bell, Clock][i]
                return (
                    <div key={title} className="flex items-center gap-3 py-3 text-sm">
                        <Icon
                            size={16}
                            className={["text-primary", "text-violet-500", "text-amber-600"][i]}
                        />
                        <div className="flex-1">
                            <span className="text-xs text-muted-foreground">{title}</span>
                            <p>
                                {
                                    [
                                        "Review the page tree",
                                        "Update the handbook",
                                        "Publish release notes",
                                    ][i]
                                }
                            </p>
                        </div>
                        {!read && (
                            <span
                                aria-label="Unread"
                                role="img"
                                className="size-2 rounded-full bg-primary"
                            />
                        )}
                    </div>
                )
            })}
        </div>
    )
}

function Results() {
    const [query, setQuery] = useState("")
    const list = [
        "Project brief",
        "Release notes",
        "Review onboarding",
        "Navigation changes",
    ].filter((v) => v.toLowerCase().includes(query.toLowerCase()))
    return (
        <div className="space-y-3">
            <SearchField label="Search workspace" value={query} onChange={setQuery} />
            {list.map((title) => (
                <div
                    className="flex flex-wrap items-center gap-2 border-b pb-3 text-sm"
                    key={title}
                >
                    <FileText size={15} className="text-primary" />
                    <span className="mr-auto">{title}</span>
                    <PropertyChip icon={BookOpen}>Wiki</PropertyChip>
                    <LabelChip label={{ name: "Docs", color: "#a855f7" }} />
                </div>
            ))}
            {!list.length && (
                <p role="status" className="text-sm text-muted-foreground">
                    No matches
                </p>
            )}
        </div>
    )
}
export const InboxPreview: StoryObj = { render: () => <Notifications /> }
export const SearchResults: StoryObj = { render: () => <Results /> }
export const RelatedWork: StoryObj = {
    render: () => (
        <div className="flex flex-wrap gap-2">
            <PropertyChip icon={Link2} tone="text-primary">
                Blocks UI-24
            </PropertyChip>
            <PropertyChip icon={GitPullRequest} tone="text-emerald-500">
                PR #316
            </PropertyChip>
            <PropertyChip icon={Paperclip}>design.pdf</PropertyChip>
        </div>
    ),
}
