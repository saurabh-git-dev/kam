import type { CodeHost } from "../../registry"
import { GitHubMark } from "../../../shared/components/PlatformMarks"

export default {
    kind: "github",
    name: "GitHub",
    Mark: GitHubMark,
    family: "github",
    example: "https://github.com/owner/repo/pull/12",
    mentions: "title, description or branch name",
    leads: {
        rank: 1,
        name: "GitHub",
        about: "Connect repositories, issues and pull requests.",
        app: true,
    },
} satisfies CodeHost
