import type { CodeHost } from "../../registry"
import { GiteaMark } from "./Mark"

export default {
    kind: "gitea",
    name: "Gitea",
    Mark: GiteaMark,
    family: "gitea",
    example: "https://git.example.com/owner/repo/pulls/1",
    leads: {
        rank: 3,
        name: "Gitea",
        about: "Connect repositories, issues and pull requests of your own server.",
        token: {
            title: "Connect Gitea",
            button: "Connect host",
            placeholder: "https://git.example.com",
            startPage: "your Gitea",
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
