import type { SignIn } from "../../registry"
import { GitHubMark } from "../../../shared/components/PlatformMarks"
import { setUp } from "./SetUp"

// GitHub has the same address for everyone. Signing in is apart from GitHub as a code host.
export default {
    kind: "github",
    name: "GitHub",
    Mark: GitHubMark,
    rank: 2,
    setUp,
    returnName: "Authorization callback URL",
    from: "Organizations",
    fromHint: "acme",
    fromAbout: "Only members of these organizations get in. Separate them with spaces.",
    value: "acme or acme/support",
    roles: "Use an organization, or a team such as acme/support, as the value.",
    tested: "Saved. GitHub accepts the client ID and secret.",
} satisfies SignIn
