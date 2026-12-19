// How the API reference is set up (ATL-225). Everything Scalar offers that is hosted by Scalar or sends data there is
// off: the developer tools and their "Deploy your API" offer, the agent, MCP, telemetry and the request proxy.
// Requests from "Try it" go straight to this kam, with the session of the person signed in.
export function scalarConfig(origin: string, dark: boolean) {
    return {
        url: "/api/v1/openapi.json",
        servers: [{ url: origin }],
        showDeveloperTools: "never" as const,
        showToolbar: "never" as const,
        telemetry: false,
        agent: { disabled: true, hideAddApi: true },
        mcp: { disabled: true },
        hideClientButton: true,
        hideDarkModeToggle: true,
        forceDarkModeState: dark ? ("dark" as const) : ("light" as const),
        darkMode: dark,
        withDefaultFonts: false,
        documentDownloadType: "json" as const,
    }
}
