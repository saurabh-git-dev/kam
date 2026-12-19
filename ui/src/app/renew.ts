// The web app's access lasts 15 minutes, and both its tokens are in cookies that this code cannot read. The server renews
// them by itself when something is only read. A change cannot be sent around that way, so it is tried again here.

const plain = window.fetch.bind(window)
let renewing: Promise<boolean> | undefined

function renew() {
    renewing ??= plain("/api/oauth/token", {
        method: "POST",
        body: new URLSearchParams({ grant_type: "refresh_token", client_id: "web" }),
        signal: AbortSignal.timeout(15000),
    })
        .then(
            (answer) => answer.ok,
            () => false,
        )
        .finally(() => (renewing = undefined))
    return renewing
}

// These answer 401 for reasons of their own.
const ownSignIn = /^\/api\/(auth|oauth)(\/|$)/

window.fetch = async (input, init) => {
    const response = await plain(input, init)
    const write = init?.method && init.method !== "GET"
    if (
        response.status !== 401 ||
        !write ||
        typeof input !== "string" ||
        !input.startsWith("/api/")
    )
        return response
    if (ownSignIn.test(input) && !input.startsWith("/api/oauth/approve")) return response
    return (await renew()) ? plain(input, init) : response
}
