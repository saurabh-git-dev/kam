import { Button } from "@kam/ui"
import { ArrowDown, ArrowUp, EyeOff, Eye, MoreHorizontal, Pin, PinOff } from "@kam/ui/icons"
import { ActionMenu, type MenuEntry } from "../board/components/ProjectBoard/ActionMenu"
import type { SidebarProjects } from "./useSidebarProjects"

/** The ⋯ menu of a project, in the sidebar and on the list of projects: pin it, hide it, or move it up and down. */
export function ProjectMenu({
    project,
    sidebar,
    shown,
    className,
}: {
    project: { id: string; name: string }
    sidebar: SidebarProjects
    /** The projects as the sidebar lists them, for moving one up or down. */
    shown: { id: string }[]
    className?: string
}) {
    const { id } = project
    const at = shown.findIndex((one) => one.id === id)
    const pinned = sidebar.isPinned(id)
    // Moving stays among the pinned or among the rest, as the sidebar keeps them apart.
    const neighbour = (step: number) => {
        const other = shown[at + step]
        return other && sidebar.isPinned(other.id) === pinned ? other : undefined
    }
    const above = neighbour(-1)
    const below = neighbour(1)
    const entries: MenuEntry[] = sidebar.isHidden(id)
        ? [{ label: "Show in sidebar", icon: Eye, run: () => sidebar.hide(id, false) }]
        : [
              pinned
                  ? { label: "Unpin", icon: PinOff, run: () => sidebar.pin(id, false) }
                  : { label: "Pin to top", icon: Pin, run: () => sidebar.pin(id, true) },
              ...(above
                  ? [
                        {
                            label: "Move up",
                            icon: ArrowUp,
                            run: () => sidebar.move(shown, id, above.id),
                        },
                    ]
                  : []),
              ...(below
                  ? [
                        {
                            label: "Move down",
                            icon: ArrowDown,
                            run: () => sidebar.move(shown, id, shown[at + 2]?.id),
                        },
                    ]
                  : []),
              "-",
              { label: "Hide from sidebar", icon: EyeOff, run: () => sidebar.hide(id, true) },
          ]
    return (
        <ActionMenu
            title={project.name}
            entries={entries}
            trigger={
                <Button
                    variant="ghost"
                    size="icon-xs"
                    className={className}
                    aria-label={"Menu of " + project.name}
                >
                    <MoreHorizontal />
                </Button>
            }
        />
    )
}
