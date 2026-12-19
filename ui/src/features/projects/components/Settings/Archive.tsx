import { Badge, Button } from "@kam/ui"
import { useState } from "react"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { dayOnly } from "../../../../shared/lib/dates"
import { can, useMe } from "../../../../shared/lib/me"
import { More, Popup, Section } from "../../../settings/SettingsParts"
import { useArchiveProject, type Project } from "../../useProjects"
import { DeleteProject } from "./DeleteProject"

/** Where a project ends: whether it is archived first, then archiving or restoring it, and deleting it closed away. */
export function Archive({ workspace, project }: { workspace: string; project: Project }) {
    const me = useMe().data
    const { busy, error, archive, restore } = useArchiveProject(workspace, project)
    const [deleting, setDeleting] = useState(false)
    const archived = !!project.archivedAt
    return (
        <Section
            title="Archive"
            about="For a project that is finished. It leaves the menu and nobody can change it, but it can still be read. You can restore it later."
        >
            <div className="grid max-w-xl gap-4">
                <p className="flex flex-wrap items-center gap-2 text-sm">
                    <Badge variant={archived ? "secondary" : "outline"}>
                        {archived ? "Archived" : "Active"}
                    </Badge>
                    {archived
                        ? "Since " +
                          dayOnly(project.archivedAt!) +
                          ". Everyone who can open it can read it, and nobody can change it."
                        : "People who can open it can change it."}
                </p>
                <ErrorText error={error} />
                {project.canArchive && (
                    <Button
                        variant="outline"
                        className="w-fit"
                        disabled={busy}
                        onClick={archived ? restore : archive}
                    >
                        {archived ? "Restore project" : "Archive project"}
                    </Button>
                )}
                {archived && can(me, "projects.delete") && (
                    <More className="mt-6" title="Delete">
                        <p className="text-sm text-muted">
                            Removes the project with everything in it, for everyone. This can’t be
                            undone.
                        </p>
                        <Button
                            variant="destructive"
                            className="w-fit"
                            onClick={() => setDeleting(true)}
                        >
                            Delete project…
                        </Button>
                        <Popup value={deleting} onClose={() => setDeleting(false)}>
                            {() => (
                                <DeleteProject
                                    workspace={workspace}
                                    project={project}
                                    onClose={() => setDeleting(false)}
                                />
                            )}
                        </Popup>
                    </More>
                )}
            </div>
        </Section>
    )
}
