import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@kam/ui"
import { FolderKanban } from "@kam/ui/icons"
import { AppLink } from "../../../../shared/components/AppLink"
import { useBoard } from "../../hooks/useBoard"

export function BrokenBoard({
    problem,
    retry,
}: {
    problem: "unreachable" | "failed" | "stale" | null
    retry: () => void
}) {
    if (problem === "unreachable")
        return (
            <Empty className="my-12">
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <FolderKanban />
                    </EmptyMedia>
                    <EmptyTitle>This project doesn't exist or you are not a member</EmptyTitle>
                    <EmptyDescription>Ask a project admin to add you.</EmptyDescription>
                </EmptyHeader>
                <EmptyContent>
                    <AppLink className="text-primary-text hover:underline" href="/projects">
                        Back to Projects
                    </AppLink>
                </EmptyContent>
            </Empty>
        )
    return (
        <p role="alert" className="p-6">
            Could not open this project.{" "}
            <button className="underline" onClick={retry}>
                Retry
            </button>
        </p>
    )
}

export function StaleNotice() {
    const { problem, board } = useBoard()
    if (problem !== "stale") return null
    return (
        <p
            role="alert"
            className="flex flex-wrap items-center gap-2 border-b border-line bg-panel px-3 py-2 text-sm"
        >
            Could not refresh this project. What you see may be out of date.
            <button
                className="underline"
                disabled={board.isFetching}
                onClick={() => board.refetch()}
            >
                {board.isFetching ? "Retrying…" : "Retry"}
            </button>
        </p>
    )
}

export function UnavailableItem() {
    const { reference, selected, loading, openItem } = useBoard()
    if (!reference || selected || loading) return null
    return (
        <p role="status" className="p-2 text-ink-faint">
            Work item unavailable.{" "}
            <button className="underline" onClick={() => openItem(null)}>
                Dismiss
            </button>
        </p>
    )
}
