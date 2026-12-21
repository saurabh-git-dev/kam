import type { SignIn } from "../../registry"
import { OpenIDMark } from "./Mark"

export default {
    kind: "oidc",
    name: "OpenID Connect",
    Mark: OpenIDMark,
    rank: 3,
    open: true,
    setUp: "Any provider with OpenID Connect works.",
    returnName: "Return address",
    from: "",
    fromHint: "",
    fromAbout: "",
    value: "Everyone",
    roles: "",
} satisfies SignIn
