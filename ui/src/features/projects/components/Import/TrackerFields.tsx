import type { Source, Typed } from "../../importForm"
import { cn } from "@kam/ui"
import { Notes } from "../../../settings/SettingsParts"
import { productName } from "../../../../shared/lib/product"

const field = cn("grid gap-1 text-sm font-medium")
const note = cn("text-sm font-normal text-ink-faint")
const tokenNote = `Used for this import only. ${productName} does not save it.`

/** Tokens are never filled in. */
export function TrackerFields({
    source,
    typed,
}: {
    source: Source
    typed: (name: keyof Typed) => string | undefined
}) {
    if (source === "linear")
        return (
            <>
                <label className={field}>
                    Team key
                    <input
                        name="team"
                        defaultValue={typed("team")}
                        required
                        placeholder="ENG"
                        autoComplete="off"
                    />
                </label>
                <label className={field}>
                    Personal API key
                    <input name="token" type="password" required autoComplete="off" />
                    <span className={note}>
                        From Linear → Settings → Security & access. {tokenNote}
                    </span>
                </label>
            </>
        )
    if (source === "jira")
        return (
            <>
                <label className={field}>
                    Jira site
                    <input
                        name="site"
                        defaultValue={typed("site")}
                        required
                        placeholder="example.atlassian.net"
                        autoComplete="off"
                    />
                </label>
                <label className={field}>
                    Project key
                    <input
                        name="project"
                        defaultValue={typed("project")}
                        required
                        placeholder="PROJ"
                        autoComplete="off"
                    />
                </label>
                <label className={field}>
                    Your Atlassian email
                    <input name="email" type="email" required autoComplete="off" />
                </label>
                <label className={field}>
                    API token
                    <input name="token" type="password" required autoComplete="off" />
                    <span className={note}>
                        From id.atlassian.com → Security → API tokens. {tokenNote}
                    </span>
                </label>
            </>
        )
    if (source === "github")
        return (
            <>
                <label className={field}>
                    Repository
                    <input
                        name="repository"
                        defaultValue={typed("repository")}
                        required
                        placeholder="owner/name"
                        autoComplete="off"
                    />
                </label>
                <label className={field}>
                    Token
                    <input name="token" type="password" autoComplete="off" />
                    <span className={note}>
                        A token that can read the repository’s issues. Leave it empty for a public
                        repository: GitHub then allows 60 requests an hour, enough for a few hundred
                        issues. {tokenNote}
                    </span>
                </label>
            </>
        )
    return (
        <>
            <label className={field}>
                File
                <input
                    name="file"
                    type="file"
                    accept=".csv,.json,text/csv,application/json"
                    required
                />
            </label>
            <Notes
                rows={[
                    [
                        "Trello",
                        "In the board’s menu: Print, export and share, then Export as JSON.",
                    ],
                    ["Asana", "In the project’s menu: Export, then CSV."],
                    ["Jira", "In the list of issues: Export, then CSV with all fields."],
                    [
                        "Any CSV",
                        "The first row names the columns. You can match them in the next step.",
                    ],
                ]}
            />
        </>
    )
}
