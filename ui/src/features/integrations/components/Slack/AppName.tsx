import type { AppNameAnswer, WorkspaceStatusAnswer } from "@kam/api"
import { useState } from "react"
import { Button } from "@kam/ui"
import { setAppNameOptions, slackKeys } from "../../../../shared/api/hooks/slack"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { Section } from "../../../settings/SettingsParts"

const results: Record<AppNameAnswer["slack"], string> = {
    updated: "Saved, and the app is renamed in Slack.",
    unchanged: "Saved. The app in Slack already has this name.",
    later: "Saved. Slack shows it once the app is made, or when you update the app’s settings in Slack.",
}

/** The name people see for the app in Slack. Its slash command stays the product's name. */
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
            title="Name in Slack"
            about="What the app and its bot are called in Slack, and in its shortcuts."
        >
            <form
                className="flex flex-wrap items-end gap-3"
                onSubmit={(event) => {
                    event.preventDefault()
                    setNote("")
                    const name = String(new FormData(event.currentTarget).get("name") ?? "").trim()
                    save.mutate({ name })
                }}
            >
                <label className="grid gap-1">
                    Name
                    <input name="name" defaultValue={slack.appName} required maxLength={35} />
                </label>
                <Button type="submit" variant="outline" disabled={save.isPending}>
                    {save.isPending ? "Saving…" : "Save name"}
                </Button>
            </form>
            {note && <p role="status">{note}</p>}
            <ErrorText error={save.error} />
        </Section>
    )
}
