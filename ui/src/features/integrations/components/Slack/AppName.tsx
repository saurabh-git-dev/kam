import type { AppNameAnswer, WorkspaceStatusAnswer } from "@kam/api"
import { useState } from "react"
import { Button } from "@kam/ui"
import { setAppNameOptions, slackKeys } from "../../../../shared/api/hooks/slack"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Section } from "../../../settings/SettingsParts"

const results: Record<AppNameAnswer["slack"], string> = {
    updated: "Saved, and the app in Slack is changed.",
    unchanged: "Saved. The app in Slack already has this name and command.",
    later: "Saved. Slack shows them once the app is made, or after Update Slack app.",
}

/** The name people see for the app in Slack, and its slash command. */
export function AppName({ slack, workspace }: { slack: WorkspaceStatusAnswer; workspace: string }) {
    const [note, setNote] = useState("")
    const save = useAction(setAppNameOptions(), [slackKeys.workspace(workspace)], (answer) =>
        setNote(
            results[answer.slack] +
                (answer.permissionsUpdated
                    ? " Its permissions changed, so reinstall the app."
                    : ""),
        ),
    )
    return (
        <Section
            title="Name and command in Slack"
            about="What the app and its bot are called in Slack, and in its shortcuts, and the slash command people type."
        >
            <form
                className="flex flex-wrap items-end gap-3"
                onSubmit={(event) => {
                    event.preventDefault()
                    setNote("")
                    const form = new FormData(event.currentTarget)
                    const field = (key: string) => String(form.get(key) ?? "").trim()
                    save.mutate({ name: field("name"), command: field("command") })
                }}
            >
                <label className="grid gap-1">
                    Name
                    <input name="name" defaultValue={slack.appName} required maxLength={35} />
                </label>
                <label className="grid gap-1">
                    Command
                    <input name="command" defaultValue={slack.appCommand} maxLength={33} />
                </label>
                <Button type="submit" variant="outline" disabled={save.isPending}>
                    {save.isPending ? "Saving…" : "Save name and command"}
                </Button>
            </form>
            {slack.appliedCommand && (
                <p className="text-sm text-ink-faint">
                    The app in Slack still has <code>{slack.appliedCommand}</code>, and it works
                    until you choose Update Slack app.
                </p>
            )}
            {note && <p role="status">{note}</p>}
            <ErrorText error={save.error} />
        </Section>
    )
}
