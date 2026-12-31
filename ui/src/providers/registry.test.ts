import { describe, expect, it } from "vitest"
import {
    aiModels,
    conversationSource,
    codeHost,
    codeHostFamilies,
    familyOf,
    signIn,
    signInMark,
    signIns,
} from "./registry"

describe("the provider registry", () => {
    it("knows every kind of code host the server has", () => {
        expect(
            ["github", "gitlab", "gitea", "forgejo"].map((kind) => codeHost(kind)?.name),
        ).toEqual(["GitHub", "GitLab", "Gitea", "Forgejo"])
        expect(codeHost("svn")).toBeUndefined()
    })

    it("puts the code hosts in families, in the order of the integrations page", () => {
        expect(codeHostFamilies.map((one) => [one.id, one.kinds.map((kind) => kind.kind)])).toEqual(
            [
                ["github", ["github"]],
                ["gitlab", ["gitlab"]],
                ["gitea", ["gitea"]],
                ["forgejo", ["forgejo"]],
            ],
        )
        expect(familyOf("forgejo")?.name).toBe("Forgejo")
        expect(familyOf("github")?.app).toBe(true)
        expect(familyOf("gitlab")?.mergeRequests).toBe(true)
        expect(codeHostFamilies.filter((one) => !one.app).every((one) => one.token)).toBe(true)
    })

    it("knows the AI providers the server has, in the order of the integrations page", () => {
        expect(aiModels.map((one) => [one.id, one.label])).toEqual([
            ["anthropic", "Anthropic"],
            ["openai", "OpenAI"],
            ["gemini", "Google Gemini"],
        ])
    })

    it("knows the sign-in providers in the order of the menu, with the open one for the rest", () => {
        expect(signIns.map((one) => one.kind)).toEqual(["google", "github", "oidc"])
        expect(signIn("oidc")?.open).toBe(true)
        expect(signInMark("keycloak")).toBe(signIn("oidc")?.Mark)
        expect(signInMark("google")).toBe(signIn("google")?.Mark)
    })

    it("names the chat service of a change or count by its source", () => {
        expect(conversationSource("conversation:slack")?.name).toBe("Slack")
        expect(conversationSource("conversation:matrix")).toEqual({ kind: "matrix" })
        expect(conversationSource("app:Zapier")).toBeUndefined()
        expect(conversationSource("pilot")).toBeUndefined()
    })
})
