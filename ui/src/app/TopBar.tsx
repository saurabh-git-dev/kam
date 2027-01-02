import { Button } from "@kam/ui"
import { Suspense, type ReactNode } from "react"
import { ChevronRight, PanelLeft } from "@kam/ui/icons"
import { AppLink } from "../shared/components/AppLink"
import { keysText } from "../shared/keyboard/keys"
import { useShortcutKeys } from "../shared/keyboard/keyMap"
import { PilotDot } from "./pages"

/** The bar above every page: the side bar's button, the crumbs, the page's views and its actions. */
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
    const own = heading === "Wiki" || heading === "Discussions"
    return (
        <header className="flex min-h-13 shrink-0 flex-wrap items-center gap-2 border-b border-line px-4 py-2.5 max-md:px-2">
            {!nav && (
                <span className="relative inline-flex shrink-0">
                    <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label="Show the side bar"
                        title={"Show the side bar (" + keysText(keys) + ")"}
                        onClick={toggleNav}
                    >
                        <PanelLeft />
                    </Button>
                    <Suspense fallback={null}>
                        <PilotDot
                            workspace={workspace}
                            className="pointer-events-none absolute top-0.5 right-0.5"
                        />
                    </Suspense>
                </span>
            )}
            {own ? (
                <h1 className="sr-only">{heading}</h1>
            ) : (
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
            )}
            {/* The board puts its views and Display button here, after the crumbs. */}
            <div id="page-views" className="flex shrink-0 items-center gap-2 empty:hidden" />
            <div
                className="ml-auto flex shrink-0 items-center gap-2 whitespace-nowrap"
                id="page-actions"
            >
                {commands}
            </div>
        </header>
    )
}
