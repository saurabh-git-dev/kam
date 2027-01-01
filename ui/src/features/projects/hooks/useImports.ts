import type { Request as ImportInput, Suggestions } from "@kam/api"
import { useQuery } from "@tanstack/react-query"
import {
    confirmImportOptions,
    listImportsOptions,
    projectKeys,
    projectsApi,
    saveImportChoicesOptions,
    stopImportOptions,
    suggestMatchesOptions,
} from "../../../shared/api/hooks/projects"
import { useAction } from "../../../shared/api/useAction"
import { Refused } from "../../../shared/lib/request"
import type { Source } from "../importForm"
import { running, type Imports } from "../components/Import/types"
import { productName } from "../../../shared/lib/product"

export function useImports(projectKey: string) {
    return useQuery({
        ...listImportsOptions(projectKey),
        // kam describes a run loosely; this page knows its parts.
        select: (answer) => answer as Imports,
        refetchInterval: (query) => (running(query.state.data?.runs[0]) ? 2000 : false),
    })
}

/** A file goes up as a form with the file, which the generated client doesn't send. */
async function sendFile(projectKey: string, form: FormData) {
    const response = await fetch(
        "/api/v1/projects/" + encodeURIComponent(projectKey) + "/imports",
        { method: "POST", body: form },
    ).catch(() => {
        throw new Refused(
            0,
            `${productName} cannot be reached. Check your connection and try again.`,
        )
    })
    // A refusal without a body still says something below.
    const answer = await response.json().catch(() => null)
    if (!response.ok)
        throw new Refused(response.status, answer?.detail ?? "That did not work. Try again.")
    return answer
}

export function useStartImport(projectKey: string, source: Source) {
    return useAction(
        {
            mutationFn: async (form: FormData) => {
                if (source === "file") return sendFile(projectKey, form)
                const body: Record<string, unknown> = { source }
                for (const [name, value] of form) body[name] = value === "on" ? true : value
                return projectsApi.startImport({
                    key: projectKey,
                    body: body as Partial<ImportInput> as ImportInput,
                })
            },
        },
        [projectKeys.imports()],
    )
}

export function useImportRun(projectKey: string) {
    return {
        stop: useAction(stopImportOptions(projectKey), [projectKeys.imports()]),
        confirm: useAction(confirmImportOptions(projectKey), [projectKeys.imports()]),
    }
}

export const useSaveChoices = (projectKey: string) =>
    useAction(saveImportChoicesOptions(projectKey), [projectKeys.imports()])

export const useSuggest = (projectKey: string, onDone: (answer: Suggestions) => void) =>
    useAction(suggestMatchesOptions(projectKey), [], onDone)
