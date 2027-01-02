import { lazy, Suspense, type ReactElement } from "react"

const AccountMenu = lazy(() => import("./AccountMenu").then((m) => ({ default: m.AccountMenu })))

/** The button that opens the person's menu. The menu's code loads after the first screen, which stays small. */
export function AccountButton(props: { trigger: ReactElement; logout: () => void }) {
    return (
        <Suspense fallback={props.trigger}>
            <AccountMenu {...props} />
        </Suspense>
    )
}
