import { Button, DialogDescription, DialogTitle, Input } from "@kam/ui"
import { TriangleAlert } from "@kam/ui/icons"
import { useQueryClient } from "@tanstack/react-query"
import { useRouter } from "@tanstack/react-router"
import { useId, useState } from "react"
import { deleteProjectOptions, projectKeys } from "../../../../shared/api/hooks/projects"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import type { Project } from "../../useProjects"
import { productName } from "../../../../shared/lib/product"

/** Deleting an archived project for good, once its name is typed. */
export function DeleteProject({
    workspace,
    project,
    onClose,
}: {
    workspace: string
    project: Project
    onClose: () => void
}) {
    const [typed, setTyped] = useState("")
    const id = useId()
    const client = useQueryClient()
    const router = useRouter()
    const remove = useAction(
        deleteProjectOptions(project.key),
        [projectKeys.workspace(workspace)],
        () => {
            onClose()
            router.history.push("/projects")
            client.removeQueries({ queryKey: projectKeys.board(workspace, project.key) })
        },
    )
    return (
        <form
            className="grid gap-4"
            onSubmit={(event) => {
                event.preventDefault()
                remove.mutate(typed)
            }}
        >
            <DialogTitle>Delete {project.name}?</DialogTitle>
            <DialogDescription className="flex gap-2">
                <TriangleAlert size={16} className="mt-0.5 shrink-0 text-destructive" aria-hidden />
                <span>
                    All its work items, comments, files, cycles and modules are deleted for
                    everyone. Nobody can bring them back, only a backup of the whole {productName}{" "}
                    can.
                </span>
            </DialogDescription>
            <label className="grid gap-1.5 text-sm" htmlFor={id}>
                <span>
                    Type <strong className="select-all">{project.name}</strong> to go on
                </span>
                <Input
                    id={id}
                    value={typed}
                    onChange={(event) => setTyped(event.target.value)}
                    autoComplete="off"
                    autoFocus
                />
            </label>
            <ErrorText error={remove.error} />
            <footer className="flex justify-end gap-2">
                <Button variant="outline" onClick={onClose}>
                    Cancel
                </Button>
                <Button
                    type="submit"
                    variant="destructive"
                    disabled={remove.isPending || typed.trim() !== project.name.trim()}
                >
                    Delete for good
                </Button>
            </footer>
        </form>
    )
}
