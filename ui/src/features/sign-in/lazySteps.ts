import { lazy } from "react"

// Few people need it, and it brings the code that draws QR codes.
export const SecondStep = lazy(() =>
    import("../account/TwoStep").then((m) => ({ default: m.SecondStep })),
)
