import { KeyRound, Mail, Smartphone } from "@kam/ui/icons"

export type StepKind = "app" | "passkey" | "email"
export type Way = StepKind | "recovery"

export const ways: Record<
    StepKind,
    { name: string; about: string; use: string; Icon: typeof KeyRound }
> = {
    passkey: {
        name: "Passkey",
        about: "Your fingerprint, face or PIN, or a security key. The safest choice.",
        use: "Use a passkey",
        Icon: KeyRound,
    },
    app: {
        name: "Authenticator app",
        about: "A code from an app on your phone.",
        use: "Use your authenticator app",
        Icon: Smartphone,
    },
    email: {
        name: "Email",
        about: "A code to your email address.",
        use: "Get a code by email",
        Icon: Mail,
    },
}

export const titles: Record<StepKind, string> = {
    app: "Scan this code",
    passkey: "Add a passkey",
    email: "Codes by email",
}

export const aboutRecovery =
    "Each works once, when you can’t use your second step. They are shown only now."
