/// <reference types="vite/client" />
import type { WorkspaceStatusAnswer } from "@kam/api"
import { Button, buttonVariants } from "@kam/ui"
import { Download, ExternalLink } from "@kam/ui/icons"
import { setAppIconOptions, slackKeys } from "../../../../shared/api/hooks/slack"
import { useAction } from "../../../../shared/api/useAction"
import { ErrorText } from "../../../../shared/components/ErrorText"
import { productName } from "../../../../shared/lib/product"
import { Advanced } from "../../../settings/SettingsParts"
import displayInformation from "./displayInformation.png"

function ByHand() {
    return (
        <>
            <div className="flex flex-wrap gap-3">
                {/* The server answers with this kam's logo, or the product's icon, in a size that Slack takes. */}
                <a
                    className={buttonVariants({ variant: "outline" })}
                    href={`${import.meta.env.BASE_URL}icon-512.png`}
                    download="slack-app-icon.png"
                >
                    <Download aria-hidden />
                    Download icon
                </a>
                <a
                    className={buttonVariants({ variant: "outline" })}
                    href="/api/v1/integrations/slack/app-settings"
                    target="_blank"
                    rel="noopener noreferrer"
                >
                    <ExternalLink aria-hidden />
                    Open Slack’s app settings
                </a>
            </div>
            <ol className="list-decimal pl-5">
                <li>
                    In Slack’s app settings, open <strong>Basic Information</strong> and scroll to{" "}
                    <strong>Display Information</strong>.
                </li>
                <li>
                    Under <strong>App icon & Preview</strong>, upload the downloaded picture, then
                    save the changes.
                </li>
            </ol>
            <img
                src={displayInformation}
                width={872}
                height={720}
                alt="Display Information in Slack’s app settings, with the app’s name, the App icon & Preview box that shows the icon, and Save Changes at the bottom"
                className="h-auto w-full max-w-lg rounded-lg border border-line"
            />
        </>
    )
}

function SetIcon({ workspace }: { workspace: string }) {
    const set = useAction(setAppIconOptions(), [slackKeys.workspace(workspace)])
    return (
        <>
            <p className="text-sm text-muted">
                {productName} sets the icon when the app is installed. Set it again after you change
                the logo of this {productName}.
            </p>
            <Button
                variant="outline"
                className="w-fit"
                disabled={set.isPending}
                onClick={() => set.mutate()}
            >
                {set.isPending ? "Setting…" : "Set icon"}
            </Button>
            {set.isSuccess && <p role="status">The app in Slack has the icon now.</p>}
            <ErrorText error={set.error} />
            {set.isError && <ByHand />}
        </>
    )
}

/** The picture of the app in Slack. Setting it is optional, so it is folded away and is not one of the steps. */
export function AppIcon({ slack, workspace }: { slack: WorkspaceStatusAnswer; workspace: string }) {
    return (
        <Advanced title="App icon" className="">
            {slack.appConnected && slack.connected && <SetIcon workspace={workspace} />}
            {slack.appConnected && !slack.connected && (
                <p className="text-sm text-muted">
                    {productName} sets the icon when you install the app in step 2.
                </p>
            )}
            {!slack.appConnected && (
                <>
                    <p className="text-sm text-muted">
                        Without an app configuration token, {productName} can’t set the icon. Add it
                        on Slack’s own settings page.
                    </p>
                    <ByHand />
                </>
            )}
        </Advanced>
    )
}
