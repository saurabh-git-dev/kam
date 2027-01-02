/// <reference types="vite/client" />
import type { WorkspaceStatusAnswer } from "@kam/api"
import { buttonVariants } from "@kam/ui"
import { Download, ExternalLink } from "@kam/ui/icons"
import { productName } from "../../../../shared/lib/product"
import { Advanced, More } from "../../../settings/SettingsParts"
import displayInformation from "./displayInformation.png"
import { iconAddress, SetIcon } from "./SetIcon"

function ByHand() {
    return (
        <>
            <div className="flex flex-wrap gap-3">
                <a
                    className={buttonVariants({ variant: "outline" })}
                    href={iconAddress}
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

/** The picture of the app in Slack. Setting it is optional, so it is folded away and is not one of the steps. */
export function AppIcon({ slack, workspace }: { slack: WorkspaceStatusAnswer; workspace: string }) {
    return (
        <Advanced title="App icon" className="">
            {slack.appConnected && slack.connected && (
                <>
                    <SetIcon slack={slack} workspace={workspace} />
                    <More title="Add the icon by hand">
                        <ByHand />
                    </More>
                </>
            )}
            {slack.appConnected && !slack.connected && (
                <p className="text-sm text-ink-faint">
                    {productName} sets the icon when you install the app in step 2.
                </p>
            )}
            {!slack.appConnected && (
                <>
                    <p className="text-sm text-ink-faint">
                        Without an app configuration token, {productName} can’t set the icon. Add it
                        on Slack’s own settings page.
                    </p>
                    <ByHand />
                </>
            )}
        </Advanced>
    )
}
