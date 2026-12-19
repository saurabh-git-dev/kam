import type { Connection } from "@kam/api"
import { productName } from "../../../../shared/lib/product"

// The ways that kam signs in at another service for Pilot, in words.

export type Way = keyof typeof ways

export const ways = {
    bearer: "One key or token",
    basic: "User name and password",
    headers: "Own headers",
} as const

export const signIns = {
    personal: ["Sign-in page", "Each person signs in there. Pilot gets only what that person has."],
    own_key: [
        "Each person’s own key",
        "Each person enters a key in their personal settings. Pilot gets only what it can read.",
    ],
    key: [
        "Shared key",
        "One key for everyone. Whoever may use this service can read what the key can read.",
    ],
    app: [
        "Client ID and secret",
        `${productName} signs in as itself, without a person. Whoever may use this service can read what ${productName} can read there.`,
    ],
    none: ["None", "For services that are open to everyone."],
} as const

/** Whether each person signs in for themselves. */
export const perPerson = (signIn: Connection["signIn"]) =>
    signIn === "personal" || signIn === "own_key"

export const readOnlyKey = `Use one that can only read. ${productName} stores it encrypted and never shows it or sends it to the AI.`

/** What a tool does there, when it is more than reading. */
export const effects = {
    reads: "",
    changes: "Changes something there",
    unknown: "Does not say whether it only reads",
}
