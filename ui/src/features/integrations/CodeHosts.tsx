import { Accounts } from "./components/CodeHosts/Accounts"
import { Hosts } from "./components/CodeHosts/Hosts"

export { useCodeHostAccounts } from "./hooks/useCodeHostAccounts"

export function CodeHosts({ admin, family }: { admin: boolean; family?: string }) {
    return (
        <div className="grid gap-8">
            {admin && family && <Hosts family={family} />}
            <Accounts family={family} admin={admin} />
        </div>
    )
}
