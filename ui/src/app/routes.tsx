import { lazy, Suspense, useEffect } from "react"
import {
    createRootRoute,
    createRoute,
    createRouter,
    Outlet,
    lazyRouteComponent,
    Navigate,
    redirect,
} from "@tanstack/react-router"
import { Login, returnKey, SlackConnect } from "./Login"
import { Workspace } from "./Workspace"
import { appHistory } from "./history"
import { atSetupStep, useMe } from "../shared/lib/me"
import { currentWorkspace } from "../shared/lib/batch"
import { LoadingApp } from "../shared/components/Loading"
import { returnPage } from "../features/integrations/returnPage"
import { movedSections } from "../features/settings/settingsSections"
import { movedChat } from "../shared/lib/chatAddress"

const Authorize = lazy(() =>
    import("../features/account/Authorize").then((m) => ({ default: m.Authorize })),
)

function Home() {
    useEffect(() => {
        const destination = sessionStorage.getItem(returnKey)
        sessionStorage.removeItem(returnKey)
        if (
            destination &&
            (destination.startsWith("/authorize?") ||
                /^\/connect\/slack#slack-connect=[A-Za-z0-9_-]{32,1024}$/.test(destination))
        )
            location.replace(destination)
    }, [])
    const me = useMe()
    // Whoever left in the middle of setting up a new kam goes on there. Other pages stay open to them.
    if (atSetupStep(me.data)) return <Navigate to="/setup" replace />
    return <Workspace />
}

// Whoever is signed in already goes on to the app, without seeing the sign-in first.
function SignInPage() {
    const me = useMe()
    if (me.isPending) return <LoadingApp />
    if (me.data) return <Navigate to="/" replace />
    return <Login />
}

const root = createRootRoute({
    component: Outlet,
    notFoundComponent: () => <Workspace notFound />,
})
const home = createRoute({ getParentRoute: () => root, path: "/", component: Home })
const login = createRoute({ getParentRoute: () => root, path: "/login", component: SignInPage })
// A provider's sign-in that found an existing account comes here, to sign in to that account first.
const linkAccount = createRoute({
    getParentRoute: () => root,
    path: "/link-account",
    component: () => <Login />,
})
const password = createRoute({
    getParentRoute: () => root,
    path: "/password",
    component: lazyRouteComponent(() => import("../features/sign-in/SignIn"), "ChoosePassword"),
})
const setup = createRoute({
    getParentRoute: () => root,
    path: "/setup",
    component: lazyRouteComponent(() => import("../features/onboarding/SetUp"), "SetUp"),
})
const authorize = createRoute({
    getParentRoute: () => root,
    path: "/authorize",
    component: () => (
        <Suspense fallback={<LoadingApp />}>
            <Authorize signIn={<Login />} />
        </Suspense>
    ),
})
const wsProjects = createRoute({
    getParentRoute: () => root,
    path: "/projects",
    component: () => <Workspace />,
})
const wsBoard = createRoute({
    getParentRoute: () => root,
    path: "/projects/$key",
    component: () => <Workspace projectKey={wsBoard.useParams().key} />,
})
const myWork = createRoute({
    getParentRoute: () => root,
    path: "/my-work",
    component: () => <Workspace mine />,
})
const inboxRoute = createRoute({
    getParentRoute: () => root,
    path: "/inbox",
    component: () => <Workspace inbox />,
})
const remindersRoute = createRoute({
    getParentRoute: () => root,
    path: "/reminders",
    component: () => <Workspace reminders />,
})
const searchRoute = createRoute({
    getParentRoute: () => root,
    path: "/search",
    component: () => <Workspace search />,
})
// Everyone may open their own profile, so Settings starts there.
const settingsHome = createRoute({
    getParentRoute: () => root,
    path: "/settings",
    beforeLoad: () => {
        throw redirect({
            to: "/settings/$section",
            params: { section: "profile" },
            replace: true,
        })
    },
})
const settingsRoute = createRoute({
    getParentRoute: () => root,
    path: "/settings/$section",
    // A return from GitHub or Slack to the list goes on to that integration's own page, and a page that became a
    // tab of another goes to that tab.
    beforeLoad: ({ params }) => {
        const page = returnPage(location.pathname, location.search, location.hash)
        if (page) throw redirect({ href: page, replace: true })
        const moved = movedSections[params.section]
        if (moved) {
            const search = new URLSearchParams(location.search)
            search.set("tab", moved[1])
            throw redirect({
                href: "/settings/" + moved[0] + "?" + search + location.hash,
                replace: true,
            })
        }
    },
    component: () => <Workspace {...settingsRoute.useParams()} />,
})
const providerRoute = createRoute({
    getParentRoute: () => root,
    path: "/settings/integrations/$provider",
    component: () => <Workspace {...providerRoute.useParams()} section="integrations" />,
})
const slackConnectRoute = createRoute({
    getParentRoute: () => root,
    path: "/connect/slack",
    component: () => <SlackConnect workspace={currentWorkspace()} />,
})
const wikiRoute = createRoute({
    getParentRoute: () => root,
    path: "/wiki",
    component: () => <Workspace wiki />,
})
const discussionsRoute = createRoute({
    getParentRoute: () => root,
    path: "/discussions",
    component: () => <Workspace discussions />,
})
const docsRoute = createRoute({
    getParentRoute: () => root,
    path: "/docs",
    component: () => <Workspace docs />,
})
const oldDocs = createRoute({
    getParentRoute: () => root,
    path: "/settings/api",
    beforeLoad: () => {
        throw redirect({ to: "/docs" })
    },
})
// A new session at /pilot, one session and one of its sub sessions at their own addresses. A link of before, with
// ?chat= and ?sub=, goes to the session's address.
const pilotRoute = createRoute({
    getParentRoute: () => root,
    path: "/pilot",
    beforeLoad: () => {
        const moved = movedChat(location.search)
        if (moved) throw redirect({ href: moved, replace: true })
    },
    component: () => <Workspace pilot />,
})
const pilotSessionRoute = createRoute({
    getParentRoute: () => root,
    path: "/pilot/chats/$chat",
    component: () => <Workspace pilot />,
})
const pilotSubRoute = createRoute({
    getParentRoute: () => root,
    path: "/pilot/chats/$chat/subs/$sub",
    component: () => <Workspace pilot />,
})
export const router = createRouter({
    // "/" unless the web app is built for a sub-path, as the browser demo is.
    basepath: import.meta.env.BASE_URL,
    history: appHistory(),
    routeTree: root.addChildren([
        home,
        login,
        linkAccount,
        password,
        authorize,
        setup,
        wikiRoute,
        discussionsRoute,
        docsRoute,
        oldDocs,
        pilotRoute,
        pilotSessionRoute,
        pilotSubRoute,
        wsProjects,
        wsBoard,
        myWork,
        inboxRoute,
        remindersRoute,
        searchRoute,
        settingsHome,
        settingsRoute,
        providerRoute,
        slackConnectRoute,
    ]),
})

// Pages read the address while they render. Without this, the router changes it just after it asks them to render.
router.history.subscribe(() => router.history.flush())
