import { useMutation, useQuery } from "@tanstack/react-query"
import {
    codeHostKeys,
    gitHubInstallationRepositoriesOptions,
    gitHubIntegrationOptions,
    saveGitHubIntegrationOptions,
    startGitHubRegistrationOptions,
} from "../../../shared/api/hooks/codehosts"
import { useAction } from "../../../shared/api/useAction"
import { Refused } from "../../../shared/lib/request"
import { productName } from "../../../shared/lib/product"

// The status of a refusal, or 0 when kam could not be reached.
const statusOf = (error: unknown) => (error instanceof Refused ? error.status : 0)

function registrationError(status: number) {
    if (status === 404) return "GitHub could not find that username or organization."
    if (status === 502)
        return `${productName} could not look up the GitHub account. Try again shortly.`
    return "Could not start registration. Check the GitHub address, account name, App name, and HTTPS webhook URL."
}

/** The host of a GitHub as someone typed its address, such as github.com. */
function hostOf(typed: string) {
    const host = new URL(typed.includes("://") ? typed : "https://" + (typed || "github.com")).host
    return /^(www|api)\.github\.com$/i.test(host) ? "github.com" : host.toLowerCase()
}

/** Sends the manifest of a new GitHub App to the GitHub at the address in a form, as GitHub wants it. */
function post(address: string, manifest: object, at: string) {
    const action = new URL(address)
    if (action.protocol !== "https:" || action.host !== hostOf(at))
        throw new Error("Invalid GitHub registration URL.")
    const form = document.createElement("form")
    form.action = action.href
    form.method = "POST"
    const field = document.createElement("input")
    field.type = "hidden"
    field.name = "manifest"
    field.value = JSON.stringify(manifest)
    form.append(field)
    document.body.append(form)
    form.submit()
}

export type Registration = { fields: Record<string, string>; replace: boolean }

/** The workspace's GitHub App: its state, its installed repositories, registering it, and an old webhook's secret. */
export function useGitHubSetup(workspace: string) {
    const github = useQuery(gitHubIntegrationOptions(workspace))
    const installed = useQuery({
        ...gitHubInstallationRepositoriesOptions(workspace, github.data?.installationId),
        enabled: github.data?.registeredApp?.installed === true,
    })
    const save = useMutation(saveGitHubIntegrationOptions())
    const configure = useAction(
        {
            mutationFn: async (body: { installationId: number; webhookSecret: string }) => {
                await save.mutateAsync(body).catch((error) => {
                    const status = statusOf(error)
                    throw new Error(
                        status === 400 || status === 422
                            ? "Enter a webhook secret of 32 to 512 characters."
                            : "Could not save the webhook secret.",
                    )
                })
            },
        },
        [codeHostKeys.gitHub(workspace)],
    )
    const start = useMutation(startGitHubRegistrationOptions())
    const register = useMutation({
        mutationFn: async ({ fields, replace }: Registration) => {
            const registration = await start
                .mutateAsync({
                    address: fields.address,
                    account: fields.account,
                    appName: fields.appName,
                    webhookUrl: fields.webhookURL,
                    replace,
                })
                .catch((error) => {
                    throw new Error(registrationError(statusOf(error)))
                })
            post(registration.action, registration.manifest, fields.address)
        },
    })
    return { github, installed, configure, register }
}

export type GitHubSetup = ReturnType<typeof useGitHubSetup>
