import { cn } from "@kam/ui"
import { Search, Sparkles, UserRound } from "@kam/ui/icons"
import { Suspense, type ReactNode } from "react"
import { AppLink } from "../shared/components/AppLink"
import { openCommandMenu } from "../shared/components/CommandMenu"
import { FrameButton } from "../shared/components/FrameButton"
import { ProjectTile } from "../shared/components/ProjectTile"
import { useShortcutKeys } from "../shared/keyboard/keyMap"
import { useMe } from "../shared/lib/me"
import { AccountButton } from "./AccountButton"
import { Faces } from "./pages"
import { unreadBadge } from "./ProjectEntry"
import { useSidebarLinks } from "./sidebarLinks"
import { SidebarLogo } from "./SidebarLogo"
import { useShownProjects, type SidebarProject } from "./SidebarProjects"

const place = "relative size-ctl shrink-0 aria-[current]:bg-active aria-[current]:text-ink"

/** The collapsed sidebar on a wide window: one icon for each place, each named in its tooltip. */
export function SidebarRail(props: {
    projects: SidebarProject[]
    projectKey?: string
    heading: string
    person: string
    unread: number
    logout: () => void
}) {
    const me = useMe().data
    const links = useSidebarLinks()
    const { shown } = useShownProjects(props.projects)
    const searchKeys = useShortcutKeys("command-menu")
    const link = (label: string, href: string, current: boolean, icon: ReactNode) => (
        <FrameButton
            key={href + label}
            label={label}
            side="right"
            className={place}
            aria-current={current ? "page" : undefined}
            render={<AppLink href={href} />}
        >
            {icon}
        </FrameButton>
    )
    return (
        <nav
            aria-label="Workspace"
            className="flex w-11 shrink-0 flex-col items-center gap-1 border-r border-line bg-sub py-2.5"
        >
            <span className="grid size-ctl shrink-0 place-items-center">
                <SidebarLogo unread={props.unread} />
            </span>
            <FrameButton
                label="Search"
                keys={searchKeys}
                className={place}
                onClick={openCommandMenu}
            >
                <Search />
            </FrameButton>
            {links.map(([title, path, Icon]) =>
                link(
                    title,
                    "/" + path,
                    props.heading === title,
                    <>
                        <Icon />
                        {path === "inbox" && props.unread > 0 && (
                            <span className={cn(unreadBadge, "absolute -top-0.5 -right-1")}>
                                {props.unread > 99 ? "99+" : props.unread}
                                <span className="sr-only"> unread</span>
                            </span>
                        )}
                    </>,
                ),
            )}
            <span aria-hidden className="my-1 w-5 shrink-0 border-t border-line" />
            <div className="-mx-1 slim-scrollbar flex min-h-0 flex-1 flex-col items-center gap-1 overflow-y-auto px-1">
                {shown.map((p) =>
                    link(
                        p.name,
                        "/projects/" + encodeURIComponent(p.key),
                        props.projectKey === p.key,
                        <ProjectTile project={p} />,
                    ),
                )}
            </div>
            {link(
                "Ask Pilot",
                "/pilot",
                props.heading === "Pilot chat",
                <Sparkles className="text-brand" />,
            )}
            <AccountButton
                logout={props.logout}
                trigger={
                    <FrameButton label="Account menu" side="right" className={place}>
                        <Suspense fallback={<UserRound />}>
                            <Faces people={[{ id: me?.id, name: props.person }]} />
                        </Suspense>
                    </FrameButton>
                }
            />
        </nav>
    )
}
