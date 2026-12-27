import { cleanup } from "@testing-library/react"
import { afterEach } from "vitest"

afterEach(() => cleanup())

// The server's mark that a session may be there. Without it the app would not ask who is signed in.
if (typeof document !== "undefined") document.cookie = "kam_signed_in=1; path=/"
