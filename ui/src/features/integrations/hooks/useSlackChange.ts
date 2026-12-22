import { useState } from "react"
import { useQueryClient } from "@tanstack/react-query"
import { slackKeys } from "../../../shared/api/hooks/slack"
import { markFields } from "../../../shared/lib/request"

export type Note = { text: string; error?: boolean }

/** Opens Slack's page to approve the app, only at Slack's own address. */
export async function openInstall(start: () => Promise<{ authorizeURL: string }>) {
    const destination = new URL((await start()).authorizeURL)
    if (
        destination.origin !== "https://slack.com" ||
        destination.pathname !== "/oauth/v2/authorize"
    )
        throw new Error("Invalid Slack authorization URL.")
    location.assign(destination.href)
}

/**
 * Runs one change of the Slack connection at a time and keeps its result for the step it belongs to. Afterwards, also
 * when it failed, it reads the connection and the person's account again.
 */
export function useSlackChange(workspace: string) {
    const client = useQueryClient()
    const [busy, setBusy] = useState("")
    const [note, setNote] = useState<Note & { step: string }>()
    async function run(
        name: string,
        step: string,
        work: () => Promise<string | void>,
        form?: HTMLFormElement,
    ) {
        setBusy(name)
        setNote(undefined)
        try {
            const text = await work()
            form?.reset()
            if (text) setNote({ step, text })
        } catch (error) {
            setNote({
                step,
                text: markFields(form ?? null, error) || "Could not change the Slack connection.",
                error: true,
            })
        } finally {
            setBusy("")
            await client.invalidateQueries({ queryKey: slackKeys.workspace(workspace) })
            await client.invalidateQueries({ queryKey: slackKeys.account(workspace) })
        }
    }
    const noteOf = (step: string) => (note?.step === step ? note : undefined)
    return { busy, run, noteOf }
}

export type SlackChange = ReturnType<typeof useSlackChange>
