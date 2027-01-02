import { useState } from "react"
import {
    Button,
    Dialog,
    DialogContent,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    Empty,
    EmptyDescription,
    EmptyHeader,
    EmptyMedia,
    EmptyTitle,
    Switch,
} from "@kam/ui"
import { FolderKanban } from "@kam/ui/icons"
import { AppLink } from "../../shared/components/AppLink"
import { LoadingProjects } from "../../shared/components/LoadingPages"
import { can, type Me } from "../../shared/lib/me"
import { useShownArchived } from "./archived"
import { useProjects, type Project } from "./useProjects"
import { FinishSetup } from "../onboarding/FinishSetup"
import { ProjectForm } from "./components/ProjectForm"

function NewProject({
    workspace,
    open,
    setOpen,
}: {
    workspace: string
    open: boolean
    setOpen: (open: boolean) => void
}) {
    return (
        <>
            <Button className="mb-5" onClick={() => setOpen(true)}>
                New project
            </Button>
            <Dialog open={open} onOpenChange={setOpen}>
                <DialogContent size="sm">
                    <DialogHeader>
                        <DialogTitle>New project</DialogTitle>
                    </DialogHeader>
                    <ProjectForm
                        workspace={workspace}
                        className="contents"
                        onDone={() => setOpen(false)}
                    >
                        {(saving) => (
                            <DialogFooter>
                                <Button
                                    variant="outline"
                                    type="button"
                                    disabled={saving}
                                    onClick={() => setOpen(false)}
                                >
                                    Cancel
                                </Button>
                                <Button type="submit" disabled={saving}>
                                    Create project
                                </Button>
                            </DialogFooter>
                        )}
                    </ProjectForm>
                </DialogContent>
            </Dialog>
        </>
    )
}

function ShowInMenu({ project }: { project: Project }) {
    const shown = useShownArchived()
    return (
        <span className="flex shrink-0 items-center gap-2 text-sm font-normal text-ink-faint">
            <span aria-hidden className="max-sm:hidden">
                Show in menu
            </span>
            <Switch
                aria-label={"Show " + project.name + " in the menu"}
                checked={shown.isShown(project.id)}
                onCheckedChange={(on) => shown.show(project.id, on)}
            />
        </span>
    )
}

function Rows({ projects }: { projects: Project[] }) {
    return (
        <ul className="divide-y divide-line rounded-xl border border-line bg-panel">
            {projects.map((project) => (
                <li className="flex items-center gap-3 px-5 py-4 hover:bg-hover" key={project.id}>
                    <FolderKanban
                        size={18}
                        className={
                            "shrink-0 " +
                            (project.archivedAt ? "text-ink-faint" : "text-primary-text")
                        }
                    />
                    <span className="text-xs text-ink-faint">{project.key}</span>
                    <span className="min-w-0 grow">
                        <AppLink
                            className="font-medium hover:underline"
                            href={"/projects/" + project.key}
                        >
                            {project.name}
                        </AppLink>
                        {project.description && (
                            <span className="block truncate text-sm text-ink-faint">
                                {project.description}
                            </span>
                        )}
                    </span>
                    {project.archivedAt && <ShowInMenu project={project} />}
                </li>
            ))}
        </ul>
    )
}

export function ProjectList({ workspace, me }: { workspace: string; me: Me }) {
    const projects = useProjects(workspace)
    const [making, setMaking] = useState(false)
    const inUse = projects.data?.filter((project) => !project.archivedAt)
    const archived = projects.data?.filter((project) => project.archivedAt)
    return (
        <>
            <FinishSetup me={me} onNewProject={() => setMaking(true)} />
            {can(me, "projects.create") && (
                <NewProject workspace={workspace} open={making} setOpen={setMaking} />
            )}
            {projects.isPending && <LoadingProjects />}
            {projects.isError && (
                <p role="alert">
                    Couldn’t load projects.{" "}
                    <Button
                        variant="link"
                        className="h-auto p-0"
                        onClick={() => projects.refetch()}
                    >
                        Retry
                    </Button>
                </p>
            )}
            {inUse?.length === 0 && (
                <Empty className="border border-solid border-line bg-panel py-12">
                    <EmptyHeader>
                        <EmptyMedia variant="icon">
                            <FolderKanban />
                        </EmptyMedia>
                        {archived?.length ? (
                            <EmptyTitle>No projects in use</EmptyTitle>
                        ) : (
                            <>
                                <EmptyTitle>You are not in any project yet</EmptyTitle>
                                <EmptyDescription>
                                    {can(me, "projects.create")
                                        ? "Ask a project admin to add you, or create a project."
                                        : "Ask a project admin to add you."}
                                </EmptyDescription>
                            </>
                        )}
                    </EmptyHeader>
                </Empty>
            )}
            {!!inUse?.length && <Rows projects={inUse} />}
            {!!archived?.length && (
                <div className="mt-6">
                    <details>
                        <summary className="mx-5 w-fit cursor-pointer text-xs! font-normal! text-ink-faint">
                            Archived ({archived.length})
                        </summary>
                        <div className="mt-3">
                            <Rows projects={archived} />
                        </div>
                    </details>
                </div>
            )}
        </>
    )
}
