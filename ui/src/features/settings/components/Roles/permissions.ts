import { productName } from "../../../../shared/lib/product"
export type Permission = { id: string; name: string; about: string; needs?: string }

// The server knows the same list, and adds what a permission needs by itself.
export const kamPermissions: Permission[] = [
    {
        id: "people.manage",
        name: "Manage people",
        about: "Adds accounts, gives roles and deactivates people. Also makes password links, which open an account.",
    },
    {
        id: "people.delete",
        name: "Delete accounts",
        about: "Deletes deactivated accounts for good.",
        needs: "people.manage",
    },
    { id: "roles.manage", name: "Manage roles", about: "Adds, changes and removes roles." },
    {
        id: "mcp.use",
        name: "Use MCP",
        about: "Connects AI tools such as Claude Code, which then act as them.",
    },
    {
        id: "apps.create",
        name: "Create OAuth apps",
        about: `Adds apps of their own for the ${productName} API.`,
    },
    {
        id: "integrations.manage",
        name: "Manage integrations",
        about: "GitHub, Slack, web push and email, bots, machine accounts for scripts and other systems, and whether people may connect MCP tools, add OAuth apps and make calendar links.",
    },
    {
        id: "discussions.manage",
        name: "Manage discussions",
        about: "Turns the sync of a channel on and off, and adds and removes people who may read it, also ones who are not in it at the provider.",
    },
    {
        id: "brand.manage",
        name: "Manage the name and logo",
        about: `The name, logo and brand colour of this ${productName}.`,
    },
    {
        id: "features.manage",
        name: "Manage features and defaults",
        about: `Turns parts of ${productName} on or off for everyone, and sets what new projects and new people start with.`,
    },
    {
        id: "signin.manage",
        name: "Manage sign-in",
        about: "Sign-in providers, passwords and two-step sign-in. As strong as Root: a provider can give people any role.",
    },
    {
        id: "backups.manage",
        name: "Manage backups",
        about: "Backs up and restores. As strong as Root: a restore replaces the whole database.",
    },
    {
        id: "jobs.manage",
        name: "See background work",
        about: "What runs in the background, and its errors.",
    },
    {
        id: "ai.manage",
        name: "Manage AI",
        about: "Provider accounts and keys, and what they cost.",
    },
    {
        id: "pilot.manage",
        name: "Manage Pilot",
        about: "Its settings, rules, connections and numbers.",
    },
    { id: "pilot.use", name: "Use Pilot", about: "Chats and summaries. Each one costs a little." },
    { id: "history.read", name: "See the history", about: "Who changed what in the settings." },
    {
        id: "projects.create",
        name: "Create projects",
        about: "Whoever creates a project is its admin.",
    },
    {
        id: "projects.delete",
        name: "Delete projects",
        about: "Archived ones that they can open, for good and with everything in them.",
    },
    { id: "wiki.read", name: "Read the wiki", about: "Private pages stay private." },
    {
        id: "wiki.write",
        name: "Write in the wiki",
        about: "Adds and edits pages and comments.",
        needs: "wiki.read",
    },
    {
        id: "wiki.manage",
        name: "Manage the wiki",
        about: "Also edits locked pages, and deletes pages of others.",
        needs: "wiki.write",
    },
    {
        id: "reminders.read",
        name: "See their reminders",
        about: "Their own notes and Pilot prompts on a schedule. Without it, theirs stop running.",
    },
    {
        id: "reminders.write",
        name: "Set reminders",
        about: "Creates, edits, pauses and deletes their own. Pilot reminders also need Use Pilot.",
        needs: "reminders.read",
    },
    {
        id: "memories.read",
        name: "See what Pilot remembers",
        about: "Their own memories, on the Memory page and for apps they connect.",
    },
    {
        id: "memories.write",
        name: "Let Pilot remember",
        about: "Pilot saves, changes and forgets their memories when they ask. Also needs Use Pilot for Pilot itself.",
        needs: "memories.read",
    },
]
export const projectPermissions: Permission[] = [
    {
        id: "project.read",
        name: "Open the project",
        about: "Sees its items, plans, comments and files.",
    },
    {
        id: "comments.write",
        name: "Comment",
        about: "Writes comments, and edits their own.",
        needs: "project.read",
    },
    {
        id: "items.write",
        name: "Work on items",
        about: "Adds and changes items, cycles, modules and links.",
        needs: "project.read",
    },
    {
        id: "project.manage",
        name: "Manage the project",
        about: "Statuses, labels and templates. Also deletes comments of others.",
        needs: "project.read",
    },
    {
        id: "members.manage",
        name: "Manage members",
        about: "Adds people to the project and removes them.",
        needs: "project.read",
    },
    {
        id: "repositories.manage",
        name: "Manage repositories",
        about: "Chooses the repositories of the project, from repositories that their own account can open.",
        needs: "project.read",
    },
]
const all = [...kamPermissions, ...projectPermissions]

export function turn(list: string[], id: string, on: boolean): string[] {
    if (!on)
        return all
            .filter((one) => one.needs === id && list.includes(one.id))
            .reduce(
                (rest, one) => turn(rest, one.id, false),
                list.filter((one) => one !== id),
            )
    const needs = all.find((one) => one.id === id)?.needs
    const next = list.includes(id) ? list : [...list, id]
    return needs ? turn(next, needs, true) : next
}
