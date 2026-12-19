import { useId, useState, type FormEvent } from "react"
import { useMutation, useQueryClient } from "@tanstack/react-query"
import {
    Button,
    Empty,
    EmptyDescription,
    EmptyHeader,
    EmptyMedia,
    EmptyTitle,
    Input,
    Switch,
} from "@kam/ui"
import { FolderKanban } from "@kam/ui/icons"
import { AppLink } from "../../shared/components/AppLink"
import { LoadingRows } from "../../shared/components/Loading"
import { can, type Me } from "../../shared/lib/me"
import { markFields, Refused } from "../../shared/lib/request"
import { createProjectOptions, projectKeys } from "../../shared/api/hooks/projects"
import { useShownArchived } from "./archived"
import { useProjects, type Project } from "./useProjects"
import { productName } from "../../shared/lib/product"

function NewProject({ workspace }: { workspace: string }) {
    const client = useQueryClient()
    const create = useMutation(createProjectOptions())
    const [open, setOpen] = useState(false)
    const [saving, setSaving] = useState(false)
    const [error, setError] = useState("")
    const id = useId()
    async function save(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        const form = event.currentTarget
        const data = new FormData(form)
        setSaving(true)
        setError("")
        try {
            await create.mutateAsync({
                key: String(data.get("key")),
                name: String(data.get("name")),
            })
            await client.invalidateQueries({ queryKey: projectKeys.workspace(workspace) })
            setOpen(false)
        } catch (problem) {
            // kam says what is wrong with each field; the browser shows it next to that field.
            setError(
                problem instanceof Refused && problem.status
                    ? markFields(form, problem)
                    : `Unable to reach ${productName}.`,
            )
        } finally {
            setSaving(false)
        }
    }
    if (!open)
        return (
            <Button
                className="mb-5"
                onClick={() => {
                    setError("")
                    setOpen(true)
                }}
            >
                New project
            </Button>
        )
    return (
        <form
            className="mb-5 grid max-w-md gap-4 rounded-xl border border-line bg-panel p-5"
            onSubmit={save}
        >
            <label className="grid gap-1.5 text-sm font-medium" htmlFor={id + "name"}>
                Project name
                <Input id={id + "name"} name="name" maxLength={120} required autoFocus />
            </label>
            <label className="grid gap-1.5 text-sm font-medium" htmlFor={id + "key"}>
                Project key
                <Input
                    id={id + "key"}
                    name="key"
                    pattern="[A-Za-z]{2,6}"
                    title="Two to six letters"
                    placeholder="ATL"
                    required
                />
            </label>
            {error && <p role="alert">{error}</p>}
            <div className="flex gap-2">
                <Button type="submit" disabled={saving}>
                    Create project
                </Button>
                <Button variant="outline" disabled={saving} onClick={() => setOpen(false)}>
                    Cancel
                </Button>
            </div>
        </form>
    )
}

/** Whether an archived project shows in the side menu, in this browser. */
function ShowInMenu({ project }: { project: Project }) {
    const shown = useShownArchived()
    return (
        <span className="flex shrink-0 items-center gap-2 text-sm font-normal text-muted">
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
                <li className="flex items-center gap-3 px-5 py-4 hover:bg-soft" key={project.id}>
                    <FolderKanban
                        size={18}
                        className={
                            "shrink-0 " + (project.archivedAt ? "text-muted" : "text-accent")
                        }
                    />
                    <span className="text-xs text-muted">{project.key}</span>
                    <span className="min-w-0 grow">
                        <AppLink
                            className="font-medium hover:underline"
                            href={"/projects/" + project.key}
                        >
                            {project.name}
                        </AppLink>
                        {project.description && (
                            <span className="block truncate text-sm text-muted">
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
    const inUse = projects.data?.filter((project) => !project.archivedAt)
    const archived = projects.data?.filter((project) => project.archivedAt)
    return (
        <>
            {can(me, "projects.create") && <NewProject workspace={workspace} />}
            {projects.isPending && <LoadingRows label="Loading projects" rows={3} />}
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
                        <summary className="mx-5 w-fit cursor-pointer text-xs! font-normal! text-muted">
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
