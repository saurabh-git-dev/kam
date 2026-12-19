export function safeLink(url: string) {
    // Control characters are refused on purpose: they hide a different address.
    // oxlint-disable-next-line no-control-regex
    return /^(https?:\/\/|mailto:)[^\s\u0000-\u001f]+$/i.test(url)
}

/** An address of a page in this kam, not of a file or the API. */
export function ownPage(url: string) {
    return (
        safeLink(url) &&
        URL.canParse(url) &&
        new URL(url).origin === location.origin &&
        /^\/(projects|my-work|inbox|search|settings|wiki|pilot)(\/|$)/.test(new URL(url).pathname)
    )
}
