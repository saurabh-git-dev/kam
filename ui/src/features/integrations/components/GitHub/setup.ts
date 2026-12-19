import { productName } from "../../../../shared/lib/product"
// What GitHub tells kam when it sends someone back here, in words.

const setupErrors: Record<string, string> = {
    failed: "GitHub registration could not be completed. Start again from this workspace.",
    invalid_callback:
        "GitHub returned an incomplete registration callback. Start a fresh registration from this workspace.",
    expired_state:
        "This registration session expired or was already used. Start a fresh registration from this workspace.",
    conversion_failed: `${productName} could not exchange the registration code with GitHub. Start a fresh registration to get a new code.`,
    owner_verification_failed: `${productName} could not verify the GitHub App owner. Make sure you approve setup as the GitHub account you entered.`,
    save_failed: `${productName} received the registration from GitHub but could not save the connection.`,
}

/** Why registering the App failed, from ?githubSetup=. */
export const setupError = () =>
    setupErrors[new URLSearchParams(location.search).get("githubSetup") ?? ""]

/** GitHub sends people here after they install the App or change its repositories (ATL-237). */
export function installNote(installed: boolean) {
    const action = new URLSearchParams(location.search).get("setup_action")
    if (action !== "install" && action !== "update") return undefined
    if (!installed)
        return (
            "GitHub is finishing the " +
            (action === "install" ? "install" : "change") +
            `. This page shows it once GitHub tells ${productName}, usually within a minute.`
        )
    return (
        (action === "install"
            ? "The GitHub App is installed."
            : "GitHub saved the change to the App’s repositories.") +
        " Each project chooses its repositories in its own settings."
    )
}
