import type { CodeHost } from "../../registry"
import { ForgejoMark } from "./Mark"

export default {
    kind: "forgejo",
    name: "Forgejo",
    Mark: ForgejoMark,
    family: "forgejo",
    example: "https://git.example.com/owner/repo/pulls/1",
    leads: {
        rank: 4,
        name: "Forgejo",
        about: "Connect repositories, issues and pull requests of your own server.",
        token: {
            title: "Connect Forgejo",
            button: "Connect host",
            placeholder: "https://git.example.com",
            startPage: "your Forgejo",
            admin: "an admin of the repositories",
            adminRights:
                "with access to all repositories and these rights: repository (read and write), issue (read) and user (read)",
            personRights:
                "with access to all repositories and these rights: repository (read), issue (read) and user (read)",
            name: "token",
            path: "/user/settings/applications",
            allowAddress: "with `ALLOWED_HOST_LIST` in the `[webhook]` settings.",
        },
    },
} satisfies CodeHost
