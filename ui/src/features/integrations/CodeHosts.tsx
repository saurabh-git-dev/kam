import { Accounts } from "./components/CodeHosts/Accounts"
import { Hosts } from "./components/CodeHosts/Hosts"

// GitLab, Gitea and Forgejo, connected with a token. The parts are in components/CodeHosts.

export { useCodeHostAccounts } from "./hooks/useCodeHosts"

/** The hosts of one family, or the own accounts at every host. */
export function CodeHosts({ admin, family }: { admin: boolean; family?: string }) {
    return (
        <div className="grid gap-8">
            {admin && family && <Hosts family={family} />}
            <Accounts family={family} admin={admin} />
        </div>
    )
}
