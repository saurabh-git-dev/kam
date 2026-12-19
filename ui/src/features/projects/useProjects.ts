import type { ListProjectsRow } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import { pilotKeys } from "../../shared/api/hooks/pilotKeys"
import {
    archiveOptions,
    listProjectsOptions,
    projectKeys,
    renameOptions,
} from "../../shared/api/hooks/projects"
import { useAction } from "../../shared/api/useAction"
import { confirm } from "../../shared/lib/confirm"

export type Project = ListProjectsRow

export const useProjects = (workspace: string, enabled = true) =>
    useQuery({ ...listProjectsOptions(workspace), enabled })

/** What a change of a project reads again: the list, what Pilot may do there, and its board. */
const changed = (workspace: string, key: string) => [
    projectKeys.workspace(workspace),
    pilotKeys.status(workspace),
    projectKeys.board(workspace, key),
]

/** Saves the name and the short description of a project. The key stays. */
export function useRenameProject(workspace: string, projectKey: string) {
    return useAction(renameOptions(projectKey), changed(workspace, projectKey))
}

/** Archives a project after a question, or brings it back. */
export function useArchiveProject(workspace: string, project: Project) {
    const change = useAction(archiveOptions(project.key), changed(workspace, project.key))
    return {
        busy: change.isPending,
        error: change.error,
        restore: () => change.mutate(false),
        archive: () =>
            confirm(
                {
                    title: "Archive " + project.name + "?",
                    about: "Nobody can change anything in it any more, but everyone who can open it now can still read it. You can restore it later.",
                    action: "Archive",
                },
                () => change.mutate(true),
            ),
    }
}
