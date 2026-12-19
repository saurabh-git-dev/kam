import type { CodeHost } from "../../registry"
import { GitLabMark } from "./Mark"

export default {
    kind: "gitlab",
    name: "GitLab",
    Mark: GitLabMark,
    family: "gitlab",
    example: "https://gitlab.com/group/project/-/merge_requests/1",
    mergeRequests: true,
    leads: {
        rank: 2,
        name: "GitLab",
        about: "Connect projects, issues and merge requests of gitlab.com or your own server.",
        token: {
            title: "Connect GitLab",
            button: "Connect GitLab",
            placeholder: "https://gitlab.com",
            startPage: "gitlab.com or your own GitLab",
            admin: "a Maintainer of the projects",
            adminRights: "with the scope api",
            personRights: "with the scope read_api",
            name: "personal access token",
            path: "/-/user_settings/personal_access_tokens",
            allowAddress: "in the admin area, under Network and Outbound requests.",
        },
    },
} satisfies CodeHost
