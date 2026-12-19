import type { SignIn } from "../../registry"
import { GoogleMark } from "./Mark"
import { setUp } from "./SetUp"

// Google has the same address for everyone.
export default {
    kind: "google",
    name: "Google",
    Mark: GoogleMark,
    rank: 1,
    setUp,
    returnName: "Authorized redirect URI",
    from: "Company domains",
    fromHint: "example.com",
    fromAbout: "Only Google Workspace accounts of these domains get in. Separate them with spaces.",
    value: "example.com",
    roles: "Use a company domain as the value.",
} satisfies SignIn
