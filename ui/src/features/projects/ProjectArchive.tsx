import { Button } from "@kam/ui"
import { Archive } from "@kam/ui/icons"
import { ErrorText } from "../../shared/components/ErrorText"
import { useArchiveProject, type Project } from "./useProjects"

/** Says on every page of an archived project why nothing can be changed. */
export function ArchivedNotice({ workspace, project }: { workspace: string; project: Project }) {
    const { busy, error, restore } = useArchiveProject(workspace, project)
    return (
        <div
            role="status"
            className="flex flex-wrap items-center gap-x-3 gap-y-1 border-b bg-soft px-4 py-2 text-sm"
        >
            <Archive size={15} className="shrink-0 text-muted" aria-hidden />
            <span className="min-w-0 flex-1">
                This project is archived. You can read it, but not change it.
            </span>
            <ErrorText error={error} />
            {project.canArchive && (
                <Button variant="outline" size="sm" disabled={busy} onClick={restore}>
                    Restore
                </Button>
            )}
        </div>
    )
}
