import { Suspense, type ReactNode } from "react"
import { ChevronRight, PanelLeft, Search, Sparkles } from "@kam/ui/icons"
import { AppLink } from "../shared/components/AppLink"
import { FrameButton } from "../shared/components/FrameButton"
import { useShortcutKeys } from "../shared/keyboard/keyMap"
import { topBarPlace } from "../shared/components/TopBarSlot"
import { PilotDot } from "./pages"

/**
 * The bar above every page: the side bar's button, the crumbs and the page's views, then on the right the same icons
 * on every page (search, Pilot and the commands) and at most one primary button, the page's own.
 */
export function TopBar({
    nav,
    toggleNav,
    projectKey,
    projectName,
    heading,
    workspace,
    commands,
}: {
    nav: boolean
    toggleNav: () => void
    projectKey?: string
    projectName?: string
    heading: string
    workspace: string
    commands: ReactNode
}) {
    const keys = useShortcutKeys("toggle-sidebar")
    const searchKeys = useShortcutKeys("go-search")
    return (
        <header className="flex min-h-13 shrink-0 flex-wrap items-center gap-2 border-b border-line px-4 py-2.5 max-md:px-2">
            {!nav && (
                <span className="relative inline-flex shrink-0">
                    <FrameButton label="Show the sidebar" keys={keys} onClick={toggleNav}>
                        <PanelLeft />
                    </FrameButton>
                    <Suspense fallback={null}>
                        <PilotDot
                            workspace={workspace}
                            className="pointer-events-none absolute top-0.5 right-0.5"
                        />
                    </Suspense>
                </span>
            )}
            <h1 className="flex min-w-0 items-center gap-1.5 font-heading text-md font-extrabold text-ink">
                {projectKey ? (
                    <>
                        <AppLink
                            href={"/projects/" + encodeURIComponent(projectKey)}
                            className="max-w-56 truncate rounded-sm focus-ring hover:underline"
                            title={projectName}
                        >
                            {projectName ?? projectKey}
                        </AppLink>
                        <ChevronRight size={14} className="shrink-0 text-ink-faint" />
                        <span className="truncate font-sans text-sm font-medium text-ink-faint">
                            {heading}
                        </span>
                    </>
                ) : (
                    <span className="truncate">{heading}</span>
                )}
            </h1>
            {/* The board puts its views and Display button here, after the crumbs. */}
            <div id="page-views" className="flex shrink-0 items-center gap-2 empty:hidden" />
            <div className="ml-auto flex shrink-0 items-center gap-2 whitespace-nowrap">
                <div
                    ref={topBarPlace["page-actions"]}
                    className="flex items-center gap-2 empty:hidden"
                />
                {/* Search is here on every screen: the sidebar has its own row only on a big screen with a mouse. */}
                <FrameButton
                    label="Search"
                    keys={searchKeys}
                    variant="outline"
                    render={<AppLink href="/search" />}
                >
                    <Search />
                </FrameButton>
                {/* A project's pages put their own Pilot here, which knows the project. Pilot is in the phone's drawer too. */}
                <div ref={topBarPlace["page-pilot"]} className="flex empty:hidden max-md:hidden" />
                {!projectKey && (
                    <FrameButton
                        label="Ask Pilot"
                        variant="outline"
                        className="max-md:hidden"
                        render={<AppLink href="/pilot" />}
                    >
                        <Sparkles />
                    </FrameButton>
                )}
                <div ref={topBarPlace["page-commands"]} className="flex empty:hidden">
                    {commands}
                </div>
                <div ref={topBarPlace["page-primary"]} className="flex empty:hidden" />
            </div>
        </header>
    )
}
