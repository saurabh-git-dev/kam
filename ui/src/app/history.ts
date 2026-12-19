import { createBrowserHistory } from "@tanstack/react-router"

// The web app's addresses start at Vite's base: "/" normally, "/demo/" in the browser demo (ATL-275). Pages push
// addresses such as "/projects/KEY"; under another base they get it in front, as the router's own links do.
const base = import.meta.env.BASE_URL

export function appHistory() {
    const history = createBrowserHistory()
    if (base === "/") return history
    const within = (path: string) => (path.startsWith(base) ? path : base + path.replace(/^\//, ""))
    const { push, replace } = history
    history.push = (path, state) => push(within(path), state)
    history.replace = (path, state) => replace(within(path), state)
    return history
}
