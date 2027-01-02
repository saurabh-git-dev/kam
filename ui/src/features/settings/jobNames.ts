// The server names each kind of background work with a short key. A kind it adds later shows as its key, capitalised.
const names: Record<string, string> = {
    inbox: "Inbox: turns changes into notifications",
    notes: "Notes: reminders and other notes sent to people",
    web: "Notifications in the web app",
    email: "Email notifications",
    push: "Web push",
    slack: "Slack messages",
    webhooks: "Webhooks",
    files: "Files: fetched from Slack and removed when deleted",
    cleanup: "Cleanup: old chats, sign-ins and errors, every hour",
    reminders: "Reminders: work due soon or overdue, every 5 minutes",
    "personal reminders": "Personal reminders: the ones people set for themselves",
    repeats: "Repeating work items",
    pilot: "Pilot: answers that stopped halfway",
    backups: "Backups: the database and files to S3, as set under Backups",
    "posts to discussions": "Posts to discussions: item changes sent to a conversation",
    "posts to conversations": "Posts to conversations",
    "discussion import": "Discussion import: earlier messages of a discussion",
    "discussion files": "Discussion files: files shared in a discussion",
    "discussion upkeep": "Discussion upkeep: channels and their members, every hour",
    "slack account owners": "Slack account owners: whose each linked Slack account is",
}

export const jobName = (key: string) => names[key] ?? key.charAt(0).toUpperCase() + key.slice(1)
