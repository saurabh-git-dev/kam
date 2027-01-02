import type { Connection } from "@kam/api"
import { productName } from "../../../../shared/lib/product"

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

/** One line for each way, under its name in the menu and under the field. */
export const signInLines: Record<Connection["signIn"], string> = {
    personal: "Each person signs in on the service’s page.",
    own_key: "Each person enters a key of their own.",
    key: "One key that everyone shares.",
    app: `${productName} signs in as itself.`,
    none: "The service is open to everyone.",
}

/** What the person adding the service does next, for each way. */
export const signInSteps: Record<Connection["signIn"], string> = {
    personal:
        "Nothing more to fill in, unless the service asks for a registered app: then open Advanced.",
    own_key:
        "Say below which headers each person’s key goes in. After adding, each person enters theirs.",
    key: "Enter the key below.",
    app: `Register ${productName} in the service, then enter its client ID and secret below.`,
    none: "Nothing more to fill in.",
}

export const perPerson = (signIn: Connection["signIn"]) =>
    signIn === "personal" || signIn === "own_key"

export const readOnlyKey = `Use one that can only read. ${productName} stores it encrypted and never shows it or sends it to the AI.`

export const effects = {
    reads: "",
    changes: "Changes something there",
    unknown: "Does not say whether it only reads",
}
