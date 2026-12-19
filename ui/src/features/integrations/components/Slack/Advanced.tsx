import type { WorkspaceStatusAnswer } from "@kam/api"
import { useMutation } from "@tanstack/react-query"
import { Button } from "@kam/ui"
import { RefreshCw, Trash2 } from "@kam/ui/icons"
import {
    configureCommandsOptions,
    configureSignInOptions,
    connectAppOptions,
    removeSlackAppOptions,
    startInstallOptions,
    updateAppOptions,
} from "../../../../shared/api/hooks/slack"
import { confirm } from "../../../../shared/lib/confirm"
import { openInstall, type SlackChange } from "../../hooks/useSlackChange"
import { ChangeNote } from "./ChangeNote"
import { TokenField } from "./TokenField"
import { Advanced } from "../../../settings/SettingsParts"
import { productName } from "../../../../shared/lib/product"

type Props = { slack: WorkspaceStatusAnswer; change: SlackChange }

/** With the app configuration token: pushing the app's settings to Slack, or removing the token; without it, saving one. */
function AppToken({ slack, change }: Props) {
    const update = useMutation(updateAppOptions())
    const connect = useMutation(connectAppOptions())
    const remove = useMutation(removeSlackAppOptions())
    const updateApp = async () => {
        const result = await update.mutateAsync()
        if (!result.updated) return "The Slack app is already up to date."
        return result.permissionsUpdated
            ? "Slack app updated. Its permissions changed, so reinstall Pilot."
            : "Slack app updated."
    }
    if (!slack.appConnected)
        return (
            <form
                className="grid gap-3"
                onSubmit={(event) => {
                    event.preventDefault()
                    const form = event.currentTarget
                    const refreshToken = String(new FormData(form).get("refreshToken") ?? "").trim()
                    void change.run(
                        "token",
                        "advanced",
                        async () => {
                            await connect.mutateAsync({ refreshToken })
                            return `Token saved. ${productName} can now update the app’s settings.`
                        },
                        form,
                    )
                }}
            >
                <TokenField />
                <Button type="submit" variant="outline" className="w-fit" disabled={!!change.busy}>
                    Save token
                </Button>
            </form>
        )
    return (
        <div className="flex flex-wrap gap-3">
            <Button
                variant="outline"
                disabled={!!change.busy || !slack.publicEndpoints || !slack.commandsConfigured}
                onClick={() => void change.run("update", "advanced", updateApp)}
            >
                <RefreshCw aria-hidden />
                {change.busy === "update" ? "Updating…" : "Update the app’s settings in Slack"}
            </Button>
            <Button
                variant="outline"
                disabled={!!change.busy}
                onClick={() =>
                    confirm(
                        {
                            title: "Remove the app configuration token?",
                            about: `Pilot keeps working, but ${productName} can no longer update the app’s settings for you.`,
                            action: "Remove",
                            danger: true,
                        },
                        () =>
                            void change.run(
                                "remove",
                                "advanced",
                                async () => void (await remove.mutateAsync()),
                            ),
                    )
                }
            >
                <Trash2 aria-hidden />
                Remove token
            </Button>
        </div>
    )
}

/** New secrets, after someone regenerated them in Slack. */
function Secrets({ slack, change }: Props) {
    const signIn = useMutation(configureSignInOptions())
    const commands = useMutation(configureCommandsOptions())
    return (
        <form
            className="grid gap-3"
            onSubmit={(event) => {
                event.preventDefault()
                const form = event.currentTarget
                const value = (name: string) => String(new FormData(form).get(name) ?? "").trim()
                void change.run(
                    "secrets",
                    "advanced",
                    async () => {
                        if (value("clientSecret"))
                            await signIn.mutateAsync({
                                clientId: slack.signInClientId ?? "",
                                clientSecret: value("clientSecret"),
                            })
                        if (value("signingSecret"))
                            await commands.mutateAsync({ signingSecret: value("signingSecret") })
                        return "Saved."
                    },
                    form,
                )
            }}
        >
            <p className="text-sm text-muted">
                Only after you regenerate a secret in Slack. Leave a field empty to keep it.
            </p>
            <label>
                New Client Secret
                <input
                    name="clientSecret"
                    type="password"
                    autoComplete="new-password"
                    maxLength={512}
                />
            </label>
            <label>
                New Signing Secret
                <input
                    name="signingSecret"
                    type="password"
                    autoComplete="new-password"
                    maxLength={512}
                />
            </label>
            <Button type="submit" variant="outline" className="w-fit" disabled={!!change.busy}>
                Save secrets
            </Button>
        </form>
    )
}

/** What is rarely needed after setup: pushing new addresses to Slack, the token for that, and reinstalling. */
export function AdvancedSettings({ slack, change }: Props) {
    const start = useMutation(startInstallOptions())
    return (
        <Advanced className="">
            <AppToken slack={slack} change={change} />
            {slack.connected && <Secrets slack={slack} change={change} />}
            {slack.connected && (
                <Button
                    variant="outline"
                    className="w-fit"
                    disabled={!!change.busy}
                    onClick={() =>
                        void change.run("reinstall", "advanced", () =>
                            openInstall(start.mutateAsync),
                        )
                    }
                >
                    Reinstall Pilot bot
                </Button>
            )}
            <ChangeNote note={change.noteOf("advanced")} />
        </Advanced>
    )
}
