// The query keys of the person's preferences, apart from their hooks, so the first screen can read what is cached
// without loading the API client.
export const preferencesKeys = {
    mine: ["me", "preferences"] as const,
}
