// GitHub and Slack send people back to the page of their integration (ATL-237). A GitHub App registered before that
// still sends its installs to the list of integrations, with installation_id and setup_action, and old links carry a
// status for one integration. Those go on to that integration's own page, keeping what was asked.

const github = (key: string) =>
    key.startsWith("github") || key === "installation_id" || key === "setup_action"

/** The integration that a return to the list of integrations was meant for, if any. */
function integrationOf(keys: string[], hash: string) {
    if (keys.some((key) => key.startsWith("slack")) || hash.startsWith("#slack")) return "slack"
    if (keys.some(github) || hash.startsWith("#github")) return "github"
    return null
}

export function returnPage(path: string, search: string, hash: string): string | null {
    if (path.replace(/\/+$/, "") !== "/settings/integrations") return null
    const provider = integrationOf(Array.from(new URLSearchParams(search).keys()), hash)
    return provider && "/settings/integrations/" + provider + search + hash
}
