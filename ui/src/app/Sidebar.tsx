import { Button } from "@kam/ui"
import { Suspense } from "react"
import {
    BellRing,
    BookOpen,
    Inbox,
    Keyboard,
    ListChecks,
    LogOut,
    MessageSquare,
    PanelLeft,
    Search,
    Settings2,
    Sparkles,
    UserRound,
} from "@kam/ui/icons"
import { AppLink } from "../shared/components/AppLink"
import { AppMark } from "../shared/components/AppMark"
import { openCommandMenu } from "../shared/components/CommandMenu"
import { KeyCaps } from "../shared/components/KeyCaps"
import { PoweredBy } from "../shared/components/PoweredBy"
import { keysText } from "../shared/keyboard/keys"
import { useShortcutKeys } from "../shared/keyboard/keyMap"
import { useFeature } from "../shared/lib/features"
import { can, useMe } from "../shared/lib/me"
import type { Area } from "../features/projects/projectArea"
import { PilotDot, ReleaseDot, ThemeMenu } from "./pages"
import { navLink, ProjectEntry, unreadBadge } from "./ProjectEntry"
import { openShortcutSheet } from "./WorkspaceKeys"

const links = [
    ["Inbox", "inbox", Inbox],
    ["My work", "my-work", ListChecks],
    ["Wiki", "wiki", BookOpen],
    ["Discussions", "discussions", MessageSquare],
    ["Reminders", "reminders", BellRing],
] as const

export type SidebarProps = {
    name: string
    projects: { key: string; name: string }[]
    projectKey?: string
    area: Area
    person: string
    logout: () => void
    heading: string
    workspace: string
    unread: number
    inProject: (key: string) => number
    hide: () => void
}

/** The side bar: the workspace, search, the places everyone has, the projects and the person's own links. */
export function Sidebar(props: SidebarProps) {
    const { name, heading, workspace, unread } = props
    const me = useMe().data
    const wikiOn = useFeature("wiki")
    const searchKeys = useShortcutKeys("command-menu")
    const sidebarKeys = useShortcutKeys("toggle-sidebar")
    const sheetKeys = useShortcutKeys("shortcuts")
    return (
        <aside className="fixed inset-y-0 z-40 slim-scrollbar flex w-58 shrink-0 flex-col overflow-y-auto border-r border-line bg-sub px-2 py-2.5 shadow-float lg:static lg:shadow-none">
            <div className="flex items-center gap-2 px-1.5 pt-1 pb-2.5">
                <AppMark size={22} className="shrink-0 rounded-sm" />
                <span
                    className="truncate font-heading text-sm font-extrabold text-ink"
                    title={name}
                >
                    {name}
                </span>
                <Button
                    variant="ghost"
                    size="icon-sm"
                    className="ml-auto"
                    aria-label="Hide the side bar"
                    title={"Hide the side bar (" + keysText(sidebarKeys) + ")"}
                    onClick={props.hide}
                >
                    <PanelLeft />
                </Button>
            </div>
            <Button
                variant="secondary"
                size="sm"
                className="mb-2 w-full justify-start"
                onClick={openCommandMenu}
            >
                <Search />
                Search
                <span className="ml-auto">
                    <KeyCaps keys={searchKeys} />
                </span>
            </Button>
            <nav aria-label="Workspace">
                {links
                    .filter(
                        ([, path]) =>
                            (path !== "reminders" || can(me, "reminders.read")) &&
                            (path !== "wiki" || wikiOn),
                    )
                    .map(([title, path, Icon]) => (
                        <AppLink
                            className={navLink}
                            aria-current={heading === title ? "page" : undefined}
                            key={path}
                            href={"/" + path}
                        >
                            <Icon size={16} />
                            {title}
                            {path === "inbox" && unread > 0 && (
                                <span className={"ml-auto " + unreadBadge}>
                                    {unread > 99 ? "99+" : unread}
                                    <span className="sr-only"> unread</span>
                                </span>
                            )}
                        </AppLink>
                    ))}
            </nav>
            <AppLink
                href="/projects"
                className="mt-2 flex items-center rounded-sm px-2 pt-2 pb-1 text-xs font-medium text-ink-faint focus-ring hover:text-ink"
            >
                Projects
            </AppLink>
            <nav aria-label="Projects" className="min-h-0 flex-1">
                {props.projects.map((p) => (
                    <ProjectEntry
                        key={p.key}
                        project={p}
                        url={"/projects/" + encodeURIComponent(p.key)}
                        area={props.projectKey === p.key ? props.area : undefined}
                        unread={props.inProject(p.key)}
                    />
                ))}
            </nav>
            <div className="mt-auto grid gap-px pt-3">
                <AppLink
                    className={navLink}
                    aria-current={heading === "Pilot Chat" ? "page" : undefined}
                    href="/pilot"
                >
                    <Sparkles size={16} className="text-brand" />
                    Ask Pilot
                    <Suspense fallback={null}>
                        <PilotDot workspace={workspace} className="ml-auto" />
                    </Suspense>
                </AppLink>
                <button className={navLink} onClick={openShortcutSheet}>
                    <Keyboard size={16} />
                    Shortcuts
                    <span className="ml-auto">
                        <KeyCaps keys={sheetKeys} />
                    </span>
                </button>
                <AppLink
                    className={navLink}
                    aria-current={heading === "Settings" ? "page" : undefined}
                    href="/settings/notifications"
                >
                    <Settings2 size={16} />
                    Settings
                </AppLink>
                <Suspense fallback={<span className={navLink}>Theme</span>}>
                    <ThemeMenu />
                </Suspense>
                <div className="mt-1 flex items-center gap-2 border-t border-line px-2 pt-2">
                    <AppLink
                        className="flex min-w-0 items-center gap-2 rounded-sm text-ink-soft focus-ring hover:text-ink"
                        title="Your settings"
                        href="/settings/notifications"
                    >
                        <UserRound size={16} />
                        <span className="truncate">{props.person}</span>
                    </AppLink>
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        className="ml-auto"
                        aria-label="Sign out"
                        title="Sign out"
                        onClick={props.logout}
                    >
                        <LogOut />
                    </Button>
                </div>
                <div className="flex items-center gap-1 px-2 pt-1">
                    <PoweredBy />
                    <Suspense fallback={null}>
                        <ReleaseDot />
                    </Suspense>
                </div>
            </div>
        </aside>
    )
}
